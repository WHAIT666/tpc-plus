package httpapi

import (
	"net/http"
	"testing"

	"github.com/WHAIT666/tpc-plus/backend/internal/engine/exact"
)

func reminder(t *testing.T, f *fixture) Reminder {
	t.Helper()
	status, raw := f.do(http.MethodGet, "/v1/reminder", nil)
	if status != http.StatusOK {
		t.Fatalf("status %d: %s", status, raw)
	}
	var r Reminder
	decode(t, raw, &r)
	return r
}

func TestNoCalendarNoReminder(t *testing.T) {
	if r := reminder(t, newFixture(t)); r.Remind {
		t.Fatalf("no calendar: %+v", r)
	}
}

// The fixture's day is 2026-12-03 (Lisbon).
func TestReminder(t *testing.T) {
	f, store := calendarFixture(t)
	if r := reminder(t, f); r.Remind {
		t.Fatalf("no tests: %+v", r)
	}

	addTest(t, store, "2026-12-03") // today: no reminder on the test day
	if r := reminder(t, f); r.Remind {
		t.Fatalf("test day: %+v", r)
	}

	if _, err := store.Add("hgp", "2026-12-04", nil); err != nil { // no exercises for HGP yet
		t.Fatal(err)
	}
	mat := addTest(t, store, "2026-12-08")
	addTest(t, store, "2026-12-30") // beyond 7 days
	r := reminder(t, f)
	if !r.Remind || r.Test == nil || r.Test.Id != mat.ID || r.Test.DaysLeft != 5 {
		t.Fatalf("maths test in 5 days, nothing done today: %+v", r)
	}

	// One exercise is not studying.
	s := f.startSession(exact.SkillEquivalentFractions, 1)
	f.answer(s.SessionId, 1, s.Exercises[0].Ref, f.right(s.Exercises[0].Ref))
	if r := reminder(t, f); !r.Remind {
		t.Fatal("one exercise must not silence the reminder")
	}

	for i, e := range s.Exercises[1:] {
		f.answer(s.SessionId, i+2, e.Ref, "999")
	}
	if r := reminder(t, f); r.Remind {
		t.Fatalf("a finished session today silences it: %+v", r)
	}
}
