package attemptlog

import (
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestReportCountsDaysInTheChildsTimeZone(t *testing.T) {
	lisbon, err := time.LoadLocation("Europe/Lisbon")
	if err != nil {
		t.Fatal(err)
	}
	at := func(s string) time.Time {
		tm, err := time.Parse(time.RFC3339, s)
		if err != nil {
			t.Fatal(err)
		}
		return tm
	}
	attempts := func(session string, outcomes ...string) []Event {
		var out []Event
		for i, o := range outcomes {
			out = append(out, Event{Type: TypeAttempt, Session: session, Position: i + 1, Outcome: o})
		}
		return out
	}

	five := []string{"a", "b", "c", "d", "e"}
	var events []Event
	// Day 1: one complete session (4 of 5 correct) and one abandoned.
	events = append(events, Event{Type: TypeSession, Session: "s1", Device: "d_tab", Refs: five, Time: at("2026-12-03T17:00:00Z")})
	events = append(events, attempts("s1", "correct", "correct", "wrong", "correct", "correct")...)
	events = append(events, Event{Type: TypeSession, Session: "s2", Device: "d_tab", Refs: five, Time: at("2026-12-03T17:30:00Z")})
	events = append(events, attempts("s2", "wrong", "correct")...)
	// A retry of s1's first answer must not count twice.
	events = append(events, Event{Type: TypeAttempt, Session: "s1", Position: 1, Outcome: "wrong"})
	// Day 2 in Lisbon (summer time would shift this; December is UTC+0, so
	// 23:30Z is still the 4th).
	events = append(events, Event{Type: TypeSession, Session: "s3", Device: "d_tab", Refs: five, Time: at("2026-12-04T23:30:00Z")})
	events = append(events, attempts("s3", "correct", "correct", "correct", "correct", "correct")...)
	// Another device.
	events = append(events, Event{Type: TypeSession, Session: "s4", Device: "d_phone", Refs: five, Time: at("2026-12-04T10:00:00Z")})

	got := Report(events, lisbon)
	want := []Day{
		{Device: "d_phone", Date: "2026-12-04", Started: 1, Completed: 0, Answers: 0, Correct: 0},
		{Device: "d_tab", Date: "2026-12-03", Started: 2, Completed: 1, Answers: 7, Correct: 5},
		{Device: "d_tab", Date: "2026-12-04", Started: 1, Completed: 1, Answers: 5, Correct: 5},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Report =\n%+v\nwant\n%+v", got, want)
	}
}

// In summer Lisbon is UTC+1, so a session at 23:30 UTC belongs to the next
// day there.
func TestReportUsesLocalDates(t *testing.T) {
	lisbon, err := time.LoadLocation("Europe/Lisbon")
	if err != nil {
		t.Fatal(err)
	}
	events := []Event{{Type: TypeSession, Session: "s", Device: "d", Time: time.Date(2027, 6, 1, 23, 30, 0, 0, time.UTC)}}
	if got := Report(events, lisbon)[0].Date; got != "2027-06-02" {
		t.Errorf("date = %s, want 2027-06-02", got)
	}
}

func TestReadAllWhileTheLogIsOpen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "attempts.jsonl")
	l := open(t, path)
	if err := l.StartSession(session("s_1")); err != nil {
		t.Fatal(err)
	}
	events, skipped, err := ReadAll(path)
	if err != nil || skipped != 0 || len(events) != 1 || events[0].Session != "s_1" {
		t.Errorf("ReadAll = %+v, %d, %v", events, skipped, err)
	}

	if events, _, err := ReadAll(filepath.Join(t.TempDir(), "missing.jsonl")); err != nil || events != nil {
		t.Errorf("ReadAll(missing) = %v, %v", events, err)
	}
}
