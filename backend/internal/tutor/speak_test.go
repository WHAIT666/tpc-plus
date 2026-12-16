package tutor

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

const voiceKey = "a-voice-key-of-some-length"

type fakeSpeaker struct {
	err  error
	said []string
}

func (f *fakeSpeaker) Speak(_ context.Context, key, text string) ([]byte, error) {
	if key != voiceKey {
		return nil, errors.New("wrong key")
	}
	f.said = append(f.said, text)
	return []byte("audio of " + text), f.err
}

// newSpeaking returns a tutor that answers "O 5/8 …" and can read it.
func newSpeaking(t *testing.T, sp Speaker, limit float64) (*Tutor, *Store, Question) {
	t.Helper()
	tu, store, _ := newTutor(t, &fakeModel{replies: []Reply{{Text: "O 5/8 fica como está."}}})
	tu.speaker = sp
	if err := store.Save(Settings{On: true, Model: "claude-opus-5-5", MonthlyUSD: 5, Speak: true, VoiceUSD: limit}); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveVoiceKey(voiceKey); err != nil {
		t.Fatal(err)
	}
	return tu, store, Question{Device: "d_1", Session: "s_1", Position: 1, Exercise: fiveEighths(t), Text: "e os 5/8?"}
}

const spoken = "O cinco oitavos fica como está."

func TestSpeak(t *testing.T) {
	ctx := context.Background()
	sp := &fakeSpeaker{}
	tu, store, q := newSpeaking(t, sp, 6)
	reply, err := tu.Answer(ctx, q)
	if err != nil || reply.Clip == "" {
		t.Fatalf("Answer = %+v, %v; want a clip", reply, err)
	}
	if len(sp.said) > 0 {
		t.Fatal("read aloud, and paid, before she asked to listen")
	}

	for range 2 {
		mp3, err := tu.Speak(ctx, "d_1", reply.Clip)
		if err != nil || string(mp3) != "audio of "+spoken {
			t.Fatalf("Speak = %q, %v", mp3, err)
		}
	}
	if len(sp.said) != 1 {
		t.Errorf("read %d times; the second time is free", len(sp.said))
	}
	if spent, err := store.SpentOnVoice(tu.now()); err != nil || math.Abs(spent-speechCost(spoken)) > 1e-12 {
		t.Errorf("spent %v, %v", spent, err)
	}
	if log, _ := store.Entries(); len(log) != 1 || log[0].USD == 0 || log[0].Reply == "" {
		t.Errorf("reading changed the question's own record: %+v", log)
	}

	for _, other := range [][2]string{{"d_2", reply.Clip}, {"d_1", "0000000000000000"}, {"d_1", "../tutor"}, {"d_1", ""}} {
		if _, err := tu.Speak(ctx, other[0], other[1]); !errors.Is(err, ErrNoClip) {
			t.Errorf("Speak(%q, %q): %v", other[0], other[1], err)
		}
	}
	if _, err := (*Tutor)(nil).Speak(ctx, "d_1", reply.Clip); !errors.Is(err, ErrNoClip) {
		t.Errorf("without a tutor: %v", err)
	}

	// Her words go after 30 days, and so does the recording of the reply.
	if _, err := store.Forget(tu.now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(store.spokenPath(reply.Clip)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the recording is still there: %v", err)
	}
	if spent, _ := store.SpentOnVoice(tu.now()); spent == 0 {
		t.Error("the cost was forgotten")
	}
}

func TestTheVoiceLimitHolds(t *testing.T) {
	ctx := context.Background()
	limit := 2.5 * speechCost(spoken)
	tu, store, q := newSpeaking(t, &fakeSpeaker{}, limit)
	var clips []string
	for range 4 { // asked before any is read: all look affordable
		r, err := tu.Answer(ctx, q)
		if err != nil || r.Clip == "" {
			t.Fatalf("Answer = %+v, %v", r, err)
		}
		clips = append(clips, r.Clip)
	}
	read := 0
	for _, c := range clips {
		if _, err := tu.Speak(ctx, "d_1", c); err == nil {
			read++
		} else if !errors.Is(err, ErrUnavailable) {
			t.Fatal(err)
		}
	}
	if spent, _ := store.SpentOnVoice(tu.now()); read != 2 || spent > limit {
		t.Errorf("read %d, spent %v of %v", read, spent, limit)
	}
	if _, err := tu.Speak(ctx, "d_1", clips[0]); err != nil {
		t.Errorf("a reading already paid for: %v", err)
	}
	if r, err := tu.Answer(ctx, q); err != nil || r.Text == "" || r.Clip != "" {
		t.Errorf("Answer = %+v, %v; without voice she still gets the text", r, err)
	}
}

func TestAFailedReading(t *testing.T) {
	ctx := context.Background()
	for name, tt := range map[string]struct {
		err  error
		paid bool
	}{
		"turned down":     {ErrRejected, false},
		"lost on the way": {errors.New("no network"), true}, // it may have been charged
	} {
		sp := &fakeSpeaker{err: tt.err}
		tu, store, q := newSpeaking(t, sp, 6)
		r, err := tu.Answer(ctx, q)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tu.Speak(ctx, "d_1", r.Clip); !errors.Is(err, tt.err) {
			t.Errorf("%s: %v", name, err)
		}
		if spent, _ := store.SpentOnVoice(tu.now()); (spent > 0) != tt.paid {
			t.Errorf("%s: spent %v", name, spent)
		}
		sp.err = nil
		if _, err := tu.Speak(ctx, "d_1", r.Clip); err != nil {
			t.Errorf("%s: trying again: %v", name, err)
		}
	}
}

func TestSilentUntilAnAdultTurnsItOn(t *testing.T) {
	ctx := context.Background()
	tu, store, q := newSpeaking(t, &fakeSpeaker{}, 6)
	if err := store.Save(Settings{On: true, Model: "claude-opus-5-5", MonthlyUSD: 5, VoiceUSD: 6}); err != nil {
		t.Fatal(err)
	}
	if r, err := tu.Answer(ctx, q); err != nil || r.Clip != "" {
		t.Errorf("a clip while the voice is off: %+v, %v", r, err)
	}
}

func TestElevenLabs(t *testing.T) {
	status, reply := http.StatusOK, "\xff\xfb\x90audio"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || len(body) != 2 || body["text"] != spoken || body["model_id"] != "eleven_v4" {
			t.Errorf("body = %v, %v", body, err)
		}
		if r.Method != http.MethodPost || r.URL.Path != "/v1/text-to-speech/"+voiceID || r.URL.Query().Get("output_format") != "mp3_44100_64" || r.Header.Get("xi-api-key") != voiceKey {
			t.Errorf("%s %s", r.Method, r.URL)
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(reply))
	}))
	defer srv.Close()
	speak := func() ([]byte, error) {
		return ElevenLabs{BaseURL: srv.URL}.Speak(context.Background(), voiceKey, spoken)
	}

	if mp3, err := speak(); err != nil || string(mp3) != reply {
		t.Errorf("Speak = %q, %v", mp3, err)
	}
	reply = `{"detail":"oops"}`
	if _, err := speak(); err == nil || errors.Is(err, ErrRejected) {
		t.Errorf("a message instead of audio: %v", err)
	}
	for status = range map[int]bool{401: true, 422: true, 429: true, 500: false} {
		_, err := speak()
		if err == nil || errors.Is(err, ErrRejected) != (status < 500) || strings.Contains(err.Error(), "oops") {
			t.Errorf("status %d: %v", status, err)
		}
	}
}
