package httpapi

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/WHAIT666/tpc-plus/backend/internal/engine/exact"
	"github.com/WHAIT666/tpc-plus/backend/internal/tutor"
)

type scriptedModel struct {
	reply string
	err   error
	seen  []tutor.Prompt
}

func (m *scriptedModel) Reply(_ context.Context, _, _ string, _ int64, p tutor.Prompt) (tutor.Reply, error) {
	m.seen = append(m.seen, p)
	return tutor.Reply{Text: m.reply, Usage: tutor.Usage{Input: 1000, Output: 100}}, m.err
}

// echoSpeaker "reads" a text by returning it.
type echoSpeaker struct{ err error }

func (e *echoSpeaker) Speak(_ context.Context, _, text string) ([]byte, error) {
	return []byte(text), e.err
}

func TestAskQuestion(t *testing.T) {
	store := tutor.NewStore(t.TempDir())
	model := &scriptedModel{reply: "Reparte tudo em partes iguais. Em quantas partes?"}
	speaker := &echoSpeaker{}
	f := newFixture(t, WithTutor(tutor.New(store, model, speaker, time.Now, time.UTC)))
	ask := func(s Session, position int, ref, question string) (int, QuestionReply, []byte) {
		t.Helper()
		status, raw := f.do(http.MethodPost, "/v1/sessions/"+s.SessionId+"/questions", QuestionRequest{Position: position, Ref: ref, Question: question})
		var out QuestionReply
		if status == http.StatusOK {
			decode(t, raw, &out)
		}
		return status, out, raw
	}

	// Off: the app is not told to offer it, and asking anyway is refused kindly.
	s := f.startSession(exact.SkillFractionOfQuantity, 1)
	if s.CanAsk != nil {
		t.Error("can_ask while questions are off")
	}
	status, _, raw := ask(s, 1, s.Exercises[0].Ref, "como faço?")
	assertError(t, status, raw, http.StatusServiceUnavailable, ErrorErrorCodeUnavailable)

	if err := store.Save(tutor.Settings{On: true, Model: "claude-opus-5-5", MonthlyUSD: 5}); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveKey("sk-ant-test"); err != nil {
		t.Fatal(err)
	}
	s = f.startSession(exact.SkillFractionOfQuantity, 1)
	if s.CanAsk == nil || !*s.CanAsk {
		t.Fatal("no can_ask while questions are on")
	}
	ref := s.Exercises[0].Ref
	f.try(s.SessionId, 1, 1, ref, "999")
	f.try(s.SessionId, 1, 2, ref, "998")
	status, res, raw := ask(s, 1, ref, "como faço?")
	if status != http.StatusOK || res.Reply != model.reply {
		t.Fatalf("ask: %d %s", status, raw)
	}
	if p := model.seen[0]; !strings.Contains(p.System, "999; 998") || strings.Contains(p.System+p.Ask, f.deviceID) {
		t.Errorf("prompt: %+v", p)
	}

	// A model that gives the answer away twice: she gets the clue.
	model.reply = "A resposta é " + f.right(ref) + "."
	if _, res, raw = ask(s, 1, ref, "diz-me"); res.Reply == "" || bytes.Contains(raw, []byte(model.reply)) {
		t.Errorf("a leaked answer reached her: %s", raw)
	}

	status, _, raw = ask(s, 1, s.Exercises[1].Ref, "a?")
	assertError(t, status, raw, http.StatusBadRequest, ErrorErrorCodeBadRequest)
	status, _, raw = ask(s, 1, ref, strings.Repeat("a", tutor.MaxQuestion+1))
	assertError(t, status, raw, http.StatusBadRequest, ErrorErrorCodeBadRequest)
	status, _, raw = ask(Session{SessionId: "s_0000000000000999"}, 1, ref, "a?")
	assertError(t, status, raw, http.StatusNotFound, ErrorErrorCodeNotFound)

	// With the voice on, a reply can be listened to, by this device only.
	if res.Voice != nil {
		t.Error("a clip while the voice is off")
	}
	if err := store.Save(tutor.Settings{On: true, Model: "claude-opus-5-5", MonthlyUSD: 5, Speak: true, VoiceUSD: 6}); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveVoiceKey("a-voice-key-of-some-length"); err != nil {
		t.Fatal(err)
	}
	model.reply = "Reparte tudo em 5 partes iguais."
	if _, res, raw = ask(s, 1, ref, "e agora?"); res.Voice == nil || len(*res.Voice) != 1 {
		t.Fatalf("no clip: %s", raw)
	}
	clip := "/v1/voice/" + (*res.Voice)[0]
	if status, raw = f.do(http.MethodGet, clip, nil); status != http.StatusOK || string(raw) != "Reparte tudo em cinco partes iguais." {
		t.Errorf("recording: %d %s", status, raw)
	}
	if status, _ = f.doAs("", http.MethodGet, clip, nil); status != http.StatusUnauthorized {
		t.Errorf("without a token: %d", status)
	}
	_, res, _ = ask(s, 1, ref, "e depois?")
	speaker.err = errors.New("no network")
	status, raw = f.do(http.MethodGet, "/v1/voice/"+(*res.Voice)[0], nil)
	assertError(t, status, raw, http.StatusServiceUnavailable, ErrorErrorCodeUnavailable)

	model.err = errors.New("no network")
	status, _, raw = ask(s, 1, ref, "a?")
	assertError(t, status, raw, http.StatusServiceUnavailable, ErrorErrorCodeUnavailable)
}
