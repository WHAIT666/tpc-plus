// Package calendar keeps the child's school tests and decides how they order
// her practice (ADR-024). An adult enters each test with `admin tests add`;
// the API only reads them.
//
// A test holds a subject, a date and, when known, the topics it covers. It
// never holds free text: the dates are her school data, kept on the server
// only.
package calendar

import (
	"crypto/rand"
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
	// Window is how many days ahead a test is shown, counting the test day
	// as 0.
	Window = 7

	// ReviewDays is how many days before a test a review session is offered.
	// Not on the test day itself: practice should be a habit, not pressure.
	ReviewDays = 3
)

// Subjects are the subjects a test can be for, with the title the child sees.
var Subjects = map[string]string{
	"mat": "Matemática",
	"hgp": "História e Geografia de Portugal",
}

var (
	// ErrUnknownSubject is returned for a subject not in Subjects.
	ErrUnknownSubject = errors.New("unknown subject")

	// ErrBadDate is returned for a date not written as YYYY-MM-DD.
	ErrBadDate = errors.New("date must be YYYY-MM-DD")

	// ErrUnknownTest is returned for a test ID that is not in the calendar.
	ErrUnknownTest = errors.New("unknown test")
)

// Test is one school test.
type Test struct {
	ID      string   `json:"id"`
	Subject string   `json:"subject"`
	Date    string   `json:"date"` // YYYY-MM-DD, her local date
	Topics  []string `json:"topics,omitempty"`
}

// Upcoming is a test inside the window, as the rule sees it today.
type Upcoming struct {
	Test
	SubjectTitle  string
	DaysLeft      int
	ReviewOffered bool
}

// DaysLeft returns the whole days from today to date, both read as calendar
// dates: 0 on the test day, negative after it.
func DaysLeft(today time.Time, date string) (int, error) {
	d, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return 0, fmt.Errorf("%q: %w", date, ErrBadDate)
	}
	t := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)
	return int(d.Sub(t).Hours() / 24), nil
}

// Rule returns the tests inside the window on the given day (a date in her
// time zone), soonest first, with whether a review is offered.
//
//	days left   7..4   3..1    0 (test day)   < 0
//	shown       yes    yes     yes            no
//	review      no     yes     no             no
func Rule(tests []Test, today time.Time) []Upcoming {
	var out []Upcoming
	for _, u := range Ahead(tests, today) {
		if u.DaysLeft <= Window {
			out = append(out, u)
		}
	}
	return out
}

// Ahead returns every test from today on, soonest first, for the calendar
// screen. The review rule is the same as in Rule.
func Ahead(tests []Test, today time.Time) []Upcoming {
	var out []Upcoming
	for _, t := range tests {
		days, err := DaysLeft(today, t.Date)
		if err != nil || days < 0 {
			continue
		}
		out = append(out, Upcoming{
			Test:          t,
			SubjectTitle:  Subjects[t.Subject],
			DaysLeft:      days,
			ReviewOffered: days >= 1 && days <= ReviewDays,
		})
	}
	slices.SortStableFunc(out, func(a, b Upcoming) int { return a.DaysLeft - b.DaysLeft })
	return out
}

// Store is the calendar file. cmd/admin writes it, the API reads it and
// picks up changes without a restart.
type Store struct {
	path string

	mu      sync.Mutex
	tests   []Test
	modTime time.Time
	size    int64
}

// Open opens the calendar at path; a missing file is an empty calendar.
func Open(path string) (*Store, error) {
	s := &Store{path: path}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.reloadLocked(true); err != nil {
		return nil, fmt.Errorf("open calendar: %w", err)
	}
	return s, nil
}

// Tests returns every test, soonest first.
func (s *Store) Tests() ([]Test, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.reloadLocked(false); err != nil {
		return nil, err
	}
	return slices.Clone(s.tests), nil
}

// Find returns the test with the given ID.
func (s *Store) Find(id string) (Test, error) {
	tests, err := s.Tests()
	if err != nil {
		return Test{}, err
	}
	for _, t := range tests {
		if t.ID == id {
			return t, nil
		}
	}
	return Test{}, fmt.Errorf("test %s: %w", id, ErrUnknownTest)
}

// Add adds a test and returns it with its new ID. Topics are checked by the
// caller, which knows the catalogue.
func (s *Store) Add(subject, date string, topics []string) (Test, error) {
	if _, ok := Subjects[subject]; !ok {
		return Test{}, fmt.Errorf("add test: %q: %w", subject, ErrUnknownSubject)
	}
	if _, err := time.Parse(time.DateOnly, date); err != nil {
		return Test{}, fmt.Errorf("add test: %q: %w", date, ErrBadDate)
	}
	id, err := newID()
	if err != nil {
		return Test{}, err
	}
	t := Test{ID: id, Subject: subject, Date: date, Topics: slices.Clone(topics)}

	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.reloadLocked(true); err != nil {
		return Test{}, err
	}
	next := append(slices.Clone(s.tests), t)
	if err := s.writeLocked(next); err != nil {
		return Test{}, fmt.Errorf("add test: %w", err)
	}
	return t, nil
}

// Remove deletes a test.
func (s *Store) Remove(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.reloadLocked(true); err != nil {
		return err
	}
	i := slices.IndexFunc(s.tests, func(t Test) bool { return t.ID == id })
	if i < 0 {
		return fmt.Errorf("remove test %s: %w", id, ErrUnknownTest)
	}
	return s.writeLocked(slices.Delete(slices.Clone(s.tests), i, i+1))
}

func (s *Store) reloadLocked(force bool) error {
	info, err := os.Stat(s.path)
	if errors.Is(err, os.ErrNotExist) {
		s.tests, s.modTime, s.size = nil, time.Time{}, 0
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
	var tests []Test
	if err := json.Unmarshal(b, &tests); err != nil {
		return fmt.Errorf("read %s: %w", s.path, err)
	}
	slices.SortStableFunc(tests, func(a, b Test) int {
		switch {
		case a.Date < b.Date:
			return -1
		case a.Date > b.Date:
			return 1
		default:
			return 0
		}
	})
	s.tests, s.modTime, s.size = tests, info.ModTime(), info.Size()
	return nil
}

// writeLocked replaces the file atomically, 0600.
func (s *Store) writeLocked(tests []Test) error {
	if tests == nil {
		tests = []Test{}
	}
	b, err := json.MarshalIndent(tests, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(s.path), ".tests-*.tmp")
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
	if err := os.Chmod(tmp.Name(), 0o600); err != nil && os.PathSeparator != '\\' {
		return err
	}
	if err := os.Rename(tmp.Name(), s.path); err != nil {
		return err
	}
	return s.reloadLocked(true)
}

func newID() (string, error) {
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("test id: %w", err)
	}
	return "t_" + hex.EncodeToString(b), nil
}
