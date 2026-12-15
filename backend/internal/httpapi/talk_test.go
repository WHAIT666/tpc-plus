package httpapi

import (
	"bytes"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/WHAIT666/tpc-plus/backend/internal/attemptlog"
	"github.com/WHAIT666/tpc-plus/backend/internal/engine/exact"
)

func (f *fixture) step(sessionID, ref string, position, step, try int, answer string) (int, StepResult, []byte) {
	f.t.Helper()
	status, raw := f.do(http.MethodPost, "/v1/sessions/"+sessionID+"/steps",
		StepRequest{Position: position, Ref: ref, Step: step, Try: try, Answer: answer})
	var res StepResult
	if status == http.StatusOK {
		decode(f.t, raw, &res)
	}
	return status, res, raw
}

// The whole way: a miss, every question missed twice and then solved, and
// the exercise itself right at the end.
func TestTheConversationLeadsToTheAnswer(t *testing.T) {
	f := newFixture(t)
	f.unlock(exact.SkillAddSubtractFractions, 2)
	s := f.startSession(exact.SkillAddSubtractFractions, 2)
	ref := s.Exercises[0].Ref
	e := f.exercise(ref)

	_, miss, _ := f.try(s.SessionId, 1, 1, ref, "99/100")
	q := miss.Talk
	if q == nil || q.Step != 1 || q.Steps != len(e.Talk) || !slices.Equal(q.Say, e.Talk[0].Say) {
		t.Fatalf("a miss must start the conversation: %+v", miss)
	}
	for i, want := range e.Talk {
		_, first, _ := f.step(s.SessionId, ref, 1, i+1, 1, "998")
		_, second, _ := f.step(s.SessionId, ref, 1, i+1, 2, "998")
		if first.Right || second.Right || first.Next != nil || first.Message == second.Message {
			t.Fatalf("question %d missed twice: %+v, %+v", i+1, first, second)
		}
		_, res, raw := f.step(s.SessionId, ref, 1, i+1, 3, strconv.Itoa(want.Answer))
		if !res.Right || (res.Next == nil) != (i == len(e.Talk)-1) {
			t.Fatalf("question %d solved: %s", i+1, raw)
		}
		if res.Next != nil && (res.Next.Step != i+2 || !slices.Equal(res.Next.Say, e.Talk[i+1].Say)) {
			t.Fatalf("question %d leads to %+v", i+1, res.Next)
		}
	}
	if _, res, raw := f.try(s.SessionId, 1, 2, ref, f.right(ref)); res.Outcome != Correct || res.Talk != nil {
		t.Errorf("the answer after the conversation: %s", raw)
	}

	// It counts for nothing: one graded answer, still wrong at first.
	if first, _ := f.log.Graded(s.SessionId, 1); first.Outcome != "wrong" {
		t.Errorf("first answer is now %q", first.Outcome)
	}
	events, skipped, err := attemptlog.ReadAll(f.logPath)
	if err != nil || skipped != 0 {
		t.Fatalf("log: %d skipped, %v", skipped, err)
	}
	steps := 0
	for _, ev := range events {
		if ev.Type == attemptlog.TypeStep {
			steps++
		}
	}
	if steps != 3*len(e.Talk) {
		t.Errorf("log has %d steps, want %d", steps, 3*len(e.Talk))
	}
}

func TestStepRejects(t *testing.T) {
	f := newFixture(t)
	s := f.startSession(exact.SkillFractionOfQuantity, 1)
	ref := s.Exercises[0].Ref
	bad := func(what string, status int, raw []byte) {
		t.Helper()
		if status != http.StatusBadRequest {
			t.Errorf("%s: status %d, want 400 (%s)", what, status, raw)
		}
	}

	status, _, raw := f.step(s.SessionId, ref, 1, 1, 1, "1")
	bad("before any answer", status, raw)
	f.try(s.SessionId, 1, 1, ref, "999")
	status, _, raw = f.step(s.SessionId, ref, 1, 9, 1, "1")
	bad("a question that is not there", status, raw)
	status, _, raw = f.step(s.SessionId, ref, 1, 1, 0, "1")
	bad("try 0", status, raw)
	status, _, raw = f.step(s.SessionId, ref, 2, 1, 1, "1")
	bad("the reference of another position", status, raw)
	status, _, raw = f.step("s_0000000000000999", ref, 1, 1, 1, "1")
	assertError(t, status, raw, http.StatusNotFound, ErrorErrorCodeNotFound)

	for _, typed := range []string{"", "abc", "1/2", "-3"} {
		status, res, raw := f.step(s.SessionId, ref, 1, 1, 1, typed)
		if status != http.StatusOK || res.Right || !strings.Contains(res.Message, "número inteiro") {
			t.Errorf("typed %q: %d %s", typed, status, raw)
		}
	}

	ref = s.Exercises[1].Ref
	f.try(s.SessionId, 2, 1, ref, f.right(ref))
	status, _, raw = f.step(s.SessionId, ref, 2, 1, 1, "1")
	bad("an exercise already right", status, raw)
}

// An app that does not know about trying again gets no conversation.
func TestOldAppsGetNoConversation(t *testing.T) {
	f := newFixture(t)
	s := f.startSession(exact.SkillFractionOfQuantity, 1)
	if _, _, raw := f.answer(s.SessionId, 1, s.Exercises[0].Ref, "999"); bytes.Contains(raw, []byte(`"talk"`)) {
		t.Errorf("reply to an old app: %s", raw)
	}
}
