package attemptlog

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"
)

// play records a session for device on skill at level, with the outcomes
// given for positions 1, 2, … (fewer than 5 means unfinished).
func play(t *testing.T, l *Log, id, device, skill string, level int, outcomes ...string) {
	t.Helper()
	if err := l.StartSession(Session{ID: id, Device: device, Skill: skill, Level: level, Refs: []string{"a", "b", "c", "d", "e"}, Started: time.Now()}); err != nil {
		t.Fatal(err)
	}
	for i, o := range outcomes {
		if _, _, err := l.RecordAttempt(Event{Type: TypeAttempt, Device: device, Session: id, Position: i + 1, Ref: fmt.Sprint(i), Outcome: o}); err != nil {
			t.Fatal(err)
		}
	}
}

// "Studied today" means a finished session that day, in her time zone: one
// exercise is not studying.
func TestCompletedOn(t *testing.T) {
	l, err := Open(filepath.Join(t.TempDir(), "attempts.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	lisbon, _ := time.LoadLocation("Europe/Lisbon")
	day := func(s string) time.Time { d, _ := time.ParseInLocation(time.DateTime, s, lisbon); return d }

	start := func(id string, at time.Time, outcomes ...string) {
		t.Helper()
		if err := l.StartSession(Session{ID: id, Device: "d_1", Skill: "mat.a", Level: 1, Refs: []string{"a", "b", "c", "d", "e"}, Started: at}); err != nil {
			t.Fatal(err)
		}
		for i, o := range outcomes {
			if _, _, err := l.RecordAttempt(Event{Type: TypeAttempt, Device: "d_1", Session: id, Position: i + 1, Outcome: o}); err != nil {
				t.Fatal(err)
			}
		}
	}
	five := []string{"wrong", "wrong", "correct", "wrong", "wrong"}
	start("s1", day("2026-12-14 10:00:00"), "correct") // one exercise only
	start("s2", day("2026-12-13 23:30:00"), five...)   // yesterday, Lisbon time
	if got := l.CompletedOn("d_1", day("2026-12-14 17:30:00"), lisbon); got != 0 {
		t.Fatalf("one exercise and yesterday's session: %d, want 0", got)
	}
	start("s3", day("2026-12-14 16:00:00"), five...)
	if got := l.CompletedOn("d_1", day("2026-12-14 17:30:00"), lisbon); got != 1 {
		t.Fatalf("a finished session today: %d, want 1", got)
	}
	if got := l.CompletedOn("d_2", day("2026-12-14 17:30:00"), lisbon); got != 0 {
		t.Fatalf("another device: %d, want 0", got)
	}
}

func TestUnlockedLevels(t *testing.T) {
	l, err := Open(filepath.Join(t.TempDir(), "attempts.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	const skill, other = "mat.a", "mat.b"
	unlocked := func(device, s string) int { return l.Unlocked(device, s, 3, 5, 4) }

	if got := unlocked("d_1", skill); got != 1 {
		t.Fatalf("new device: %d, want 1", got)
	}

	play(t, l, "s1", "d_1", skill, 1, "correct", "wrong", "correct", "not_simplified", "correct") // 3 of 5
	play(t, l, "s2", "d_1", skill, 1, "correct", "correct", "correct", "correct")                 // 4, unfinished
	if got := unlocked("d_1", skill); got != 1 {
		t.Fatalf("3 of 5 and an unfinished session: %d, want 1", got)
	}

	play(t, l, "s3", "d_1", skill, 1, "correct", "correct", "wrong", "correct", "correct") // 4 of 5
	if got := unlocked("d_1", skill); got != 2 {
		t.Fatalf("4 of 5 on level 1: %d, want 2", got)
	}
	if unlocked("d_2", skill) != 1 || unlocked("d_1", other) != 1 {
		t.Fatal("a pass unlocks only that device's skill")
	}

	play(t, l, "s4", "d_1", skill, 3, "correct", "correct", "correct", "correct", "correct")
	if got := unlocked("d_1", skill); got != 3 {
		t.Fatalf("a pass on the top level: %d, want 3 (never beyond)", got)
	}

	// A test review is logged under its own label, never a skill's.
	play(t, l, "s5", "d_1", "review:t_00000001", 1, "correct", "correct", "correct", "correct", "correct")
	if unlocked("d_1", other) != 1 {
		t.Fatal("a test review unlocked a topic")
	}
}
