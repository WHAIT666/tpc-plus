package httpapi

import (
	"bytes"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/WHAIT666/tpc-plus/backend/internal/engine/exact"
	"github.com/WHAIT666/tpc-plus/backend/internal/feedback"
)

// try answers as an app that offers second tries.
func (f *fixture) try(sessionID string, position, attempt int, ref, answer string) (int, AnswerResult, []byte) {
	f.t.Helper()
	status, raw := f.do(http.MethodPost, "/v1/sessions/"+sessionID+"/answers",
		AnswerRequest{Position: position, Ref: ref, Answer: answer, Attempt: &attempt})
	var res AnswerResult
	if status == http.StatusOK {
		decode(f.t, raw, &res)
	}
	return status, res, raw
}

func TestAFirstMissGetsAClueThenTheSolution(t *testing.T) {
	f := newFixture(t)
	s := f.startSession(exact.SkillFractionOfQuantity, 1)

	// Wrong, then right.
	ref := s.Exercises[0].Ref
	_, res, raw := f.try(s.SessionId, 1, 1, ref, "999")
	if res.Outcome != Wrong || res.TryAgain == nil || !*res.TryAgain {
		t.Fatalf("first miss: %s", raw)
	}
	if res.Hint == nil || *res.Hint != f.exercise(ref).Clue {
		t.Errorf("first miss must carry the clue: %s", raw)
	}
	if bytes.Contains(raw, []byte(`"expected"`)) || bytes.Contains(raw, []byte(`"steps"`)) {
		t.Errorf("first miss reveals the solution: %s", raw)
	}
	_, res, raw = f.try(s.SessionId, 1, 2, ref, f.right(ref))
	if res.Outcome != Correct || res.TryAgain != nil || !strings.Contains(res.Message, "à segunda") {
		t.Errorf("right on the second try: %s", raw)
	}

	// Wrong twice: now the method and the answer.
	ref = s.Exercises[1].Ref
	f.try(s.SessionId, 2, 1, ref, "999")
	_, res, raw = f.try(s.SessionId, 2, 2, ref, "998")
	if res.Outcome != Wrong || res.TryAgain != nil || res.Expected == nil || *res.Expected != f.right(ref) || res.Steps == nil {
		t.Errorf("second miss must show the solution: %s", raw)
	}

	// Right at once: no second try.
	ref = s.Exercises[2].Ref
	_, res, raw = f.try(s.SessionId, 3, 1, ref, f.right(ref))
	if res.Outcome != Correct || res.TryAgain != nil || res.Message != "Certo!" {
		t.Errorf("right at first: %s", raw)
	}
	if _, res, _ = f.try(s.SessionId, 3, 2, ref, "999"); res.Outcome != Correct {
		t.Errorf("a second try after a right answer changed it to %s", res.Outcome)
	}
}

func TestNotSimplifiedGetsASecondTry(t *testing.T) {
	f := newFixture(t)
	f.unlock(exact.SkillEquivalentFractions, 2)
	s := f.startSession(exact.SkillEquivalentFractions, 2)
	ref := s.Exercises[0].Ref
	e := f.exercise(ref)
	typed := strconv.FormatInt(2*e.Answer.Num().Int64(), 10) + "/" + strconv.FormatInt(2*e.Answer.Denom().Int64(), 10)

	_, res, raw := f.try(s.SessionId, 1, 1, ref, typed)
	if res.Outcome != NotSimplified || res.TryAgain == nil || res.Expected != nil || !strings.Contains(res.Message, typed) {
		t.Errorf("not simplified: %s", raw)
	}
	if strings.Contains(res.Message, "Fica") {
		t.Errorf("the message gives the answer away: %q", res.Message)
	}
	if _, res, raw = f.try(s.SessionId, 1, 2, ref, f.right(ref)); res.Outcome != Correct {
		t.Errorf("simplified on the second try: %s", raw)
	}
}

func TestAWrongChoiceExplainsTheMistakeWithoutTheAnswer(t *testing.T) {
	f := newFixture(t)
	f.unlock(exact.SkillEquivalentFractions, 3)
	s := f.startSession(exact.SkillEquivalentFractions, 3)
	ref := s.Exercises[0].Ref
	e := f.exercise(ref)
	right := feedback.CorrectOption(e)
	wrong := right%len(e.Options) + 1
	_, res, raw := f.try(s.SessionId, 1, 1, ref, strconv.Itoa(wrong))
	if res.TryAgain == nil || res.Hint == nil || *res.Hint != feedback.MisconceptionHint(e.Options[wrong-1].Misconception) {
		t.Errorf("wrong option: %s", raw)
	}
	if bytes.Contains(raw, []byte(e.Options[right-1].Text)) {
		t.Errorf("a first miss names the right option: %s", raw)
	}
}

// Repeating a request, as the app does after losing the connection, never
// uses up the second try; concurrent repeats are logged once per try.
func TestARepeatedRequestUsesUpNoTry(t *testing.T) {
	f := newFixture(t)
	s := f.startSession(exact.SkillFractionOfQuantity, 1)
	ref := s.Exercises[0].Ref

	for range 3 {
		if _, res, raw := f.try(s.SessionId, 1, 1, ref, "999"); res.TryAgain == nil {
			t.Fatalf("repeated first try: %s", raw)
		}
	}
	var wg sync.WaitGroup
	for range 5 {
		wg.Go(func() { f.try(s.SessionId, 1, 2, ref, f.right(ref)) })
	}
	wg.Wait()
	if _, res, raw := f.try(s.SessionId, 1, 2, ref, "999"); res.Outcome != Correct {
		t.Errorf("the second try is final too: %s", raw)
	}
	if n := countAttempts(t, f.logPath); n != 2 {
		t.Errorf("log has %d attempts, want 2", n)
	}
}

func TestSecondTryRejects(t *testing.T) {
	f := newFixture(t)
	s := f.startSession(exact.SkillFractionOfQuantity, 1)
	ref := s.Exercises[0].Ref

	for _, attempt := range []int{-1, 0, 2, 3} { // 2 without a first try
		status, _, raw := f.try(s.SessionId, 1, attempt, ref, "1")
		assertError(t, status, raw, http.StatusBadRequest, ErrorErrorCodeBadRequest)
	}

	// Input that cannot be read uses up neither try.
	f.try(s.SessionId, 1, 1, ref, "999")
	_, res, raw := f.try(s.SessionId, 1, 2, ref, "abc")
	if res.Outcome != InvalidInput || bytes.Contains(raw, []byte(`"expected"`)) {
		t.Errorf("invalid second try: %s", raw)
	}
	if _, res, raw = f.try(s.SessionId, 1, 2, ref, f.right(ref)); res.Outcome != Correct {
		t.Errorf("after invalid input: %s", raw)
	}
}

// Four right in the end, one of them on the second try, opens nothing.
func TestSecondTriesDoNotUnlock(t *testing.T) {
	f := newFixture(t)
	skill := exact.SkillFractionOfQuantity
	s := f.startSession(skill, 1)
	for i, e := range s.Exercises {
		if i < 3 {
			f.try(s.SessionId, i+1, 1, e.Ref, f.right(e.Ref))
			continue
		}
		f.try(s.SessionId, i+1, 1, e.Ref, "999")
		f.try(s.SessionId, i+1, 2, e.Ref, f.right(e.Ref))
	}
	if got := unlockedLevel(t, f, skill); got != 1 {
		t.Errorf("unlocked %d, want 1", got)
	}
}
