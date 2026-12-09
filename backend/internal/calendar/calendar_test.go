package calendar

import (
	"errors"
	"path/filepath"
	"regexp"
	"testing"
	"time"
)

// The rule for every day around one test, as in the table in ADR-024.
func TestRuleForEveryDay(t *testing.T) {
	test := Test{ID: "t_00000001", Subject: "mat", Date: "2026-12-17"}
	testDay := time.Date(2026, 12, 17, 9, 30, 0, 0, time.UTC)

	cases := []struct {
		daysBefore int
		shown      bool
		review     bool
	}{
		{-2, false, false}, {-1, false, false}, {0, true, false},
		{1, true, true}, {2, true, true}, {3, true, true},
		{4, true, false}, {5, true, false}, {6, true, false}, {7, true, false},
		{8, false, false}, {9, false, false},
	}
	for _, c := range cases {
		got := Rule([]Test{test}, testDay.AddDate(0, 0, -c.daysBefore))
		if shown := len(got) == 1; shown != c.shown {
			t.Errorf("%d days before: shown = %v, want %v", c.daysBefore, shown, c.shown)
			continue
		}
		if c.shown && (got[0].DaysLeft != c.daysBefore || got[0].ReviewOffered != c.review) {
			t.Errorf("%d days before: %+v, want review %v", c.daysBefore, got[0], c.review)
		}
	}
}

func TestDaysLeftIgnoresTheTimeOfDay(t *testing.T) {
	for _, hour := range []int{0, 7, 23} {
		today := time.Date(2026, 12, 16, hour, 59, 0, 0, time.UTC)
		if got, _ := DaysLeft(today, "2026-12-17"); got != 1 {
			t.Errorf("at %02d:59 the day before: DaysLeft = %d, want 1", hour, got)
		}
	}
}

func TestRuleSortsSoonestFirst(t *testing.T) {
	today := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	got := Rule([]Test{
		{ID: "t_b", Subject: "mat", Date: "2026-12-16"},
		{ID: "t_a", Subject: "hgp", Date: "2026-12-12"},
		{ID: "t_c", Subject: "mat", Date: "2027-01-20"},
	}, today)
	if len(got) != 2 || got[0].ID != "t_a" || got[1].ID != "t_b" {
		t.Errorf("Rule = %+v, want t_a then t_b", got)
	}
}

// The calendar screen shows the whole term: every test from today on, with
// the same review rule as the home screen.
func TestAheadShowsTheWholeTerm(t *testing.T) {
	today := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	got := Ahead([]Test{
		{ID: "t_far", Subject: "mat", Date: "2027-05-28"},
		{ID: "t_over", Subject: "mat", Date: "2026-12-09"},
		{ID: "t_today", Subject: "hgp", Date: "2026-12-10"},
		{ID: "t_soon", Subject: "mat", Date: "2026-12-12"},
		{ID: "t_bad", Subject: "mat", Date: "someday"},
	}, today)
	if len(got) != 3 || got[0].ID != "t_today" || got[1].ID != "t_soon" || got[2].ID != "t_far" {
		t.Fatalf("Ahead = %+v, want today, soon, far", got)
	}
	if got[0].ReviewOffered || !got[1].ReviewOffered || got[2].ReviewOffered {
		t.Errorf("reviews = %v %v %v, want only the test in 2 days", got[0].ReviewOffered, got[1].ReviewOffered, got[2].ReviewOffered)
	}
	if got[2].DaysLeft != 169 || got[0].SubjectTitle != "História e Geografia de Portugal" {
		t.Errorf("far = %+v, today = %+v", got[2], got[0])
	}
}

func TestStoreAddFindRemove(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tests.json")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if tests, _ := s.Tests(); len(tests) != 0 {
		t.Fatalf("a missing file should be an empty calendar, got %v", tests)
	}

	added, err := s.Add("mat", "2026-12-17", []string{"mat.fracoes_equivalentes"})
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^t_[a-z0-9]{8}$`).MatchString(added.ID) {
		t.Errorf("ID %q does not match the contract's TestId", added.ID)
	}

	other, err := Open(path) // the API, in another process
	if err != nil {
		t.Fatal(err)
	}
	if found, err := other.Find(added.ID); err != nil || found.Date != "2026-12-17" {
		t.Errorf("Find = %+v, %v", found, err)
	}

	if err := s.Remove(added.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := other.Find(added.ID); !errors.Is(err, ErrUnknownTest) {
		t.Errorf("Find after remove = %v, want %v", err, ErrUnknownTest)
	}
}

func TestStoreRejectsBadInput(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "tests.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Add("ingles", "2026-12-17", nil); !errors.Is(err, ErrUnknownSubject) {
		t.Errorf("unknown subject: %v", err)
	}
	for _, d := range []string{"17/12/2026", "2026-13-01", ""} {
		if _, err := s.Add("mat", d, nil); !errors.Is(err, ErrBadDate) {
			t.Errorf("date %q: %v", d, err)
		}
	}
}
