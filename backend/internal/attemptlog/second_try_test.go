package attemptlog

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func attempt(pos, try int, outcome string) Event {
	return Event{Time: t0, Device: "d_1", Session: "s1", Position: pos, Ref: "a", Answer: outcome, Outcome: outcome, Try: try}
}

// A second try is kept next to the first answer, never instead of it, also
// after a restart and when the request is repeated.
func TestSecondTryKeepsTheFirstAnswer(t *testing.T) {
	path := filepath.Join(t.TempDir(), "attempts.jsonl")
	l := open(t, path)
	if err := l.StartSession(session("s1")); err != nil {
		t.Fatal(err)
	}
	for _, e := range []Event{attempt(1, 0, "wrong"), attempt(1, SecondTry, "correct")} {
		if _, recorded, err := l.RecordAttempt(e); err != nil || !recorded {
			t.Fatalf("RecordAttempt(try %d) = %v, %v; want recorded", e.Try, recorded, err)
		}
	}
	final, recorded, err := l.RecordAttempt(attempt(1, SecondTry, "wrong"))
	if err != nil || recorded || final.Outcome != "correct" {
		t.Errorf("repeated second try = %+v, %v, %v; want the recorded one", final, recorded, err)
	}

	check := func(l *Log) {
		t.Helper()
		if e, ok := l.Graded("s1", 1); !ok || e.Outcome != "wrong" {
			t.Errorf("Graded = %+v, %v; want the first answer", e, ok)
		}
		if e, ok := l.Retried("s1", 1); !ok || e.Outcome != "correct" {
			t.Errorf("Retried = %+v, %v; want the second answer", e, ok)
		}
	}
	check(l)
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	check(open(t, path))
}

// A log from before second tries, followed by one: old lines are first
// answers, and progress counts first answers only.
func TestProgressCountsFirstAnswers(t *testing.T) {
	path := filepath.Join(t.TempDir(), "attempts.jsonl")
	old := `{"type":"session","t":"2026-12-03T17:42:10Z","device":"d_1","session":"s1","skill":"x","level":1,"refs":["a","b","c","d","e"]}
{"type":"attempt","t":"2026-12-03T17:42:20Z","device":"d_1","session":"s1","position":1,"outcome":"correct"}
{"type":"attempt","t":"2026-12-03T17:42:30Z","device":"d_1","session":"s1","position":2,"outcome":"correct"}
{"type":"attempt","t":"2026-12-03T17:42:40Z","device":"d_1","session":"s1","position":3,"outcome":"correct"}
{"type":"attempt","t":"2026-12-03T17:42:50Z","device":"d_1","session":"s1","position":4,"outcome":"wrong"}
`
	if err := os.WriteFile(path, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	l := open(t, path)
	for _, e := range []Event{attempt(4, SecondTry, "correct"), attempt(5, 0, "wrong")} {
		if _, recorded, err := l.RecordAttempt(e); err != nil || !recorded {
			t.Fatalf("RecordAttempt: %v, %v", recorded, err)
		}
	}

	if got := l.Unlocked("d_1", "x", 3, 5, 4); got != 1 {
		t.Errorf("Unlocked = %d; 3 right at first and 1 on the second try must not pass 4 of 5", got)
	}
	// She left after missing the last one: every exercise has an answer.
	if got := l.CompletedOn("d_1", t0, time.UTC, 5); got != 1 {
		t.Errorf("CompletedOn = %d, want 1", got)
	}

	events, skipped, err := ReadAll(path)
	if err != nil || skipped != 0 {
		t.Fatalf("ReadAll: %d skipped, %v", skipped, err)
	}
	got := Report(events, time.UTC, 5)
	want := Day{Device: "d_1", Date: "2026-12-03", Started: 1, Completed: 1, Answers: 5, Correct: 3, Recovered: 1}
	if len(got) != 1 || got[0] != want {
		t.Errorf("Report = %+v, want %+v", got, want)
	}
}
