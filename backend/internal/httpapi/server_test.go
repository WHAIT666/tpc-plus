package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/WHAIT666/tpc-plus/backend/internal/attemptlog"
	"github.com/WHAIT666/tpc-plus/backend/internal/devices"
	"github.com/WHAIT666/tpc-plus/backend/internal/engine/exact"
	"github.com/WHAIT666/tpc-plus/backend/internal/feedback"
	"github.com/WHAIT666/tpc-plus/backend/internal/grading"
)

type fixture struct {
	t       *testing.T
	reg     *exact.Registry
	logPath string
	log     *attemptlog.Log
	devices *devices.Store
	server  *Server
	http    *httptest.Server

	// A paired device; do sends its token.
	deviceID string
	token    string
}

func newFixture(t *testing.T, opts ...Option) *fixture {
	t.Helper()
	return newFixtureAt(t, filepath.Join(t.TempDir(), "attempts.jsonl"), opts...)
}

func newFixtureAt(t *testing.T, logPath string, opts ...Option) *fixture {
	t.Helper()
	reg, err := exact.Default()
	if err != nil {
		t.Fatal(err)
	}
	log, err := attemptlog.Open(logPath)
	if err != nil {
		t.Fatal(err)
	}
	devs, err := devices.Open(filepath.Join(filepath.Dir(logPath), "devices.json"), nil)
	if err != nil {
		t.Fatal(err)
	}
	code, _, err := devs.NewCode("test tablet")
	if err != nil {
		t.Fatal(err)
	}
	device, token, err := devs.Pair(code)
	if err != nil {
		t.Fatal(err)
	}

	n := 0
	base := []Option{
		WithClock(func() time.Time { return time.Date(2026, 12, 3, 17, 42, 0, 0, time.UTC) }),
		WithSeeds(func() uint64 { return 42 }),
		WithSessionIDs(func() (string, error) { n++; return fmt.Sprintf("s_%016d", n), nil }),
	}
	s := NewServer(reg, log, devs, append(base, opts...)...)
	h := httptest.NewServer(s.Handler())
	t.Cleanup(func() {
		h.Close()
		_ = log.Close()
	})
	return &fixture{t: t, reg: reg, logPath: logPath, log: log, devices: devs, server: s, http: h, deviceID: device.ID, token: token}
}

// do sends a request as the fixture's paired device, with a JSON body (or
// raw bytes), and returns the status and the raw response body.
func (f *fixture) do(method, path string, body any) (int, []byte) {
	f.t.Helper()
	return f.doAs(f.token, method, path, body)
}

// doAs is do with another token; "" sends none.
func (f *fixture) doAs(token, method, path string, body any) (int, []byte) {
	f.t.Helper()
	var r io.Reader
	switch b := body.(type) {
	case nil:
	case []byte:
		r = bytes.NewReader(b)
	default:
		j, err := json.Marshal(b)
		if err != nil {
			f.t.Fatal(err)
		}
		r = bytes.NewReader(j)
	}
	req, err := http.NewRequest(method, f.http.URL+path, r)
	if err != nil {
		f.t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		f.t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		f.t.Fatal(err)
	}
	return resp.StatusCode, raw
}

func (f *fixture) startSession(skill string, level int) Session {
	f.t.Helper()
	status, raw := f.do(http.MethodPost, "/v1/sessions", CreateSessionRequest{SkillId: skill, Level: level})
	if status != http.StatusCreated {
		f.t.Fatalf("create session %s level %d: %d %s", skill, level, status, raw)
	}
	var s Session
	decode(f.t, raw, &s)
	return s
}

// unlock records a passed session on each level from 1 to level−1 of
// skill, straight into the log (the HTTP route would hit the rate limit),
// so a test can start a session at level.
func (f *fixture) unlock(skill string, level int) {
	f.t.Helper()
	for l := 1; l < level; l++ {
		id := fmt.Sprintf("s_unlock_%s_%d", skill, l)
		if err := f.log.StartSession(attemptlog.Session{ID: id, Device: f.deviceID, Skill: skill, Level: l}); err != nil {
			f.t.Fatal(err)
		}
		for n := 1; n <= SessionLength; n++ {
			e := attemptlog.Event{Type: attemptlog.TypeAttempt, Device: f.deviceID, Session: id, Position: n, Outcome: "correct"}
			if _, _, err := f.log.RecordAttempt(e); err != nil {
				f.t.Fatal(err)
			}
		}
	}
}

func (f *fixture) answer(sessionID string, position int, ref, answer string) (int, AnswerResult, []byte) {
	f.t.Helper()
	status, raw := f.do(http.MethodPost, "/v1/sessions/"+sessionID+"/answers",
		AnswerRequest{Position: position, Ref: ref, Answer: answer})
	var res AnswerResult
	if status == http.StatusOK {
		decode(f.t, raw, &res)
	}
	return status, res, raw
}

// exercise regenerates what the server showed, to know the right answer.
func (f *fixture) exercise(ref string) exact.Exercise {
	f.t.Helper()
	r, err := exact.ParseRef(ref)
	if err != nil {
		f.t.Fatal(err)
	}
	e, err := f.reg.Regenerate(r)
	if err != nil {
		f.t.Fatal(err)
	}
	return e
}

// right types the correct answer the way the child would.
func (f *fixture) right(ref string) string {
	f.t.Helper()
	e := f.exercise(ref)
	if e.Kind == grading.KindChoice {
		return strconv.Itoa(feedback.CorrectOption(e))
	}
	s, err := grading.Format(e.Answer, e.Kind)
	if err != nil {
		f.t.Fatal(err)
	}
	return s
}

func decode(t *testing.T, raw []byte, v any) {
	t.Helper()
	if err := json.Unmarshal(raw, v); err != nil {
		t.Fatalf("decode %s: %v", raw, err)
	}
}

// assertError checks the contract's Error shape.
func assertError(t *testing.T, status int, raw []byte, wantStatus int, wantCode ErrorErrorCode) {
	t.Helper()
	if status != wantStatus {
		t.Fatalf("status = %d, want %d (%s)", status, wantStatus, raw)
	}
	var e Error
	decode(t, raw, &e)
	if e.Error.Code != wantCode || e.Error.Message == "" {
		t.Errorf("error = %+v, want code %s and a message", e.Error, wantCode)
	}
}

func TestHealth(t *testing.T) {
	f := newFixture(t)
	status, raw := f.do(http.MethodGet, "/healthz", nil)
	if status != http.StatusOK || strings.TrimSpace(string(raw)) != `{"status":"ok"}` {
		t.Errorf("GET /healthz = %d %s", status, raw)
	}
}

func TestListSkills(t *testing.T) {
	f := newFixture(t)
	status, raw := f.do(http.MethodGet, "/v1/skills", nil)
	if status != http.StatusOK {
		t.Fatalf("status %d: %s", status, raw)
	}
	var skills []Skill
	decode(t, raw, &skills)

	want := []string{exact.SkillEquivalentFractions, exact.SkillCompareFractions, exact.SkillAddSubtractFractions, exact.SkillFractionOfQuantity, exact.SkillRound}
	if len(skills) != len(want) {
		t.Fatalf("got %d skills, want %d", len(skills), len(want))
	}
	for i, s := range skills {
		if s.Id != want[i] || s.Title == "" || len(s.Levels) != 3 {
			t.Errorf("skill %d = %+v", i, s)
		}
		for j, l := range s.Levels {
			if l.Level != j+1 || l.Description == "" {
				t.Errorf("%s level %d = %+v", s.Id, j+1, l)
			}
		}
	}
}

// ADR-022: the session payload never carries what would give the answer
// away, for every skill and level.
func TestSessionCarriesNoAnswers(t *testing.T) {
	f := newFixture(t)
	for _, g := range f.reg.Generators() {
		f.unlock(g.SkillID(), g.Levels())
		for level := 1; level <= g.Levels(); level++ {
			status, raw := f.do(http.MethodPost, "/v1/sessions", CreateSessionRequest{SkillId: g.SkillID(), Level: level})
			if status != http.StatusCreated {
				t.Fatalf("%s level %d: %d %s", g.SkillID(), level, status, raw)
			}
			for _, leak := range []string{`"answer"`, `"correct"`, `"misconception"`, `"expected"`, `"require_irreducible"`} {
				if bytes.Contains(raw, []byte(leak)) {
					t.Errorf("%s level %d: payload contains %s: %s", g.SkillID(), level, leak, raw)
				}
			}

			var s Session
			decode(t, raw, &s)
			if len(s.Exercises) != SessionLength || s.SkillId == nil || *s.SkillId != g.SkillID() || s.Level == nil || *s.Level != level {
				t.Fatalf("session = %+v", s)
			}
			for _, ex := range s.Exercises {
				e := f.exercise(ex.Ref)
				if ex.Prompt != e.Prompt || string(ex.Kind) != e.Kind.String() {
					t.Errorf("exercise %s does not match its ref: %+v", ex.Ref, ex)
				}
				if (ex.Options != nil) != (len(e.Options) > 0) {
					t.Errorf("exercise %s options = %v", ex.Ref, ex.Options)
				}
			}
		}
	}
}

func TestCreateSessionRejects(t *testing.T) {
	f := newFixture(t)

	status, raw := f.do(http.MethodPost, "/v1/sessions", CreateSessionRequest{SkillId: "mat.nao_existe", Level: 1})
	assertError(t, status, raw, http.StatusNotFound, ErrorErrorCodeNotFound)

	for _, level := range []int{0, 4} {
		status, raw = f.do(http.MethodPost, "/v1/sessions", CreateSessionRequest{SkillId: exact.SkillEquivalentFractions, Level: level})
		assertError(t, status, raw, http.StatusNotFound, ErrorErrorCodeNotFound)
	}

	status, raw = f.do(http.MethodPost, "/v1/sessions", []byte(`{"skill_id":`))
	assertError(t, status, raw, http.StatusBadRequest, ErrorErrorCodeBadRequest)
}

func TestAnswerOutcomes(t *testing.T) {
	f := newFixture(t)
	f.unlock(exact.SkillEquivalentFractions, 2)
	s := f.startSession(exact.SkillEquivalentFractions, 2) // simplify: irreducible answer required
	ex := s.Exercises

	right := f.right(ex[0].Ref)
	_, res, _ := f.answer(s.SessionId, 1, ex[0].Ref, right)
	if res.Outcome != Correct || res.Expected == nil || *res.Expected != right || res.Message != "Certo!" {
		t.Errorf("correct answer: %+v", res)
	}

	e := f.exercise(ex[1].Ref)
	doubled := fmt.Sprintf("%d/%d", 2*e.Answer.Num().Int64(), 2*e.Answer.Denom().Int64())
	_, res, _ = f.answer(s.SessionId, 2, ex[1].Ref, doubled)
	if res.Outcome != NotSimplified || !strings.HasPrefix(res.Message, "Quase!") {
		t.Errorf("unsimplified answer: %+v", res)
	}

	_, res, _ = f.answer(s.SessionId, 3, ex[2].Ref, "999/1000")
	if res.Outcome != Wrong || res.Expected == nil || *res.Expected != f.right(ex[2].Ref) {
		t.Errorf("wrong answer: %+v", res)
	}
	if res.Steps == nil || len(*res.Steps) < 2 {
		t.Errorf("a wrong answer must explain the method: %+v", res)
	}
}

// Invalid input is not an attempt and never reveals the answer.
func TestInvalidInputIsNotAnAttempt(t *testing.T) {
	f := newFixture(t)
	s := f.startSession(exact.SkillFractionOfQuantity, 1)
	ref := s.Exercises[0].Ref

	status, res, raw := f.answer(s.SessionId, 1, ref, "abc")
	if status != http.StatusOK || res.Outcome != InvalidInput || res.Message == "" {
		t.Fatalf("invalid input: %d %s", status, raw)
	}
	if bytes.Contains(raw, []byte(`"expected"`)) || bytes.Contains(raw, []byte(f.right(ref))) {
		t.Errorf("invalid input reveals the answer: %s", raw)
	}
	if _, graded := f.log.Graded(s.SessionId, 1); graded {
		t.Error("invalid input was logged as an attempt")
	}

	_, res, _ = f.answer(s.SessionId, 1, ref, f.right(ref))
	if res.Outcome != Correct {
		t.Errorf("after invalid input, the right answer was graded %s", res.Outcome)
	}
}

// Choices are answered with the option's number, from 1, exactly as the
// grader expects; the option's text is not an answer.
func TestChoiceWireFormat(t *testing.T) {
	f := newFixture(t)
	f.unlock(exact.SkillEquivalentFractions, 3)
	s := f.startSession(exact.SkillEquivalentFractions, 3)

	ex := s.Exercises[0]
	e := f.exercise(ex.Ref)
	n := feedback.CorrectOption(e)
	_, res, _ := f.answer(s.SessionId, 1, ex.Ref, strconv.Itoa(n))
	if res.Outcome != Correct || *res.Expected != (*ex.Options)[n-1] {
		t.Errorf("choosing option %d: %+v", n, res)
	}

	ex = s.Exercises[1]
	e = f.exercise(ex.Ref)
	wrong := 1
	if feedback.CorrectOption(e) == 1 {
		wrong = 2
	}
	_, res, _ = f.answer(s.SessionId, 2, ex.Ref, strconv.Itoa(wrong))
	if res.Outcome != Wrong || res.Hint == nil || *res.Hint == "" {
		t.Errorf("choosing wrong option %d: %+v", wrong, res)
	}

	ex = s.Exercises[2]
	e = f.exercise(ex.Ref)
	text := (*ex.Options)[feedback.CorrectOption(e)-1]
	_, res, _ = f.answer(s.SessionId, 3, ex.Ref, text)
	if res.Outcome != InvalidInput {
		t.Errorf("answering with the option text %q: %+v", text, res)
	}
	_, res, _ = f.answer(s.SessionId, 3, ex.Ref, "5")
	if res.Outcome != InvalidInput || !strings.Contains(res.Message, "de 1 a 4") {
		t.Errorf("option 5 of 4: %+v", res)
	}
}

// A retried answer is never counted twice, also after a restart.
func TestFirstGradedAnswerIsFinal(t *testing.T) {
	f := newFixture(t)
	s := f.startSession(exact.SkillEquivalentFractions, 1)
	ref := s.Exercises[0].Ref

	_, first, _ := f.answer(s.SessionId, 1, ref, f.right(ref))
	_, retry, _ := f.answer(s.SessionId, 1, ref, f.right(ref))
	_, changed, _ := f.answer(s.SessionId, 1, ref, "999")
	if first.Outcome != Correct || retry.Outcome != Correct || changed.Outcome != Correct {
		t.Errorf("first %s, retry %s, changed answer %s; want all correct", first.Outcome, retry.Outcome, changed.Outcome)
	}

	if n := countAttempts(t, f.logPath); n != 1 {
		t.Errorf("log has %d attempts, want 1", n)
	}

	// Restart: a new server reading the same log.
	path := f.logPath
	f.http.Close()
	if err := f.log.Close(); err != nil {
		t.Fatal(err)
	}
	g := newFixtureAt(t, path)
	g.token, g.deviceID = f.token, f.deviceID // the same tablet, after the restart
	_, after, _ := g.answer(s.SessionId, 1, ref, "999")
	if after.Outcome != Correct {
		t.Errorf("after restart the position was graded %s, want the first answer kept", after.Outcome)
	}
}

func TestAnswerRejects(t *testing.T) {
	f := newFixture(t)
	s := f.startSession(exact.SkillEquivalentFractions, 1)
	ref := s.Exercises[0].Ref

	status, _, raw := f.answer("s_0000000000000999", 1, ref, "1")
	assertError(t, status, raw, http.StatusNotFound, ErrorErrorCodeNotFound)

	for _, pos := range []int{0, 6} {
		status, _, raw = f.answer(s.SessionId, pos, ref, "1")
		assertError(t, status, raw, http.StatusBadRequest, ErrorErrorCodeBadRequest)
	}

	// The ref must be the one shown at that position.
	status, _, raw = f.answer(s.SessionId, 2, ref, "1")
	assertError(t, status, raw, http.StatusBadRequest, ErrorErrorCodeBadRequest)

	status, _, raw = f.answer(s.SessionId, 1, ref, strings.Repeat("9", maxAnswerLen+1))
	assertError(t, status, raw, http.StatusBadRequest, ErrorErrorCodeBadRequest)

	status, raw = f.do(http.MethodPost, "/v1/sessions/"+s.SessionId+"/answers", []byte(`not json`))
	assertError(t, status, raw, http.StatusBadRequest, ErrorErrorCodeBadRequest)
}

// A session belongs to the device that started it.
func TestSessionBelongsToItsDevice(t *testing.T) {
	f := newFixture(t)
	ctx := WithDevice(context.Background(), "d_niece")

	created, err := f.server.CreateSession(ctx, CreateSessionRequestObject{
		Body: &CreateSessionRequest{SkillId: exact.SkillEquivalentFractions, Level: 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	s := Session(created.(CreateSession201JSONResponse))

	other := WithDevice(context.Background(), "d_other")
	resp, err := f.server.SubmitAnswer(other, SubmitAnswerRequestObject{
		SessionId: s.SessionId,
		Body:      &AnswerRequest{Position: 1, Ref: s.Exercises[0].Ref, Answer: "1"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := resp.(SubmitAnswer404JSONResponse); !ok {
		t.Errorf("another device got %T, want 404", resp)
	}
}

func TestRetiredGeneratorVersionIsGone(t *testing.T) {
	f := newFixture(t)
	ref := "mat.fracoes_equivalentes@99:1:42"
	err := f.log.StartSession(attemptlog.Session{
		ID: "s_old", Device: f.deviceID, Skill: exact.SkillEquivalentFractions, Level: 1,
		Refs: []string{ref, "b", "c", "d", "e"}, Started: time.Now(),
	})
	if err != nil {
		t.Fatal(err)
	}

	status, _, raw := f.answer("s_old", 1, ref, "1")
	assertError(t, status, raw, http.StatusGone, ErrorErrorCodeGone)
}

func TestUnknownRouteIsJSON(t *testing.T) {
	f := newFixture(t)
	status, raw := f.do(http.MethodGet, "/v1/nope", nil)
	assertError(t, status, raw, http.StatusNotFound, ErrorErrorCodeNotFound)
}

func TestUpcomingTestsEmptyUntilStep8(t *testing.T) {
	f := newFixture(t)
	status, raw := f.do(http.MethodGet, "/v1/tests/upcoming", nil)
	if status != http.StatusOK || strings.TrimSpace(string(raw)) != "[]" {
		t.Errorf("GET /v1/tests/upcoming = %d %s, want 200 []", status, raw)
	}
}

func TestLatestApp(t *testing.T) {
	f := newFixture(t)
	status, raw := f.do(http.MethodGet, "/v1/app/latest", nil)
	assertError(t, status, raw, http.StatusNotFound, ErrorErrorCodeNotFound)

	release := AppRelease{VersionCode: 2, VersionName: "0.2.0", ApkUrl: "https://example.test/a.apk", Sha256: strings.Repeat("a", 64)}
	g := newFixture(t, WithRelease(release))
	status, raw = g.do(http.MethodGet, "/v1/app/latest", nil)
	var got AppRelease
	if status == http.StatusOK {
		decode(t, raw, &got)
	}
	if status != http.StatusOK || got != release {
		t.Errorf("GET /v1/app/latest = %d %s", status, raw)
	}
}

func countAttempts(t *testing.T, path string) int {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Count(string(b), `"type":"attempt"`)
}
