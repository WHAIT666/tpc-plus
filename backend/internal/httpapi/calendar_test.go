package httpapi

import (
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/WHAIT666/tpc-plus/backend/internal/calendar"
	"github.com/WHAIT666/tpc-plus/backend/internal/engine/exact"
)

// The fixture's clock is 2026-12-03 17:42 UTC, which is the same day in
// Lisbon in December.
func calendarFixture(t *testing.T) (*fixture, *calendar.Store) {
	t.Helper()
	store, err := calendar.Open(filepath.Join(t.TempDir(), "tests.json"))
	if err != nil {
		t.Fatal(err)
	}
	lisbon, err := time.LoadLocation("Europe/Lisbon")
	if err != nil {
		t.Fatal(err)
	}
	return newFixture(t, WithCalendar(store, lisbon)), store
}

func addTest(t *testing.T, store *calendar.Store, date string, topics ...string) calendar.Test {
	t.Helper()
	test, err := store.Add("mat", date, topics)
	if err != nil {
		t.Fatal(err)
	}
	return test
}

func TestUpcomingTests(t *testing.T) {
	f, store := calendarFixture(t)
	soon := addTest(t, store, "2026-12-05", exact.SkillEquivalentFractions)
	week := addTest(t, store, "2026-12-10")
	addTest(t, store, "2026-12-02") // over
	addTest(t, store, "2026-12-20") // not yet in the window

	status, raw := f.do(http.MethodGet, "/v1/tests/upcoming", nil)
	if status != http.StatusOK {
		t.Fatalf("status %d: %s", status, raw)
	}
	var got []UpcomingTest
	decode(t, raw, &got)

	if len(got) != 2 || got[0].Id != soon.ID || got[1].Id != week.ID {
		t.Fatalf("upcoming = %+v", got)
	}
	if got[0].DaysLeft != 2 || !got[0].ReviewOffered || got[0].SubjectTitle != "Matemática" {
		t.Errorf("2 days before: %+v", got[0])
	}
	if got[1].DaysLeft != 7 || got[1].ReviewOffered {
		t.Errorf("7 days before: %+v", got[1])
	}
	if !strings.Contains(string(raw), `"topics":[]`) {
		t.Errorf("a test without topics must send [] not null: %s", raw)
	}
}

// The calendar screen: every test from today on, soonest first, past ones
// left out, with the same review rule as the home screen.
func TestAllTests(t *testing.T) {
	f, store := calendarFixture(t)
	far := addTest(t, store, "2027-03-12")
	soon := addTest(t, store, "2026-12-05", exact.SkillEquivalentFractions)
	addTest(t, store, "2026-12-02") // over

	status, raw := f.do(http.MethodGet, "/v1/tests", nil)
	if status != http.StatusOK {
		t.Fatalf("status %d: %s", status, raw)
	}
	var got []UpcomingTest
	decode(t, raw, &got)
	if len(got) != 2 || got[0].Id != soon.ID || got[1].Id != far.ID {
		t.Fatalf("tests = %+v, want soon then far", got)
	}
	if !got[0].ReviewOffered || got[1].ReviewOffered || got[1].DaysLeft != 99 {
		t.Errorf("tests = %+v", got)
	}
}

func TestAllTestsWithoutACalendarIsEmpty(t *testing.T) {
	f := newFixture(t)
	status, raw := f.do(http.MethodGet, "/v1/tests", nil)
	if status != http.StatusOK || strings.TrimSpace(string(raw)) != "[]" {
		t.Errorf("GET /v1/tests = %d %s, want 200 []", status, raw)
	}
}

// HGP has no exercises until M5: its tests are shown, without a review.
func TestNoReviewForASubjectWithoutPractice(t *testing.T) {
	f, store := calendarFixture(t)
	hgp, err := store.Add("hgp", "2026-12-05", nil)
	if err != nil {
		t.Fatal(err)
	}

	_, raw := f.do(http.MethodGet, "/v1/tests/upcoming", nil)
	var got []UpcomingTest
	decode(t, raw, &got)
	if len(got) != 1 || got[0].Id != hgp.ID || got[0].ReviewOffered || got[0].SubjectTitle != "História e Geografia de Portugal" {
		t.Errorf("upcoming = %+v, want the HGP test without a review", got)
	}

	status, raw := f.do(http.MethodPost, "/v1/tests/"+hgp.ID+"/review", nil)
	assertError(t, status, raw, http.StatusNotFound, ErrorErrorCodeNotFound)
}

func TestReviewMixesTopicsAndLevels(t *testing.T) {
	f, store := calendarFixture(t)
	test := addTest(t, store, "2026-12-05", exact.SkillEquivalentFractions, exact.SkillFractionOfQuantity)

	status, raw := f.do(http.MethodPost, "/v1/tests/"+test.ID+"/review", nil)
	if status != http.StatusCreated {
		t.Fatalf("status %d: %s", status, raw)
	}
	var s Session
	decode(t, raw, &s)
	if s.TestId == nil || *s.TestId != test.ID || s.SkillId != nil || len(s.Exercises) != ReviewLength {
		t.Fatalf("review = %+v", s)
	}

	wantSkills := []string{exact.SkillEquivalentFractions, exact.SkillFractionOfQuantity}
	for i, ex := range s.Exercises {
		ref, err := exact.ParseRef(ex.Ref)
		if err != nil {
			t.Fatal(err)
		}
		if ref.SkillID != wantSkills[i%2] || ref.Level != i%3+1 {
			t.Errorf("exercise %d is %s level %d", i+1, ref.SkillID, ref.Level)
		}
	}

	// Answers go to the usual endpoint and are graded.
	_, res, _ := f.answer(s.SessionId, 1, s.Exercises[0].Ref, f.right(s.Exercises[0].Ref))
	if res.Outcome != Correct {
		t.Errorf("first review answer graded %s", res.Outcome)
	}
	// A review is longer than a practice session: its last one counts too.
	_, res, _ = f.answer(s.SessionId, ReviewLength, s.Exercises[ReviewLength-1].Ref, f.right(s.Exercises[ReviewLength-1].Ref))
	if res.Outcome != Correct {
		t.Errorf("last review answer graded %s", res.Outcome)
	}
}

func TestReviewWithoutTopicsUsesEveryMathsSkill(t *testing.T) {
	f, store := calendarFixture(t)
	test := addTest(t, store, "2026-12-04")

	status, raw := f.do(http.MethodPost, "/v1/tests/"+test.ID+"/review", nil)
	if status != http.StatusCreated {
		t.Fatalf("status %d: %s", status, raw)
	}
	var s Session
	decode(t, raw, &s)
	seen := map[string]bool{}
	for _, ex := range s.Exercises {
		ref, _ := exact.ParseRef(ex.Ref)
		seen[ref.SkillID] = true
	}
	if len(seen) != 5 {
		t.Errorf("review covered %v, want every skill", seen)
	}
}

func TestReviewOfAnUnknownOrPastTest(t *testing.T) {
	f, store := calendarFixture(t)
	past := addTest(t, store, "2026-12-02")

	for _, id := range []string{"t_00000000", past.ID} {
		status, raw := f.do(http.MethodPost, "/v1/tests/"+id+"/review", nil)
		assertError(t, status, raw, http.StatusNotFound, ErrorErrorCodeNotFound)
	}
}
