// Package devices pairs tablets with the server and recognises them
// afterwards (ADR-021). It is the M2 stand-in for M3's rotating tokens.
//
// An adult runs `cmd/admin pair` on the server to get a short single-use
// code; the app exchanges it once for a random device token. Only SHA-256
// hashes of codes and tokens are stored, in one JSON file that the API and
// cmd/admin share: every change takes a lock file, re-reads the file, and
// replaces it atomically.
package devices

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"
)

const (
	// CodeAlphabet has no I, O, 0 or 1, which a child or a parent could
	// misread. It matches PairRequest.code in the contract.
	CodeAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	codeLen      = 6

	// CodeTTL is how long a pairing code works.
	CodeTTL = 15 * time.Minute

	tokenBytes = 32 // 43 characters in base64url

	lockWait  = 3 * time.Second
	lockStale = 30 * time.Second
)

var (
	// ErrInvalidCode is returned for a code that is unknown, used or
	// expired. The three are not told apart, so a guess learns nothing.
	ErrInvalidCode = errors.New("invalid pairing code")

	// ErrUnknownToken is returned for a token that no active device has.
	ErrUnknownToken = errors.New("unknown device token")

	// ErrUnknownDevice is returned when revoking a device that does not exist.
	ErrUnknownDevice = errors.New("unknown device")

	errLocked = errors.New("device store is locked by another process")
)

// Device is a paired tablet.
type Device struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	TokenHash string     `json:"token_hash"`
	PairedAt  time.Time  `json:"paired_at"`
	RevokedAt *time.Time `json:"revoked_at,omitempty"`
}

// Active reports whether the device may still use the API.
func (d Device) Active() bool { return d.RevokedAt == nil }

type code struct {
	Hash    string    `json:"hash"`
	Name    string    `json:"name"`
	Expires time.Time `json:"expires"`
}

type state struct {
	Codes   []code   `json:"codes"`
	Devices []Device `json:"devices"`
}

// Store is the device file. It is safe for concurrent use within a process,
// and changes are safe across processes.
type Store struct {
	path string
	now  func() time.Time

	mu      sync.Mutex
	st      state
	modTime time.Time
	size    int64
}

// Open opens the store at path, creating an empty one if needed.
func Open(path string, now func() time.Time) (*Store, error) {
	if now == nil {
		now = time.Now
	}
	s := &Store{path: path, now: now}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.reloadLocked(true); err != nil {
		return nil, fmt.Errorf("open device store: %w", err)
	}
	return s, nil
}

// NewCode creates a single-use pairing code for a device called name.
func (s *Store) NewCode(name string) (string, time.Time, error) {
	c, err := randomCode()
	if err != nil {
		return "", time.Time{}, err
	}
	expires := s.now().Add(CodeTTL).UTC()

	err = s.update(func(st *state) error {
		st.Codes = append(st.Codes, code{Hash: hash(c), Name: name, Expires: expires})
		return nil
	})
	if err != nil {
		return "", time.Time{}, fmt.Errorf("new pairing code: %w", err)
	}
	return c, expires, nil
}

// Pair exchanges a code for a new device and its token. The token is
// returned once; only its hash is kept.
func (s *Store) Pair(c string) (Device, string, error) {
	token, err := randomToken()
	if err != nil {
		return Device{}, "", err
	}
	id, err := randomID()
	if err != nil {
		return Device{}, "", err
	}

	var d Device
	err = s.update(func(st *state) error {
		now := s.now()
		i := slices.IndexFunc(st.Codes, func(x code) bool { return x.Hash == hash(c) && now.Before(x.Expires) })
		if i < 0 {
			return ErrInvalidCode
		}
		d = Device{ID: id, Name: st.Codes[i].Name, TokenHash: hash(token), PairedAt: now.UTC()}
		st.Codes = slices.Delete(st.Codes, i, i+1) // single use
		st.Devices = append(st.Devices, d)
		return nil
	})
	if err != nil {
		return Device{}, "", fmt.Errorf("pair: %w", err)
	}
	return d, token, nil
}

// Authenticate returns the active device that owns token.
func (s *Store) Authenticate(token string) (Device, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	// Pick up devices revoked by cmd/admin since the last request.
	if err := s.reloadLocked(false); err != nil {
		return Device{}, fmt.Errorf("authenticate: %w", err)
	}
	h := hash(token)
	for _, d := range s.st.Devices {
		if d.TokenHash == h && d.Active() {
			return d, nil
		}
	}
	return Device{}, ErrUnknownToken
}

// Revoke stops a device from using the API. Its sessions stay in the log.
func (s *Store) Revoke(id string) error {
	err := s.update(func(st *state) error {
		for i := range st.Devices {
			if st.Devices[i].ID == id {
				if st.Devices[i].RevokedAt == nil {
					t := s.now().UTC()
					st.Devices[i].RevokedAt = &t
				}
				return nil
			}
		}
		return ErrUnknownDevice
	})
	if err != nil {
		return fmt.Errorf("revoke %s: %w", id, err)
	}
	return nil
}

// Devices lists every device, revoked ones included.
func (s *Store) Devices() ([]Device, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.reloadLocked(false); err != nil {
		return nil, err
	}
	return slices.Clone(s.st.Devices), nil
}

// update applies change under the cross-process lock to the latest file
// contents, drops expired codes, and writes the result atomically.
func (s *Store) update(change func(*state) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	unlock, err := s.lock()
	if err != nil {
		return err
	}
	defer unlock()

	if err := s.reloadLocked(true); err != nil {
		return err
	}
	next := state{Codes: slices.Clone(s.st.Codes), Devices: slices.Clone(s.st.Devices)}
	if err := change(&next); err != nil {
		return err
	}
	now := s.now()
	next.Codes = slices.DeleteFunc(next.Codes, func(c code) bool { return !now.Before(c.Expires) })

	if err := s.write(next); err != nil {
		return err
	}
	s.st = next
	return s.statLocked()
}

// reloadLocked re-reads the file when it changed since the last read, or
// always when force is set. A missing file is an empty store.
func (s *Store) reloadLocked(force bool) error {
	info, err := os.Stat(s.path)
	if errors.Is(err, os.ErrNotExist) {
		s.st = state{}
		return nil
	}
	if err != nil {
		return err
	}
	if !force && info.ModTime().Equal(s.modTime) && info.Size() == s.size {
		return nil
	}
	b, err := os.ReadFile(s.path)
	if err != nil {
		return err
	}
	var st state
	if err := json.Unmarshal(b, &st); err != nil {
		return fmt.Errorf("read %s: %w", s.path, err)
	}
	s.st = st
	s.modTime, s.size = info.ModTime(), info.Size()
	return nil
}

func (s *Store) statLocked() error {
	info, err := os.Stat(s.path)
	if err != nil {
		return err
	}
	s.modTime, s.size = info.ModTime(), info.Size()
	return nil
}

// write replaces the file atomically: a crash leaves the old file or the
// new one, never half of each. 0600: it lists the child's devices.
func (s *Store) write(st state) error {
	b, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(s.path), ".devices-*.tmp")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	if err := tmp.Chmod(0o600); err != nil && !isWindows() {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(append(b, '\n')); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), s.path)
}

// lock takes the lock file shared with other processes. A lock older than
// lockStale was left by a crash and is taken over.
func (s *Store) lock() (func(), error) {
	lockPath := s.path + ".lock"
	deadline := time.Now().Add(lockWait)
	for {
		f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err == nil {
			_ = f.Close()
			return func() { _ = os.Remove(lockPath) }, nil
		}
		if !errors.Is(err, os.ErrExist) {
			return nil, err
		}
		if info, err := os.Stat(lockPath); err == nil && time.Since(info.ModTime()) > lockStale {
			_ = os.Remove(lockPath)
			continue
		}
		if time.Now().After(deadline) {
			return nil, errLocked
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func hash(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

func randomCode() (string, error) {
	b := make([]byte, codeLen)
	for i := range b {
		// 256 is a multiple of len(CodeAlphabet) (32), so every character is
		// equally likely.
		var r [1]byte
		if _, err := rand.Read(r[:]); err != nil {
			return "", fmt.Errorf("pairing code: %w", err)
		}
		b[i] = CodeAlphabet[int(r[0])%len(CodeAlphabet)]
	}
	return string(b), nil
}

func randomToken() (string, error) {
	b := make([]byte, tokenBytes)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("device token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func randomID() (string, error) {
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("device id: %w", err)
	}
	return "d_" + hex.EncodeToString(b), nil
}

func isWindows() bool { return os.PathSeparator == '\\' }
