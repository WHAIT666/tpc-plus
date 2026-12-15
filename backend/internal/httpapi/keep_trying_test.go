package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/WHAIT666/tpc-plus/backend/internal/engine/exact"
	"github.com/WHAIT666/tpc-plus/backend/internal/feedback"
)

// try answers as an app that lets her try again.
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

// However often she misses, she gets another explanation and never the
// answer; when she gets there, it is celebrated.
func TestMissesNeverRevealTheAnswer(t *testing.T) {
	f := newFixture(t)
	s := f.startSession(exact.SkillFractionOfQuantity, 1)
	ref := s.Exercises[0].Ref
	e := f.exercise(ref)

	explained := map[string]int{}
	for n := 1; n <= 8; n++ {
		_, res, raw := f.try(s.SessionId, 1, n, ref, "999")
		if res.Outcome != Wrong || res.TryAgain == nil || !*res.TryAgain || res.Expected != nil {
			t.Fatalf("miss %d: %s", n, raw)
		}
		if strings.Contains(res.Message, "certa é") || (res.Steps != nil && slices.Equal(*res.Steps, e.Steps)) {
			t.Fatalf("miss %d shows the solution: %s", n, raw)
		}
		key, _ := json.Marshal([]any{res.Hint, res.Steps})
		if before, seen := explained[string(key)]; seen {
			t.Errorf("miss %d explains exactly like miss %d: %s", n, before, raw)
		}
		explained[string(key)] = n
	}
	_, res, raw := f.try(s.SessionId, 1, 9, ref, f.right(ref))
	if res.Outcome != Correct || res.TryAgain != nil || !strings.Contains(res.Message, "conseguiste") {
		t.Errorf("right in the end: %s", raw)
	}

	// Right at once.
	ref = s.Exercises[1].Ref
	if _, res, raw = f.try(s.SessionId, 2, 1, ref, f.right(ref)); res.Message != "Certo!" || res.TryAgain != nil {
		t.Errorf("right at first: %s", raw)
	}
	if _, res, _ = f.try(s.SessionId, 2, 2, ref, "999"); res.Outcome != Correct || res.TryAgain != nil {
		t.Errorf("a try after a right answer changed it to %s", res.Outcome)
	}
}

// The solved example is like her exercise but has another answer: for every
// skill and level, over many seeds.
func TestExamplesAreAlikeWithAnotherAnswer(t *testing.T) {
	f := newFixture(t)
	for _, g := range f.reg.Generators() {
		for level := 1; level <= g.Levels(); level++ {
			for seed := uint64(1); seed <= 500; seed++ {
				e, err := g.Generate(seed, level)
				if err != nil {
					t.Fatal(err)
				}
				for try := 3; try <= 5; try++ {
					x, err := f.server.similar(e, try)
					if err != nil {
						t.Fatal(err)
					}
					if x.Prompt == e.Prompt || (e.Answer != nil && x.Answer.Cmp(e.Answer) == 0) {
						t.Fatalf("%q is the example for %q", x.Prompt, e.Prompt)
					}
					if strings.Contains(e.Prompt, "−") && level < 3 && !strings.Contains(x.Prompt, "−") {
						t.Fatalf("%q is the example for the subtraction %q", x.Prompt, e.Prompt)
					}
				}
			}
		}
	}
}

func TestNotSimplifiedGoesOn(t *testing.T) {
	f := newFixture(t)
	f.unlock(exact.SkillEquivalentFractions, 2)
	s := f.startSession(exact.SkillEquivalentFractions, 2)
	ref := s.Exercises[0].Ref
	e := f.exercise(ref)
	typed := strconv.FormatInt(2*e.Answer.Num().Int64(), 10) + "/" + strconv.FormatInt(2*e.Answer.Denom().Int64(), 10)

	before := []byte(nil)
	for n := 1; n <= 3; n++ {
		_, res, raw := f.try(s.SessionId, 1, n, ref, typed)
		if bytes.Equal(raw, before) {
			t.Errorf("try %d explains exactly like the one before: %s", n, raw)
		}
		before = raw
		if res.Outcome != NotSimplified || res.TryAgain == nil || res.Expected != nil || !strings.Contains(res.Message, typed) {
			t.Errorf("not simplified: %s", raw)
		}
		if strings.Contains(res.Message, "Fica") {
			t.Errorf("the message gives the answer away: %q", res.Message)
		}
	}
	if _, res, raw := f.try(s.SessionId, 1, 4, ref, f.right(ref)); res.Outcome != Correct {
		t.Errorf("simplified in the end: %s", raw)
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
	for n := 1; n <= 4; n++ {
		if _, _, raw = f.try(s.SessionId, 1, n, ref, strconv.Itoa(wrong)); bytes.Contains(raw, []byte(`"`+e.Options[right-1].Text+`"`)) {
			t.Errorf("miss %d names the right option: %s", n, raw)
		}
	}
}

// Repeating a request, as the app does after losing the connection, uses up
// no try and gets the same reply; concurrent repeats are logged once.
func TestARepeatedRequestUsesUpNoTry(t *testing.T) {
	f := newFixture(t)
	s := f.startSession(exact.SkillFractionOfQuantity, 1)
	ref := s.Exercises[0].Ref

	for n := 1; n <= 3; n++ {
		_, _, first := f.try(s.SessionId, 1, n, ref, "999")
		if _, _, again := f.try(s.SessionId, 1, n, ref, "999"); !bytes.Equal(first, again) {
			t.Errorf("try %d repeated:\n%s\n%s", n, first, again)
		}
	}
	var wg sync.WaitGroup
	for range 5 {
		wg.Go(func() { f.try(s.SessionId, 1, 4, ref, f.right(ref)) })
	}
	wg.Wait()
	if _, res, raw := f.try(s.SessionId, 1, 4, ref, "999"); res.Outcome != Correct {
		t.Errorf("a graded try is final: %s", raw)
	}
	if n := countAttempts(t, f.logPath); n != 4 {
		t.Errorf("log has %d attempts, want 4", n)
	}
}

func TestTryRejects(t *testing.T) {
	f := newFixture(t)
	s := f.startSession(exact.SkillFractionOfQuantity, 1)
	ref := s.Exercises[0].Ref

	for _, attempt := range []int{-1, 0, 2, maxTries + 1} { // 2 without a first try
		status, _, raw := f.try(s.SessionId, 1, attempt, ref, "1")
		assertError(t, status, raw, http.StatusBadRequest, ErrorErrorCodeBadRequest)
	}
	f.try(s.SessionId, 1, 1, ref, "999")
	status, _, raw := f.try(s.SessionId, 1, 3, ref, "1") // skips try 2
	assertError(t, status, raw, http.StatusBadRequest, ErrorErrorCodeBadRequest)

	// Input that cannot be read uses up no try.
	_, res, raw := f.try(s.SessionId, 1, 2, ref, "abc")
	if res.Outcome != InvalidInput || bytes.Contains(raw, []byte(`"expected"`)) {
		t.Errorf("invalid input: %s", raw)
	}
	if _, res, raw = f.try(s.SessionId, 1, 2, ref, f.right(ref)); res.Outcome != Correct {
		t.Errorf("after invalid input: %s", raw)
	}
}

// All right in the end, two of them not at first, opens nothing.
func TestLaterTriesDoNotUnlock(t *testing.T) {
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
