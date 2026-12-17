package httpapi

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	mathrand "math/rand/v2"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/WHAIT666/tpc-plus/backend/internal/attemptlog"
	"github.com/WHAIT666/tpc-plus/backend/internal/calendar"
	"github.com/WHAIT666/tpc-plus/backend/internal/devices"
	"github.com/WHAIT666/tpc-plus/backend/internal/engine/exact"
	"github.com/WHAIT666/tpc-plus/backend/internal/feedback"
	"github.com/WHAIT666/tpc-plus/backend/internal/grading"
	"github.com/WHAIT666/tpc-plus/backend/internal/release"
	"github.com/WHAIT666/tpc-plus/backend/internal/tutor"
	"github.com/WHAIT666/tpc-plus/backend/internal/voice"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

// SessionLength is how many exercises a practice session has.
const SessionLength = 5

// ReviewLength is how many a review for a test has: a small mock test.
const ReviewLength = 8

// maxAnswerLen matches AnswerRequest.answer.maxLength in the contract. The
// grader enforces the real input rules; this only bounds the work.
const maxAnswerLen = 256

// Messages for the child in error responses, in European Portuguese.
const (
	msgBadRequest      = "Não percebi o pedido. Atualiza a app e tenta outra vez."
	msgNoSkill         = "Este tema não existe."
	msgNoLevel         = "Este nível não existe."
	msgNoVoice         = "Não há gravação para isto."
	msgCannotSpeak     = "Agora não consigo ler isto em voz alta. Podes ler tu no ecrã."
	msgCannotAsk       = "Agora não consigo responder a dúvidas. Experimenta o passo a passo, ou pergunta a um adulto."
	msgAskedEnough     = "Hoje já fizeste muitas perguntas! Experimenta o passo a passo, ou pergunta a um adulto."
	msgLocked          = "Este nível ainda está fechado. Acerta 4 em 5 à primeira no nível %d para o abrir."
	msgNoSession       = "Esta sessão já não existe. Começa uma nova."
	msgExerciseChanged = "Este exercício mudou. Começa uma nova sessão."
	msgNoRelease       = "Ainda não há uma versão nova da app."
	msgNotFound        = "Não encontrei isto."
	msgNoTest          = "Este teste já passou ou não existe."
	msgNoReview        = "Ainda não há exercícios para os temas deste teste."
	msgInternal        = "Algo correu mal do nosso lado. Tenta outra vez daqui a pouco."
)

// Server implements StrictServerInterface on top of the exact engine, the
// attempt log and the device store.
type Server struct {
	reg       *exact.Registry
	log       *attemptlog.Log
	devices   *devices.Store
	limits    Limits
	now       func() time.Time
	newSeed   func() uint64
	newID     func() (string, error)
	release   *AppRelease
	releases  *release.Store
	errLogger *slog.Logger
	calendar  *calendar.Store
	voice     *voice.Store
	tutor     *tutor.Tutor
	loc       *time.Location

	deviceLimit *limiter
	pairLimit   *limiter
}

var _ StrictServerInterface = (*Server)(nil)

// Option configures a Server.
type Option func(*Server)

// WithClock sets the clock, for tests.
func WithClock(now func() time.Time) Option { return func(s *Server) { s.now = now } }

// WithSeeds sets where session seeds come from, for tests.
func WithSeeds(next func() uint64) Option { return func(s *Server) { s.newSeed = next } }

// WithSessionIDs sets where session IDs come from, for tests.
func WithSessionIDs(next func() (string, error)) Option {
	return func(s *Server) { s.newID = next }
}

// WithCalendar sets the test calendar and the child's time zone, which
// decides what "today" is (ADR-024).
func WithCalendar(c *calendar.Store, loc *time.Location) Option {
	return func(s *Server) { s.calendar, s.loc = c, loc }
}

// WithReleases sets where GET /v1/app/latest reads the newest release from
// (ADR-023); `admin release set` writes it.
func WithReleases(r *release.Store) Option { return func(s *Server) { s.releases = r } }

// WithRelease sets a fixed app release, for tests.
func WithRelease(r AppRelease) Option { return func(s *Server) { s.release = &r } }

// WithVoice sets where the recordings are (ADR-028). Without it nothing can
// be listened to.
func WithVoice(v *voice.Store) Option { return func(s *Server) { s.voice = v } }

// WithTutor sets who answers her own questions (ADR-029). Without it the app
// does not offer to ask.
func WithTutor(t *tutor.Tutor) Option { return func(s *Server) { s.tutor = t } }

// WithLimits sets the request budgets; see DefaultLimits.
func WithLimits(l Limits) Option { return func(s *Server) { s.limits = l } }

// WithLogger sets the logger for server errors.
func WithLogger(l *slog.Logger) Option { return func(s *Server) { s.errLogger = l } }

// NewServer returns a Server that serves exercises from reg, records
// attempts in log and accepts only devices paired in devs.
func NewServer(reg *exact.Registry, log *attemptlog.Log, devs *devices.Store, opts ...Option) *Server {
	s := &Server{
		reg:       reg,
		log:       log,
		devices:   devs,
		limits:    DefaultLimits,
		now:       time.Now,
		newSeed:   func() uint64 { return mathrand.Uint64N(1_000_000_000) },
		newID:     newSessionID,
		errLogger: slog.Default(),
		loc:       time.UTC,
	}
	for _, o := range opts {
		o(s)
	}
	s.deviceLimit = newLimiter(s.limits.DeviceRate, s.limits.DeviceBurst, s.now)
	s.pairLimit = newLimiter(s.limits.PairRate, s.limits.PairBurst, s.now)
	return s
}

// Handler returns the HTTP handler for the whole API: body limit, device
// authentication and rate limits first, then the generated routes. Every
// error, including unknown routes and malformed bodies, uses the contract's
// Error shape.
func (s *Server) Handler() http.Handler {
	strict := NewStrictHandlerWithOptions(s, nil, StrictHTTPServerOptions{
		RequestErrorHandlerFunc: func(w http.ResponseWriter, _ *http.Request, _ error) {
			writeError(w, http.StatusBadRequest, ErrorErrorCodeBadRequest, msgBadRequest)
		},
		ResponseErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			s.errLogger.ErrorContext(r.Context(), "request failed", "method", r.Method, "path", r.URL.Path, "err", err)
			writeError(w, http.StatusInternalServerError, ErrorErrorCodeInternal, msgInternal)
		},
	})

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusNotFound, ErrorErrorCodeNotFound, msgNotFound)
	})
	return s.guard(HandlerWithOptions(strict, StdHTTPServerOptions{
		BaseRouter: mux,
		ErrorHandlerFunc: func(w http.ResponseWriter, _ *http.Request, _ error) {
			writeError(w, http.StatusBadRequest, ErrorErrorCodeBadRequest, msgBadRequest)
		},
	}))
}

// GetHealth reports that the server is up.
func (s *Server) GetHealth(context.Context, GetHealthRequestObject) (GetHealthResponseObject, error) {
	return GetHealth200JSONResponse{Status: Ok}, nil
}

// PairDevice exchanges a single-use code for a device token. Attempts share
// one server-wide budget, so codes cannot be guessed.
func (s *Server) PairDevice(_ context.Context, req PairDeviceRequestObject) (PairDeviceResponseObject, error) {
	if ok, _ := s.pairLimit.allow("pair"); !ok {
		return PairDevice429JSONResponse{TooManyRequestsJSONResponse(errorBody(ErrorErrorCodeTooManyRequests, msgTooManyRequests))}, nil
	}
	if req.Body == nil {
		return PairDevice400JSONResponse{BadRequestJSONResponse(errorBody(ErrorErrorCodeBadRequest, msgBadRequest))}, nil
	}

	_, token, err := s.devices.Pair(req.Body.Code)
	if errors.Is(err, devices.ErrInvalidCode) {
		return PairDevice401JSONResponse(errorBody(ErrorErrorCodeUnauthorized, msgBadCode)), nil
	}
	if err != nil {
		return nil, fmt.Errorf("pair device: %w", err)
	}
	return PairDevice200JSONResponse{DeviceToken: token}, nil
}

// ListSkills lists every skill in teaching order.
func (s *Server) ListSkills(ctx context.Context, _ ListSkillsRequestObject) (ListSkillsResponseObject, error) {
	gens := s.reg.Generators()
	skills := make(ListSkills200JSONResponse, 0, len(gens))
	for _, g := range gens {
		descriptions := g.LevelDescriptions()
		levels := make([]SkillLevel, len(descriptions))
		for i, d := range descriptions {
			levels[i] = SkillLevel{Level: i + 1, Description: d}
		}
		skills = append(skills, Skill{Id: g.SkillID(), Title: g.Title(), Levels: levels, UnlockedLevel: s.unlocked(ctx, g)})
	}
	return skills, nil
}

// CreateSession generates SessionLength exercises from consecutive seeds and
// records the session. The exercises sent back carry no answers (ADR-022).
func (s *Server) CreateSession(ctx context.Context, req CreateSessionRequestObject) (CreateSessionResponseObject, error) {
	if req.Body == nil {
		return CreateSession400JSONResponse{BadRequestJSONResponse(errorBody(ErrorErrorCodeBadRequest, msgBadRequest))}, nil
	}
	g, err := s.reg.Generator(req.Body.SkillId)
	if err != nil {
		return CreateSession404JSONResponse(errorBody(ErrorErrorCodeNotFound, msgNoSkill)), nil
	}
	level := req.Body.Level
	if level < 1 || level > g.Levels() {
		return CreateSession404JSONResponse(errorBody(ErrorErrorCodeNotFound, msgNoLevel)), nil
	}
	if open := s.unlocked(ctx, g); level > open {
		return CreateSession403JSONResponse(errorBody(ErrorErrorCodeLocked, fmt.Sprintf(msgLocked, open))), nil
	}

	plan := make([]planned, SessionLength)
	for i := range plan {
		plan[i] = planned{gen: g, level: level}
	}
	id, exercises, err := s.startSession(ctx, g.SkillID(), level, plan)
	if err != nil {
		return nil, fmt.Errorf("create session: %w", err)
	}
	skill := g.SkillID()
	return CreateSession201JSONResponse{SessionId: id, SkillId: &skill, Level: &level, Exercises: exercises, CanAsk: s.canAsk()}, nil
}

// PassMark is how many right answers out of SessionLength unlock the next
// level: most of them, so the method is learnt, not guessed.
const PassMark = 4

// unlocked is the highest level of g this device may start.
func (s *Server) unlocked(ctx context.Context, g exact.Generator) int {
	return s.log.Unlocked(DeviceFrom(ctx), g.SkillID(), g.Levels(), SessionLength, PassMark)
}

// planned is one exercise of a session before it is generated.
type planned struct {
	gen   exact.Generator
	level int
}

// startSession generates the planned exercises from consecutive seeds and
// records the session under label and level (0 for a mixed review).
func (s *Server) startSession(ctx context.Context, label string, level int, plan []planned) (string, []Exercise, error) {
	id, err := s.newID()
	if err != nil {
		return "", nil, err
	}
	seed := s.newSeed()

	exercises := make([]Exercise, len(plan))
	refs := make([]string, len(plan))
	for i, p := range plan {
		e, err := p.gen.Generate(seed+uint64(i), p.level)
		if err != nil {
			return "", nil, err
		}
		exercises[i] = toExercise(e)
		refs[i] = exercises[i].Ref
	}

	err = s.log.StartSession(attemptlog.Session{
		ID: id, Device: DeviceFrom(ctx), Skill: label, Level: level, Refs: refs, Started: s.now(),
	})
	if err != nil {
		return "", nil, err
	}
	return id, exercises, nil
}

// toExercise is what the child sees of an exercise: never the answer, the
// correct flag or the misconceptions.
func toExercise(e exact.Exercise) Exercise {
	out := Exercise{Ref: e.Ref().String(), Prompt: e.Prompt, Kind: AnswerKind(e.Kind.String())}
	if len(e.Options) > 0 {
		texts := make([]string, len(e.Options))
		for i, o := range e.Options {
			texts[i] = o.Text
		}
		out.Options = &texts
	}
	return out
}

// SubmitAnswer grades one answer. Input that cannot be read is not an
// attempt. The first graded answer for a position and try is final. An app
// that says which try it is sending lets her go on until she gets it right,
// and is never sent the answer (ADR-026).
func (s *Server) SubmitAnswer(ctx context.Context, req SubmitAnswerRequestObject) (SubmitAnswerResponseObject, error) {
	badRequest := SubmitAnswer400JSONResponse{BadRequestJSONResponse(errorBody(ErrorErrorCodeBadRequest, msgBadRequest))}
	body := req.Body
	if body == nil || len(body.Answer) > maxAnswerLen {
		return badRequest, nil
	}

	try := onlyTry
	if body.Attempt != nil {
		try = *body.Attempt
		if try < firstTry || try > maxTries {
			return badRequest, nil
		}
	}

	device := DeviceFrom(ctx)
	sess, e, err := s.shown(device, req.SessionId, body.Position, body.Ref)
	switch {
	case errors.Is(err, errNoSession):
		return SubmitAnswer404JSONResponse(errorBody(ErrorErrorCodeNotFound, msgNoSession)), nil
	case errors.Is(err, errNotShown):
		return badRequest, nil
	case errors.Is(err, exact.ErrVersionGone):
		return SubmitAnswer410JSONResponse(errorBody(ErrorErrorCodeGone, msgExerciseChanged)), nil
	case err != nil:
		return nil, fmt.Errorf("submit answer: %w", err)
	}

	event := attemptlog.Event{
		Device: device, Session: sess.ID, Position: body.Position, Ref: body.Ref, Answer: body.Answer,
	}
	if try > firstTry {
		// A new try follows a miss. After a right answer there is nothing
		// left to try, and she sees that answer again.
		prev, done := s.log.Try(sess.ID, body.Position, try-1)
		if !done {
			return badRequest, nil
		}
		if prev.Outcome == string(Correct) {
			return s.regrade(e, prev.Answer, try-1)
		}
		event.Try = try
	}
	// A try already graded keeps its first answer, whatever comes now.
	if prev, done := s.log.Try(sess.ID, body.Position, try); done {
		return s.regrade(e, prev.Answer, try)
	}

	res, err := grading.Grade(body.Answer, e.Key())
	if err != nil {
		return nil, fmt.Errorf("submit answer: %w", err)
	}
	if res.Outcome == grading.OutcomeInvalidInput {
		return s.result(e, body.Answer, res, try)
	}

	event.Time, event.Outcome = s.now(), outcome(res.Outcome)
	final, recorded, err := s.log.RecordAttempt(event)
	if err != nil {
		return nil, fmt.Errorf("submit answer: %w", err)
	}
	if !recorded {
		// A concurrent retry got there first.
		return s.regrade(e, final.Answer, try)
	}
	return s.result(e, body.Answer, res, try)
}

// Which try at an exercise an answer is. Later ones count up from firstTry.
const (
	onlyTry  = 0 // the app did not say, so it cannot offer another
	firstTry = 1
	maxTries = 99 // far more than she needs; it only keeps the log bounded
)

// Why a session and reference do not name an exercise she was shown.
var (
	errNoSession = errors.New("no such session for this device")
	errNotShown  = errors.New("not the exercise at this position")
)

// shown returns the session and the exercise it showed at position, which
// must be ref.
func (s *Server) shown(device, sessionID string, position int, ref string) (attemptlog.Session, exact.Exercise, error) {
	sess, ok := s.log.Session(sessionID)
	if !ok || sess.Device != device {
		return attemptlog.Session{}, exact.Exercise{}, errNoSession
	}
	if position < 1 || position > len(sess.Refs) || ref != sess.Refs[position-1] {
		return attemptlog.Session{}, exact.Exercise{}, errNotShown
	}
	parsed, err := exact.ParseRef(ref)
	if err != nil {
		return attemptlog.Session{}, exact.Exercise{}, errNotShown
	}
	e, err := s.reg.Regenerate(parsed)
	return sess, e, err
}

// AnswerStep checks her answer to one question of the guided conversation
// (ADR-027) and returns the next one, or another way to look at this one.
// The conversation is there to help with a miss, so it needs one.
func (s *Server) AnswerStep(ctx context.Context, req AnswerStepRequestObject) (AnswerStepResponseObject, error) {
	badRequest := AnswerStep400JSONResponse{BadRequestJSONResponse(errorBody(ErrorErrorCodeBadRequest, msgBadRequest))}
	body := req.Body
	if body == nil || len(body.Answer) > maxAnswerLen || body.Try < 1 || body.Try > maxTries {
		return badRequest, nil
	}
	device := DeviceFrom(ctx)
	sess, e, err := s.shown(device, req.SessionId, body.Position, body.Ref)
	switch {
	case errors.Is(err, errNoSession):
		return AnswerStep404JSONResponse(errorBody(ErrorErrorCodeNotFound, msgNoSession)), nil
	case errors.Is(err, errNotShown):
		return badRequest, nil
	case errors.Is(err, exact.ErrVersionGone):
		return AnswerStep410JSONResponse(errorBody(ErrorErrorCodeGone, msgExerciseChanged)), nil
	case err != nil:
		return nil, fmt.Errorf("answer step: %w", err)
	}
	if first, done := s.log.Graded(sess.ID, body.Position); !done || first.Outcome == string(Correct) {
		return badRequest, nil
	}
	if body.Step < 1 || body.Step > len(e.Talk) {
		return badRequest, nil
	}

	q := e.Talk[body.Step-1]
	typed, err := grading.Parse(body.Answer, grading.KindInteger)
	if err != nil {
		// Not an answer, so it is not logged and uses up no explanation.
		return AnswerStep200JSONResponse{Right: false, Message: feedback.StepUnreadable, Voice: s.clips(feedback.StepUnreadable)}, nil
	}
	right := typed.Value.IsInt() && typed.Value.Num().IsInt64() && typed.Value.Num().Int64() == int64(q.Answer)

	result := Wrong
	if right {
		result = Correct
	}
	err = s.log.RecordStep(attemptlog.Event{
		Time: s.now(), Device: device, Session: sess.ID, Position: body.Position, Ref: body.Ref,
		Step: body.Step, Try: body.Try, Answer: body.Answer, Outcome: string(result),
	})
	if err != nil {
		return nil, fmt.Errorf("answer step: %w", err)
	}

	if !right {
		help := feedback.StepHelp(q, body.Try)
		return AnswerStep200JSONResponse{Right: false, Message: help, Voice: s.clips(help)}, nil
	}
	praise := feedback.StepRight(body.Step, len(e.Talk))
	out := AnswerStep200JSONResponse{Right: true, Message: praise, Voice: s.clips(praise)}
	if body.Step < len(e.Talk) {
		out.Next = s.talkStep(e, body.Step+1)
	}
	return out, nil
}

// talkStep is question n of e's conversation, from 1, or nil without one.
func (s *Server) talkStep(e exact.Exercise, n int) *TalkStep {
	if n > len(e.Talk) {
		return nil
	}
	say := e.Talk[n-1].Say
	return &TalkStep{Step: n, Steps: len(e.Talk), Say: say, Voice: s.clips(strings.Join(say, " "))}
}

// clips are the recordings that read text aloud, or nil when it has to stay
// silent.
func (s *Server) clips(text string) *[]string {
	if c := s.voice.Clips(text); len(c) > 0 {
		return &c
	}
	return nil
}

// canAsk is true while her questions would be answered, and nil otherwise.
func (s *Server) canAsk() *bool {
	if ok := s.tutor.Available(); ok {
		return &ok
	}
	return nil
}

// askTimeout is the longest she waits for a reply. The app and the
// connection (see guard) wait a little longer.
const askTimeout = 40 * time.Second

// AskQuestion answers her own question about an exercise (ADR-029).
func (s *Server) AskQuestion(ctx context.Context, req AskQuestionRequestObject) (AskQuestionResponseObject, error) {
	badRequest := AskQuestion400JSONResponse{BadRequestJSONResponse(errorBody(ErrorErrorCodeBadRequest, msgBadRequest))}
	body := req.Body
	if body == nil {
		return badRequest, nil
	}
	device := DeviceFrom(ctx)
	sess, e, err := s.shown(device, req.SessionId, body.Position, body.Ref)
	switch {
	case errors.Is(err, errNoSession):
		return AskQuestion404JSONResponse(errorBody(ErrorErrorCodeNotFound, msgNoSession)), nil
	case errors.Is(err, errNotShown):
		return badRequest, nil
	case errors.Is(err, exact.ErrVersionGone):
		return AskQuestion410JSONResponse(errorBody(ErrorErrorCodeGone, msgExerciseChanged)), nil
	case err != nil:
		return nil, fmt.Errorf("ask: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()
	reply, err := s.tutor.Answer(ctx, tutor.Question{
		Device: device, Session: sess.ID, Position: body.Position, Exercise: e, Tried: s.tried(sess.ID, body.Position), Text: body.Question,
	})
	switch {
	case errors.Is(err, tutor.ErrBadQuestion):
		return badRequest, nil
	case errors.Is(err, tutor.ErrTooMany):
		return AskQuestion429JSONResponse{TooManyRequestsJSONResponse(errorBody(ErrorErrorCodeTooManyRequests, msgAskedEnough))}, nil
	case err != nil:
		if !errors.Is(err, tutor.ErrUnavailable) {
			s.errLogger.Error("ask", "error", err) // never the question
		}
		return AskQuestion503JSONResponse(errorBody(ErrorErrorCodeUnavailable, msgCannotAsk)), nil
	}
	out := AskQuestion200JSONResponse{Reply: reply.Text}
	if reply.Clip != "" {
		out.Voice = &[]string{reply.Clip}
	}
	return out, nil
}

// tried are her wrong answers at a position, oldest first.
func (s *Server) tried(session string, position int) []string {
	var out []string
	for try := firstTry; try <= maxTries; try++ {
		a, ok := s.log.Try(session, position, try)
		if !ok {
			break
		}
		if a.Outcome != string(Correct) {
			out = append(out, a.Answer)
		}
	}
	return out
}

// GetVoice serves one recording: a sentence of the explanations (ADR-028),
// or a reply to this device's own question (ADR-030). They never change, so
// the app keeps them.
func (s *Server) GetVoice(ctx context.Context, req GetVoiceRequestObject) (GetVoiceResponseObject, error) {
	notFound := GetVoice404JSONResponse(errorBody(ErrorErrorCodeNotFound, msgNoVoice))
	path, ok := s.voice.File(req.Clip)
	if !ok {
		audio, err := s.tutor.Speak(ctx, DeviceFrom(ctx), req.Clip)
		switch {
		case errors.Is(err, tutor.ErrNoClip):
			return notFound, nil
		case err != nil:
			if !errors.Is(err, tutor.ErrUnavailable) {
				s.errLogger.Error("speak", "error", err) // never the reply
			}
			return GetVoice503JSONResponse(errorBody(ErrorErrorCodeUnavailable, msgCannotSpeak)), nil
		}
		return recording(audio), nil
	}
	audio, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return notFound, nil
	}
	if err != nil {
		return nil, fmt.Errorf("voice: %w", err)
	}
	return recording(audio), nil
}

func recording(mp3 []byte) GetVoice200AudiompegResponse {
	return GetVoice200AudiompegResponse{Body: bytes.NewReader(mp3), ContentLength: int64(len(mp3))}
}

// regrade answers with the result of an answer already in the log. Grading
// is deterministic, so this is exactly what the child saw the first time.
func (s *Server) regrade(e exact.Exercise, answer string, try int) (SubmitAnswerResponseObject, error) {
	res, err := grading.Grade(answer, e.Key())
	if err != nil {
		return nil, fmt.Errorf("regrade: %w", err)
	}
	return s.result(e, answer, res, try)
}

// result is the reply to one graded answer.
func (s *Server) result(e exact.Exercise, typed string, res grading.Result, try int) (SubmitAnswerResponseObject, error) {
	f := feedback.For(e, typed, res)
	missed := res.Outcome == grading.OutcomeWrong || res.Outcome == grading.OutcomeNotSimplified
	tryAgain := missed && try != onlyTry
	switch {
	case tryAgain:
		var err error
		f, err = feedback.Miss(e, typed, res, try, func() (exact.Exercise, error) { return s.similar(e, try) })
		if err != nil {
			return nil, fmt.Errorf("feedback: %w", err)
		}
	case try > firstTry && res.Outcome == grading.OutcomeCorrect:
		f = feedback.Persisted()
	}

	out := AnswerResult{Outcome: AnswerResultOutcome(outcome(res.Outcome)), Message: f.Message}
	if tryAgain {
		out.TryAgain = &tryAgain
		out.Talk = s.talkStep(e, 1)
		out.Voice = s.clips(feedback.Aloud(f, try))
	} else if res.Outcome != grading.OutcomeInvalidInput {
		// Never for invalid input or while she can try again: neither may
		// reveal the answer.
		out.Expected = &res.Expected
	}
	if f.Hint != "" {
		out.Hint = &f.Hint
	}
	if len(f.Steps) > 0 {
		out.Steps = &f.Steps
	}
	if len(f.Bars) > 0 {
		bars := make([]FractionBar, len(f.Bars))
		for i, b := range f.Bars {
			bars[i] = FractionBar{Label: b.Label, Parts: b.Parts, Filled: b.Filled, Crossed: b.Crossed}
		}
		out.Bars = &bars
	}
	return SubmitAnswer200JSONResponse(out), nil
}

// similar returns an exercise like e to show solved: same skill, level and
// shape, with another answer. It follows from e and the try alone, so a
// repeated request gets the same example and each miss gets a new one.
func (s *Server) similar(e exact.Exercise, try int) (exact.Exercise, error) {
	g, err := s.reg.Generator(e.SkillID)
	if err != nil {
		return exact.Exercise{}, err
	}
	// Far from e's seed: the seeds next to it are the rest of her session.
	for i := uint64(0); i < 1000; i++ {
		x, err := g.Generate(e.Seed+1_000_000*uint64(try)+i, e.Level)
		if err != nil {
			return exact.Exercise{}, err
		}
		if exact.Alike(e, x) {
			return x, nil
		}
	}
	return exact.Exercise{}, fmt.Errorf("no exercise like %s", e.Ref())
}

// outcome maps a grading outcome to its name in the contract.
func outcome(o grading.Outcome) string {
	switch o {
	case grading.OutcomeCorrect:
		return string(Correct)
	case grading.OutcomeWrong:
		return string(Wrong)
	case grading.OutcomeNotSimplified:
		return string(NotSimplified)
	default:
		return string(InvalidInput)
	}
}

// today is the current date in the child's time zone: "3 days before the
// test" means her days, not the server's.
func (s *Server) today() time.Time {
	return s.now().In(s.loc)
}

// GetReminder decides whether the tablet should remind her to practise: the
// soonest test with exercises 1 to 7 days away, and no session finished
// today. The app asks twice a day; the rule lives here so it is tested once.
func (s *Server) GetReminder(ctx context.Context, _ GetReminderRequestObject) (GetReminderResponseObject, error) {
	if s.calendar == nil {
		return GetReminder200JSONResponse{Remind: false}, nil
	}
	if s.log.CompletedOn(DeviceFrom(ctx), s.now(), s.loc) > 0 {
		return GetReminder200JSONResponse{Remind: false}, nil
	}
	tests, err := s.tests(calendar.Rule)
	if err != nil {
		return nil, fmt.Errorf("reminder: %w", err)
	}
	for _, t := range tests {
		if t.DaysLeft >= 1 && s.hasPractice(t.Subject) {
			return GetReminder200JSONResponse{Remind: true, Test: &t}, nil
		}
	}
	return GetReminder200JSONResponse{Remind: false}, nil
}

// ListUpcomingTests applies the calendar rule (ADR-024) to today.
func (s *Server) ListUpcomingTests(context.Context, ListUpcomingTestsRequestObject) (ListUpcomingTestsResponseObject, error) {
	out, err := s.tests(calendar.Rule)
	if err != nil {
		return nil, fmt.Errorf("upcoming tests: %w", err)
	}
	return ListUpcomingTests200JSONResponse(out), nil
}

// ListTests is the calendar screen: the whole term from today on.
func (s *Server) ListTests(context.Context, ListTestsRequestObject) (ListTestsResponseObject, error) {
	out, err := s.tests(calendar.Ahead)
	if err != nil {
		return nil, fmt.Errorf("all tests: %w", err)
	}
	return ListTests200JSONResponse(out), nil
}

// tests reads the calendar and shapes the tests that pick chooses for the
// app. It is never null: no calendar or no tests is an empty list.
func (s *Server) tests(pick func([]calendar.Test, time.Time) []calendar.Upcoming) ([]UpcomingTest, error) {
	out := []UpcomingTest{}
	if s.calendar == nil {
		return out, nil
	}
	tests, err := s.calendar.Tests()
	if err != nil {
		return nil, err
	}
	for _, u := range pick(tests, s.today()) {
		date, err := time.Parse(time.DateOnly, u.Date)
		if err != nil {
			continue
		}
		topics := u.Topics
		if topics == nil {
			topics = []string{}
		}
		out = append(out, UpcomingTest{
			Id: u.ID, Subject: u.Subject, SubjectTitle: u.SubjectTitle,
			Date: openapi_types.Date{Time: date}, DaysLeft: u.DaysLeft,
			Topics: topics, ReviewOffered: u.ReviewOffered && s.hasPractice(u.Subject),
		})
	}
	return out, nil
}

// hasPractice reports whether a subject has exercises yet: a test for one
// without (HGP until M5) is still shown as a reminder, but offers no review.
func (s *Server) hasPractice(subject string) bool {
	for _, id := range s.reg.SkillIDs() {
		if strings.HasPrefix(id, subject+".") {
			return true
		}
	}
	return false
}

// StartTestReview builds a session that mixes the test's topics and levels:
// topic i mod n at level i mod 3 + 1, so five exercises touch every topic
// and every level when there are few topics.
func (s *Server) StartTestReview(ctx context.Context, req StartTestReviewRequestObject) (StartTestReviewResponseObject, error) {
	notFound := StartTestReview404JSONResponse(errorBody(ErrorErrorCodeNotFound, msgNoTest))
	if s.calendar == nil {
		return notFound, nil
	}
	test, err := s.calendar.Find(req.TestId)
	if errors.Is(err, calendar.ErrUnknownTest) {
		return notFound, nil
	}
	if err != nil {
		return nil, fmt.Errorf("test review: %w", err)
	}
	if days, err := calendar.DaysLeft(s.today(), test.Date); err != nil || days < 0 {
		return notFound, nil
	}

	var gens []exact.Generator
	for _, id := range test.Topics {
		if g, err := s.reg.Generator(id); err == nil {
			gens = append(gens, g)
		}
	}
	if len(test.Topics) == 0 && test.Subject == "mat" {
		gens = s.reg.Generators()
	}
	if len(gens) == 0 {
		return StartTestReview404JSONResponse(errorBody(ErrorErrorCodeNotFound, msgNoReview)), nil
	}

	plan := make([]planned, ReviewLength)
	for i := range plan {
		g := gens[i%len(gens)]
		plan[i] = planned{gen: g, level: min(i%3+1, g.Levels())}
	}
	id, exercises, err := s.startSession(ctx, "review:"+test.ID, 0, plan)
	if err != nil {
		return nil, fmt.Errorf("test review: %w", err)
	}
	testID := test.ID
	return StartTestReview201JSONResponse{SessionId: id, TestId: &testID, Exercises: exercises, CanAsk: s.canAsk()}, nil
}

// GetLatestApp returns the newest published release, if any.
func (s *Server) GetLatestApp(context.Context, GetLatestAppRequestObject) (GetLatestAppResponseObject, error) {
	if s.releases != nil {
		r, err := s.releases.Latest()
		if err != nil {
			return nil, fmt.Errorf("latest app: %w", err)
		}
		if r != nil {
			return GetLatestApp200JSONResponse{VersionCode: r.VersionCode, VersionName: r.VersionName, ApkUrl: r.APKURL, Sha256: r.SHA256}, nil
		}
	}
	if s.release == nil {
		return GetLatestApp404JSONResponse(errorBody(ErrorErrorCodeNotFound, msgNoRelease)), nil
	}
	return GetLatestApp200JSONResponse(*s.release), nil
}

func errorBody(code ErrorErrorCode, message string) Error {
	var e Error
	e.Error.Code = code
	e.Error.Message = message
	return e
}

func writeError(w http.ResponseWriter, status int, code ErrorErrorCode, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(errorBody(code, message))
}

// newSessionID returns "s_" and 16 random hex digits.
func newSessionID() (string, error) {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("session id: %w", err)
	}
	return "s_" + hex.EncodeToString(b[:]), nil
}

type deviceKey struct{}

// WithDevice returns ctx carrying the ID of the paired device making the
// request. The auth middleware (M2 step 4) sets it.
func WithDevice(ctx context.Context, device string) context.Context {
	return context.WithValue(ctx, deviceKey{}, device)
}

// DeviceFrom returns the device ID in ctx, or "" when there is none.
func DeviceFrom(ctx context.Context) string {
	d, _ := ctx.Value(deviceKey{}).(string)
	return d
}
