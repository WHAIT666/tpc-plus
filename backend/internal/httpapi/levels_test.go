package httpapi

import (
	"net/http"
	"strings"
	"testing"

	"github.com/WHAIT666/tpc-plus/backend/internal/engine/exact"
)

func unlockedLevel(t *testing.T, f *fixture, skill string) int {
	t.Helper()
	_, raw := f.do(http.MethodGet, "/v1/skills", nil)
	var skills []Skill
	decode(t, raw, &skills)
	for _, s := range skills {
		if s.Id == skill {
			return s.UnlockedLevel
		}
	}
	t.Fatalf("no skill %s in %s", skill, raw)
	return 0
}

// Every topic starts at level 1; 4 of 5 right on a level opens the next.
func TestLevelsUnlockOneByOne(t *testing.T) {
	f := newFixture(t)
	skill := exact.SkillFractionOfQuantity
	if got := unlockedLevel(t, f, skill); got != 1 {
		t.Fatalf("new device: unlocked %d, want 1", got)
	}

	status, raw := f.do(http.MethodPost, "/v1/sessions", CreateSessionRequest{SkillId: skill, Level: 3})
	assertError(t, status, raw, http.StatusForbidden, ErrorErrorCodeLocked)
	if !strings.Contains(string(raw), "nível 1") {
		t.Errorf("the message must say which level to do first: %s", raw)
	}

	// 3 right of 5 is not enough.
	s := f.startSession(skill, 1)
	for i, e := range s.Exercises {
		answer := f.right(e.Ref)
		if i >= 3 {
			answer = "999"
		}
		f.answer(s.SessionId, i+1, e.Ref, answer)
	}
	if got := unlockedLevel(t, f, skill); got != 1 {
		t.Fatalf("after 3 of 5: unlocked %d, want 1", got)
	}

	f.unlock(skill, 2)
	if got := unlockedLevel(t, f, skill); got != 2 {
		t.Fatalf("after 5 of 5: unlocked %d, want 2", got)
	}
	if got := unlockedLevel(t, f, exact.SkillEquivalentFractions); got != 1 {
		t.Fatalf("another topic: unlocked %d, want 1", got)
	}
	f.startSession(skill, 2) // now allowed
}
