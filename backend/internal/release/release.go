// Package release keeps the newest app release the server offers for the
// in-app update (ADR-023). The release workflow sets it with
// `admin release set`; the API reads it without a restart.
package release

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sync"
	"time"
)

// ErrInvalid is returned for a release with a missing or malformed field.
var ErrInvalid = errors.New("invalid release")

// Release is one published app version.
type Release struct {
	VersionCode int    `json:"version_code"`
	VersionName string `json:"version_name"`
	APKURL      string `json:"apk_url"`
	SHA256      string `json:"sha256"`
}

var sha256Pattern = regexp.MustCompile(`^[a-f0-9]{64}$`)

// Validate checks every field, so the app never downloads from a bad URL or
// installs a file it cannot verify.
func (r Release) Validate() error {
	if r.VersionCode < 1 || r.VersionName == "" {
		return fmt.Errorf("%w: version %d %q", ErrInvalid, r.VersionCode, r.VersionName)
	}
	u, err := url.Parse(r.APKURL)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return fmt.Errorf("%w: apk url %q must be https", ErrInvalid, r.APKURL)
	}
	if !sha256Pattern.MatchString(r.SHA256) {
		return fmt.Errorf("%w: sha256 %q", ErrInvalid, r.SHA256)
	}
	return nil
}

// Store is the release file.
type Store struct {
	path string

	mu      sync.Mutex
	current *Release
	modTime time.Time
	size    int64
}

// Open opens the store at path; a missing file means no release yet.
func Open(path string) (*Store, error) {
	s := &Store{path: path}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.reloadLocked(true); err != nil {
		return nil, fmt.Errorf("open release: %w", err)
	}
	return s, nil
}

// Latest returns the newest release, or nil when none was published.
func (s *Store) Latest() (*Release, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.reloadLocked(false); err != nil {
		return nil, err
	}
	if s.current == nil {
		return nil, nil
	}
	r := *s.current
	return &r, nil
}

// Set publishes a release. It must be valid and newer than the current one,
// so a mistake cannot send devices back to an older version.
func (s *Store) Set(r Release) error {
	if err := r.Validate(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.reloadLocked(true); err != nil {
		return err
	}
	if s.current != nil && r.VersionCode <= s.current.VersionCode {
		return fmt.Errorf("%w: version code %d is not newer than %d", ErrInvalid, r.VersionCode, s.current.VersionCode)
	}

	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(s.path), ".release-*.tmp")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	if _, err := tmp.Write(append(b, '\n')); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), s.path); err != nil {
		return err
	}
	return s.reloadLocked(true)
}

func (s *Store) reloadLocked(force bool) error {
	info, err := os.Stat(s.path)
	if errors.Is(err, os.ErrNotExist) {
		s.current = nil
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
	var r Release
	if err := json.Unmarshal(b, &r); err != nil {
		return fmt.Errorf("read %s: %w", s.path, err)
	}
	s.current, s.modTime, s.size = &r, info.ModTime(), info.Size()
	return nil
}
