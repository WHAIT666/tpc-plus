// Package attemptlog keeps the M2 record of sessions and graded answers in
// an append-only JSONL file (ADR-021). M3 replaces it with Postgres.
//
// Each line is one Event. On Open the file is read back to rebuild the
// index of sessions and graded positions, so a restart loses nothing and a
// retried answer is never counted twice. The log holds no names and no free
// text beyond what the child typed as an answer.
package attemptlog

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"sync"
	"time"
)

// Event types.
const (
	TypeSession = "session"
	TypeAttempt = "attempt"
	TypeStep    = "step"
)

// ErrDuplicateSession is returned when a session ID is already in the log.
var ErrDuplicateSession = errors.New("session already exists")

// Event is one line of the log.
type Event struct {
	Type    string    `json:"type"`
	Time    time.Time `json:"t"`
	Device  string    `json:"device"`
	Session string    `json:"session"`

	// For TypeSession: what was started, and the reference of each exercise
	// in order.
	Skill string   `json:"skill,omitempty"`
	Level int      `json:"level,omitempty"`
	Refs  []string `json:"refs,omitempty"`

	// For TypeAttempt: one graded answer. Position counts from 1.
	Position int    `json:"position,omitempty"`
	Ref      string `json:"ref,omitempty"`
	Answer   string `json:"answer,omitempty"`
	Outcome  string `json:"outcome,omitempty"`

	// Try counts her answers to the same exercise (ADR-026): 2 for the
	// second, and so on. The first one leaves it out, so lines written
	// before there were more tries still read as first answers.
	Try int `json:"try,omitempty"`

	// For TypeStep: which question of the guided conversation Answer is
	// for, from 1 (ADR-027). Try counts her answers to that question.
	Step int `json:"step,omitempty"`
}

// IsRetry reports whether the attempt came after a wrong answer to the same
// exercise. Progress (Unlocked, Report.Correct) counts first answers only.
func (e Event) IsRetry() bool { return e.Try > 1 }

// Session is a started session.
type Session struct {
	ID      string
	Device  string
	Skill   string
	Level   int
	Refs    []string
	Started time.Time
}

type position struct {
	session string
	n       int
}

// retry is a later answer to the exercise at a position, from try 2.
type retry struct {
	position
	try int
}

// Log is the attempt log. It is safe for concurrent use.
type Log struct {
	mu       sync.Mutex
	f        *os.File
	sessions map[string]Session
	graded   map[position]Event // the first answer for each position
	retried  map[retry]Event    // the later ones, where there were any
	skipped  int
}

// Open reads the log at path, creating it if needed, and keeps it open for
// appending. Lines that cannot be read (a write cut short by a crash) are
// skipped and counted; see Skipped.
func Open(path string) (*Log, error) {
	l := &Log{sessions: map[string]Session{}, graded: map[position]Event{}, retried: map[retry]Event{}}

	if err := l.load(path); err != nil {
		return nil, fmt.Errorf("open attempt log: %w", err)
	}

	// 0600: the log is about a child; only the service user may read it.
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open attempt log: %w", err)
	}
	l.f = f
	return l, nil
}

func (l *Log) load(path string) error {
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }() // read-only: nothing to lose on close

	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		var e Event
		if err := json.Unmarshal(sc.Bytes(), &e); err != nil {
			l.skipped++
			continue
		}
		l.apply(e)
	}
	return sc.Err()
}

// apply adds an event to the in-memory index. Callers hold mu, or own l.
func (l *Log) apply(e Event) {
	switch e.Type {
	case TypeSession:
		l.sessions[e.Session] = Session{
			ID: e.Session, Device: e.Device, Skill: e.Skill, Level: e.Level,
			Refs: e.Refs, Started: e.Time,
		}
	case TypeAttempt:
		if _, done := l.recorded(e); done {
			return // the first answer for a try is the one that counts
		}
		k := position{e.Session, e.Position}
		if e.IsRetry() {
			l.retried[retry{k, e.Try}] = e
		} else {
			l.graded[k] = e
		}
	case TypeStep:
		// Kept in the file to see where she gets stuck; counts for nothing.
	default:
		l.skipped++
	}
}

// recorded returns the answer already kept for e's position and try, if
// there is one.
func (l *Log) recorded(e Event) (prev Event, ok bool) {
	k := position{e.Session, e.Position}
	if e.IsRetry() {
		prev, ok = l.retried[retry{k, e.Try}]
	} else {
		prev, ok = l.graded[k]
	}
	return prev, ok
}

// Unlocked returns the highest level of skill this device may start: one
// above the highest level it passed, at least 1 and at most levels. A level
// is passed by a finished session (sessionLength graded answers) with at
// least need right on the first try. Test reviews are logged under their own label, so they
// never unlock anything.
func (l *Log) Unlocked(device, skill string, levels, sessionLength, need int) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	unlocked := 1
	for _, s := range l.sessions {
		if s.Device != device || s.Skill != skill || s.Level+1 <= unlocked {
			continue
		}
		graded, right := 0, 0
		for n := 1; n <= sessionLength; n++ {
			if e, ok := l.graded[position{s.ID, n}]; ok {
				graded++
				if e.Outcome == "correct" {
					right++
				}
			}
		}
		if graded == sessionLength && right >= need {
			unlocked = s.Level + 1
		}
	}
	return min(unlocked, levels)
}

// CompletedOn counts the device's sessions started on the same calendar day
// as now, in loc, that have every one of their sessionLength answers
// graded. A single exercise is not studying.
func (l *Log) CompletedOn(device string, now time.Time, loc *time.Location, sessionLength int) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	today := now.In(loc).Format(time.DateOnly)
	done := 0
	for _, s := range l.sessions {
		if s.Device != device || s.Started.In(loc).Format(time.DateOnly) != today {
			continue
		}
		graded := 0
		for n := 1; n <= sessionLength; n++ {
			if _, ok := l.graded[position{s.ID, n}]; ok {
				graded++
			}
		}
		if graded == sessionLength {
			done++
		}
	}
	return done
}

// Skipped returns how many lines Open could not read.
func (l *Log) Skipped() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.skipped
}

// StartSession records a new session.
func (l *Log) StartSession(s Session) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if _, ok := l.sessions[s.ID]; ok {
		return fmt.Errorf("start session %s: %w", s.ID, ErrDuplicateSession)
	}
	e := Event{
		Type: TypeSession, Time: s.Started.UTC(), Device: s.Device, Session: s.ID,
		Skill: s.Skill, Level: s.Level, Refs: slices.Clone(s.Refs),
	}
	if err := l.write(e); err != nil {
		return fmt.Errorf("start session %s: %w", s.ID, err)
	}
	l.apply(e)
	return nil
}

// Session returns a started session.
func (l *Log) Session(id string) (Session, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	s, ok := l.sessions[id]
	s.Refs = slices.Clone(s.Refs)
	return s, ok
}

// Graded returns the first graded answer for a session's position, if there
// is one.
func (l *Log) Graded(session string, pos int) (Event, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	e, ok := l.graded[position{session, pos}]
	return e, ok
}

// Try returns the answer given on a try at a session's position, from 1, if
// there is one.
func (l *Log) Try(session string, pos, try int) (Event, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.recorded(Event{Session: session, Position: pos, Try: try})
}

// RecordAttempt stores a graded answer unless that position already has
// one for the same try. It returns the event that is now final for the position, and whether
// it is the one just given.
func (l *Log) RecordAttempt(e Event) (final Event, recorded bool, err error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if prev, done := l.recorded(e); done {
		return prev, false, nil
	}
	e.Type = TypeAttempt
	e.Time = e.Time.UTC()
	if err := l.write(e); err != nil {
		return Event{}, false, fmt.Errorf("record attempt: %w", err)
	}
	l.apply(e)
	return e, true, nil
}

// RecordStep stores an answer to one question of the guided conversation.
func (l *Log) RecordStep(e Event) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	e.Type = TypeStep
	e.Time = e.Time.UTC()
	if err := l.write(e); err != nil {
		return fmt.Errorf("record step: %w", err)
	}
	return nil
}

// write appends one event as a single line and flushes it to disk, so an
// answer the child saw graded survives a crash.
func (l *Log) write(e Event) error {
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	if _, err := l.f.Write(append(b, '\n')); err != nil {
		return err
	}
	return l.f.Sync()
}

// Close closes the file.
func (l *Log) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.f.Close()
}
