package httpapi

import (
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"

	"github.com/WHAIT666/tpc-plus/backend/internal/engine/exact"
	"github.com/WHAIT666/tpc-plus/backend/internal/voice"
)

func TestExplanationsComeWithTheirRecordings(t *testing.T) {
	dir := t.TempDir()
	f := newFixture(t, WithVoice(voice.NewStore(dir)))
	s := f.startSession(exact.SkillFractionOfQuantity, 1)
	ref := s.Exercises[0].Ref
	e := f.exercise(ref)
	want := func(text string) []string {
		t.Helper()
		var ids []string
		for _, sentence := range voice.Say(text) {
			id := voice.ID(sentence)
			if err := os.WriteFile(filepath.Join(dir, id+".mp3"), []byte("audio of "+sentence), 0o600); err != nil {
				t.Fatal(err)
			}
			ids = append(ids, id)
		}
		return ids
	}

	_, miss, raw := f.try(s.SessionId, 1, 1, ref, "999")
	if miss.Voice != nil || miss.Talk.Voice != nil {
		t.Fatalf("no recordings yet, but the reply has some: %s", raw)
	}

	clue := want(miss.Message + " " + *miss.Hint)
	question := want(miss.Talk.Say[0] + " " + miss.Talk.Say[1])
	help := want("Ainda não. " + e.Talk[0].Help[0])
	_, miss, raw = f.try(s.SessionId, 1, 1, ref, "999") // the same try again
	if miss.Voice == nil || !slices.Equal(*miss.Voice, clue) || miss.Talk.Voice == nil || !slices.Equal(*miss.Talk.Voice, question) {
		t.Errorf("miss: %s\nwant %v and %v", raw, clue, question)
	}
	if _, res, raw := f.step(s.SessionId, ref, 1, 1, 1, "998"); res.Voice == nil || !slices.Equal(*res.Voice, help) {
		t.Errorf("wrong step: %s, want %v", raw, help)
	}
	if _, res, raw := f.step(s.SessionId, ref, 1, 1, 2, strconv.Itoa(e.Talk[0].Answer)); res.Voice != nil {
		t.Errorf("the praise is not recorded, but the reply has it: %s", raw)
	}

	status, audio := f.do(http.MethodGet, "/v1/voice/"+clue[0], nil)
	if status != http.StatusOK || string(audio) != "audio of Ainda não." {
		t.Errorf("recording: %d %q", status, audio)
	}
	status, raw = f.do(http.MethodGet, "/v1/voice/0000000000000000", nil)
	assertError(t, status, raw, http.StatusNotFound, ErrorErrorCodeNotFound)
	if status, _ = f.do(http.MethodGet, "/v1/voice/..%2Fdevices.json", nil); status != http.StatusNotFound && status != http.StatusBadRequest {
		t.Errorf("a path instead of a clip: status %d", status)
	}
	if status, _ = f.doAs("", http.MethodGet, "/v1/voice/"+clue[0], nil); status != http.StatusUnauthorized {
		t.Errorf("without a token: status %d", status)
	}
}
