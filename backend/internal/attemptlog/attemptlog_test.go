package attemptlog

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 3, 17, 42, 10, 0, time.UTC)

func open(t *testing.T, path string) *Log {
	t.Helper()
	l, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	return l
}

func session(id string) Session {
	return Session{ID: id, Device: "d_1", Skill: "mat.fracoes_equivalentes", Level: 2,
		Refs: []string{"a", "b", "c", "d", "e"}, Started: t0}
}

func TestSessionsAndAttemptsSurviveARestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "attempts.jsonl")

	l := open(t, path)
	if err := l.StartSession(session("s_1")); err != nil {
		t.Fatal(err)
	}
	if _, _, err := l.RecordAttempt(Event{Time: t0, Device: "d_1", Session: "s_1", Position: 1, Ref: "a", Answer: "3/4", Outcome: "correct"}); err != nil {
		t.Fatal(err)
	}
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}

	l = open(t, path)
	s, ok := l.Session("s_1")
	if !ok || s.Device != "d_1" || s.Level != 2 || len(s.Refs) != 5 || !s.Started.Equal(t0) {
		t.Fatalf("Session after restart = %+v, %v", s, ok)
	}
	e, ok := l.Graded("s_1", 1)
	if !ok || e.Answer != "3/4" || e.Outcome != "correct" {
		t.Fatalf("Graded after restart = %+v, %v", e, ok)
	}
	if _, ok := l.Graded("s_1", 2); ok {
		t.Error("position 2 graded without an answer")
	}
}

func TestFirstGradedAnswerIsFinal(t *testing.T) {
	path := filepath.Join(t.TempDir(), "attempts.jsonl")
	l := open(t, path)

	first := Event{Session: "s_1", Position: 3, Answer: "2", Outcome: "correct"}
	if _, recorded, err := l.RecordAttempt(first); err != nil || !recorded {
		t.Fatalf("first RecordAttempt = %v, %v", recorded, err)
	}
	final, recorded, err := l.RecordAttempt(Event{Session: "s_1", Position: 3, Answer: "1", Outcome: "wrong"})
	if err != nil || recorded || final.Answer != "2" {
		t.Fatalf("second RecordAttempt = %+v, %v, %v; want the first answer kept", final, recorded, err)
	}

	if n := countLines(t, path); n != 1 {
		t.Errorf("log has %d lines, want 1", n)
	}
}

func TestConcurrentRetriesRecordOnce(t *testing.T) {
	path := filepath.Join(t.TempDir(), "attempts.jsonl")
	l := open(t, path)

	var wg sync.WaitGroup
	var mu sync.Mutex
	recordedCount := 0
	for range 50 {
		wg.Go(func() {
			_, recorded, err := l.RecordAttempt(Event{Session: "s_1", Position: 1, Answer: "3/4", Outcome: "correct"})
			if err != nil {
				t.Error(err)
			}
			if recorded {
				mu.Lock()
				recordedCount++
				mu.Unlock()
			}
		})
	}
	wg.Wait()

	if recordedCount != 1 {
		t.Errorf("recorded %d times, want 1", recordedCount)
	}
	if n := countLines(t, path); n != 1 {
		t.Errorf("log has %d lines, want 1", n)
	}
}

func TestDuplicateSessionIsRejected(t *testing.T) {
	l := open(t, filepath.Join(t.TempDir(), "attempts.jsonl"))
	if err := l.StartSession(session("s_1")); err != nil {
		t.Fatal(err)
	}
	if err := l.StartSession(session("s_1")); !errors.Is(err, ErrDuplicateSession) {
		t.Errorf("error = %v, want %v", err, ErrDuplicateSession)
	}
}

func TestUnreadableLinesAreSkipped(t *testing.T) {
	path := filepath.Join(t.TempDir(), "attempts.jsonl")
	content := `{"type":"session","t":"2026-12-03T17:42:10Z","device":"d_1","session":"s_1","skill":"x.y","level":1,"refs":["a"]}
not json
{"type":"mystery","session":"s_1"}
{"type":"attempt","t":"2026-12-03T17:43:00Z","device":"d_1","session":"s_1","position":1,"ref":"a","answer":"2","outcome":"wrong"}
{"type":"attempt","t":"2026-12-03T17:4`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	l := open(t, path)
	if got := l.Skipped(); got != 3 {
		t.Errorf("Skipped() = %d, want 3", got)
	}
	if _, ok := l.Session("s_1"); !ok {
		t.Error("session lost")
	}
	if e, ok := l.Graded("s_1", 1); !ok || e.Outcome != "wrong" {
		t.Errorf("Graded = %+v, %v", e, ok)
	}
}

func TestLogFileIsPrivate(t *testing.T) {
	if os.PathSeparator == '\\' {
		t.Skip("Windows does not use Unix permission bits")
	}
	path := filepath.Join(t.TempDir(), "attempts.jsonl")
	open(t, path)
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("permissions = %v, want 0600", perm)
	}
}

func TestSessionReturnsACopy(t *testing.T) {
	l := open(t, filepath.Join(t.TempDir(), "attempts.jsonl"))
	if err := l.StartSession(session("s_1")); err != nil {
		t.Fatal(err)
	}
	s, _ := l.Session("s_1")
	s.Refs[0] = "changed"
	if again, _ := l.Session("s_1"); again.Refs[0] != "a" {
		t.Error("changing a returned session changed the log")
	}
}

func countLines(t *testing.T, path string) int {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Count(string(b), "\n")
}
