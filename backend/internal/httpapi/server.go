package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	mathrand "math/rand/v2"
	"net/http"
	"time"

	"github.com/WHAIT666/tpc-plus/backend/internal/attemptlog"
	"github.com/WHAIT666/tpc-plus/backend/internal/devices"
	"github.com/WHAIT666/tpc-plus/backend/internal/engine/exact"
	"github.com/WHAIT666/tpc-plus/backend/internal/feedback"
	"github.com/WHAIT666/tpc-plus/backend/internal/grading"
)

// SessionLength is how many exercises a session has.
const SessionLength = 5

// maxAnswerLen matches AnswerRequest.answer.maxLength in the contract. The
// grader enforces the real input rules; this only bounds the work.
const maxAnswerLen = 256

// Messages for the child in error responses, in European Portuguese.
const (
	msgBadRequest      = "Não percebi o pedido. Atualiza a app e tenta outra vez."
	msgNoSkill         = "Este tema não existe."
	msgNoLevel         = "Este nível não existe."
	msgNoSession       = "Esta sessão já não existe. Começa uma nova."
	msgExerciseChanged = "Este exercício mudou. Começa uma nova sessão."
	msgNoRelease       = "Ainda não há uma versão nova da app."
	msgNotFound        = "Não encontrei isto."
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
	errLogger *slog.Logger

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

// WithRelease sets the app release offered by GET /v1/app/latest.
func WithRelease(r AppRelease) Option { return func(s *Server) { s.release = &r } }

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
func (s *Server) ListSkills(context.Context, ListSkillsRequestObject) (ListSkillsResponseObject, error) {
	gens := s.reg.Generators()
	skills := make(ListSkills200JSONResponse, 0, len(gens))
	for _, g := range gens {
		descriptions := g.LevelDescriptions()
		levels := make([]SkillLevel, len(descriptions))
		for i, d := range descriptions {
			levels[i] = SkillLevel{Level: i + 1, Description: d}
		}
		skills = append(skills, Skill{Id: g.SkillID(), Title: g.Title(), Levels: levels})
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

	id, err := s.newID()
	if err != nil {
		return nil, fmt.Errorf("create session: %w", err)
	}
	seed := s.newSeed()

	exercises := make([]Exercise, SessionLength)
	refs := make([]string, SessionLength)
	for i := range SessionLength {
		e, err := g.Generate(seed+uint64(i), level)
		if err != nil {
			return nil, fmt.Errorf("create session: %w", err)
		}
		exercises[i] = toExercise(e)
		refs[i] = exercises[i].Ref
	}

	err = s.log.StartSession(attemptlog.Session{
		ID: id, Device: DeviceFrom(ctx), Skill: g.SkillID(), Level: level, Refs: refs, Started: s.now(),
	})
	if err != nil {
		return nil, fmt.Errorf("create session: %w", err)
	}

	return CreateSession201JSONResponse{SessionId: id, SkillId: g.SkillID(), Level: level, Exercises: exercises}, nil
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
// attempt; the first graded answer for a position is final.
func (s *Server) SubmitAnswer(ctx context.Context, req SubmitAnswerRequestObject) (SubmitAnswerResponseObject, error) {
	badRequest := SubmitAnswer400JSONResponse{BadRequestJSONResponse(errorBody(ErrorErrorCodeBadRequest, msgBadRequest))}
	body := req.Body
	if body == nil || body.Position < 1 || body.Position > SessionLength || len(body.Answer) > maxAnswerLen {
		return badRequest, nil
	}

	device := DeviceFrom(ctx)
	sess, ok := s.log.Session(req.SessionId)
	if !ok || sess.Device != device {
		return SubmitAnswer404JSONResponse(errorBody(ErrorErrorCodeNotFound, msgNoSession)), nil
	}
	// The exercise must be the one this session showed at this position.
	if body.Position > len(sess.Refs) || body.Ref != sess.Refs[body.Position-1] {
		return badRequest, nil
	}

	ref, err := exact.ParseRef(body.Ref)
	if err != nil {
		return badRequest, nil
	}
	e, err := s.reg.Regenerate(ref)
	if errors.Is(err, exact.ErrVersionGone) {
		return SubmitAnswer410JSONResponse(errorBody(ErrorErrorCodeGone, msgExerciseChanged)), nil
	}
	if err != nil {
		return nil, fmt.Errorf("submit answer: %w", err)
	}

	// A position already graded keeps its first answer, whatever comes now.
	if prev, done := s.log.Graded(sess.ID, body.Position); done {
		return s.regrade(e, prev.Answer)
	}

	res, err := grading.Grade(body.Answer, e.Key())
	if err != nil {
		return nil, fmt.Errorf("submit answer: %w", err)
	}
	if res.Outcome == grading.OutcomeInvalidInput {
		return SubmitAnswer200JSONResponse(toResult(e, body.Answer, res)), nil
	}

	final, recorded, err := s.log.RecordAttempt(attemptlog.Event{
		Time: s.now(), Device: device, Session: sess.ID,
		Position: body.Position, Ref: body.Ref, Answer: body.Answer, Outcome: outcome(res.Outcome),
	})
	if err != nil {
		return nil, fmt.Errorf("submit answer: %w", err)
	}
	if !recorded {
		// A concurrent retry got there first.
		return s.regrade(e, final.Answer)
	}
	return SubmitAnswer200JSONResponse(toResult(e, body.Answer, res)), nil
}

// regrade answers with the result of an answer already in the log. Grading
// is deterministic, so this is exactly what the child saw the first time.
func (s *Server) regrade(e exact.Exercise, answer string) (SubmitAnswerResponseObject, error) {
	res, err := grading.Grade(answer, e.Key())
	if err != nil {
		return nil, fmt.Errorf("regrade: %w", err)
	}
	return SubmitAnswer200JSONResponse(toResult(e, answer, res)), nil
}

func toResult(e exact.Exercise, typed string, res grading.Result) AnswerResult {
	f := feedback.For(e, typed, res)
	out := AnswerResult{Outcome: AnswerResultOutcome(outcome(res.Outcome)), Message: f.Message}
	if res.Outcome != grading.OutcomeInvalidInput {
		// Never for invalid input: typing nonsense must not reveal the answer.
		out.Expected = &res.Expected
	}
	if f.Hint != "" {
		out.Hint = &f.Hint
	}
	return out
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

// ListUpcomingTests arrives with the test calendar in M2 step 8; until then
// there are none.
func (s *Server) ListUpcomingTests(context.Context, ListUpcomingTestsRequestObject) (ListUpcomingTestsResponseObject, error) {
	return ListUpcomingTests200JSONResponse{}, nil
}

// GetLatestApp returns the configured release, if any.
func (s *Server) GetLatestApp(context.Context, GetLatestAppRequestObject) (GetLatestAppResponseObject, error) {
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
