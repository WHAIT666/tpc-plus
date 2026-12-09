package devices

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

type clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *clock) now() time.Time { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *clock) add(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

func newStore(t *testing.T) (*Store, *clock, string) {
	t.Helper()
	c := &clock{t: time.Date(2026, 12, 9, 18, 0, 0, 0, time.UTC)}
	path := filepath.Join(t.TempDir(), "devices.json")
	s, err := Open(path, c.now)
	if err != nil {
		t.Fatal(err)
	}
	return s, c, path
}

// The contract's PairRequest.code pattern.
var codePattern = regexp.MustCompile(`^[A-HJ-NP-Z2-9]{6}$`)

func TestCodesMatchTheContract(t *testing.T) {
	s, _, _ := newStore(t)
	for range 200 {
		c, _, err := s.NewCode("tablet")
		if err != nil {
			t.Fatal(err)
		}
		if !codePattern.MatchString(c) {
			t.Fatalf("code %q does not match %s", c, codePattern)
		}
	}
}

func TestPairOnceThenAuthenticate(t *testing.T) {
	s, _, _ := newStore(t)
	c, _, err := s.NewCode("tablet")
	if err != nil {
		t.Fatal(err)
	}

	d, token, err := s.Pair(c)
	if err != nil {
		t.Fatalf("Pair: %v", err)
	}
	if len(token) != 43 || d.Name != "tablet" || !strings.HasPrefix(d.ID, "d_") {
		t.Errorf("Pair = %+v, token of %d chars", d, len(token))
	}

	got, err := s.Authenticate(token)
	if err != nil || got.ID != d.ID {
		t.Errorf("Authenticate = %+v, %v", got, err)
	}

	if _, _, err := s.Pair(c); !errors.Is(err, ErrInvalidCode) {
		t.Errorf("second Pair with the same code: %v, want %v", err, ErrInvalidCode)
	}
}

func TestCodesExpire(t *testing.T) {
	s, clk, _ := newStore(t)
	c, expires, err := s.NewCode("tablet")
	if err != nil {
		t.Fatal(err)
	}
	if want := clk.now().Add(CodeTTL); !expires.Equal(want) {
		t.Errorf("expires %v, want %v", expires, want)
	}

	clk.add(CodeTTL)
	if _, _, err := s.Pair(c); !errors.Is(err, ErrInvalidCode) {
		t.Errorf("Pair after %v: %v, want %v", CodeTTL, err, ErrInvalidCode)
	}
}

func TestWrongCodeAndTokenAreRejected(t *testing.T) {
	s, _, _ := newStore(t)
	if _, _, err := s.NewCode("tablet"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Pair("AAAAAA"); !errors.Is(err, ErrInvalidCode) {
		t.Errorf("Pair(wrong code) = %v", err)
	}
	for _, tok := range []string{"", "x", strings.Repeat("a", 43)} {
		if _, err := s.Authenticate(tok); !errors.Is(err, ErrUnknownToken) {
			t.Errorf("Authenticate(%q) = %v", tok, err)
		}
	}
}

func TestRevokedDeviceIsRejected(t *testing.T) {
	s, _, _ := newStore(t)
	c, _, _ := s.NewCode("tablet")
	d, token, err := s.Pair(c)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Revoke(d.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Authenticate(token); !errors.Is(err, ErrUnknownToken) {
		t.Errorf("Authenticate after revoke = %v", err)
	}
	if err := s.Revoke("d_nope"); !errors.Is(err, ErrUnknownDevice) {
		t.Errorf("Revoke(unknown) = %v", err)
	}
}

// cmd/admin and the API are different processes sharing the file: a code
// made by one works in the other, and a revoke is seen without a restart.
func TestChangesAreSharedThroughTheFile(t *testing.T) {
	api, clk, path := newStore(t)
	admin, err := Open(path, clk.now)
	if err != nil {
		t.Fatal(err)
	}

	c, _, err := admin.NewCode("tablet")
	if err != nil {
		t.Fatal(err)
	}
	d, token, err := api.Pair(c)
	if err != nil {
		t.Fatalf("API could not use a code made by admin: %v", err)
	}

	if err := admin.Revoke(d.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := api.Authenticate(token); !errors.Is(err, ErrUnknownToken) {
		t.Errorf("API still accepts a token revoked by admin: %v", err)
	}
}

func TestConcurrentPairsUseACodeOnce(t *testing.T) {
	s, _, _ := newStore(t)
	c, _, err := s.NewCode("tablet")
	if err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	ok := 0
	for range 20 {
		wg.Go(func() {
			if _, _, err := s.Pair(c); err == nil {
				mu.Lock()
				ok++
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	if ok != 1 {
		t.Errorf("code used %d times, want 1", ok)
	}
}

func TestFileHoldsOnlyHashes(t *testing.T) {
	s, _, path := newStore(t)
	c, _, _ := s.NewCode("tablet")
	pending, _, _ := s.NewCode("phone")
	_, token, err := s.Pair(c)
	if err != nil {
		t.Fatal(err)
	}

	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{token, pending} {
		if strings.Contains(string(b), secret) {
			t.Errorf("device file contains a secret in clear: %s", secret)
		}
	}
	if !isWindows() {
		info, _ := os.Stat(path)
		if perm := info.Mode().Perm(); perm != 0o600 {
			t.Errorf("permissions %v, want 0600", perm)
		}
	}
}

func TestStaleLockIsTakenOver(t *testing.T) {
	s, _, path := newStore(t)
	lock := path + ".lock"
	if err := os.WriteFile(lock, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-2 * lockStale)
	if err := os.Chtimes(lock, old, old); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.NewCode("tablet"); err != nil {
		t.Errorf("NewCode with a stale lock: %v", err)
	}
	if _, err := os.Stat(lock); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("lock file left behind: %v", err)
	}
}

func TestExpiredCodesAreDropped(t *testing.T) {
	s, clk, path := newStore(t)
	if _, _, err := s.NewCode("tablet"); err != nil {
		t.Fatal(err)
	}
	clk.add(CodeTTL + time.Minute)
	if _, _, err := s.NewCode("phone"); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(path)
	if n := strings.Count(string(b), `"hash"`); n != 1 {
		t.Errorf("file keeps %d codes, want only the live one", n)
	}
}
