// Package tutor answers her own questions about an exercise with a language
// model (ADR-029). It is an extra: it can be off, out of budget or broken,
// and everything else works the same.
//
// Three things do not depend on the model behaving well: it is never sent
// anything that says who she is, no reply that contains the answer is shown,
// and the month's spending never passes the limit.
package tutor

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/WHAIT666/tpc-plus/backend/internal/engine/exact"
)

var (
	// ErrUnavailable is returned when the tutor is off, has no key or has
	// no budget left this month.
	ErrUnavailable = errors.New("tutor unavailable")

	// ErrTooMany is returned when a device asked enough for one day.
	ErrTooMany = errors.New("too many questions today")

	// ErrBadQuestion is returned for an empty or very long question.
	ErrBadQuestion = errors.New("bad question")
)

const (
	// MaxQuestion is the longest question, in characters.
	MaxQuestion = 300

	// perDay is how many questions a device can ask in a day. She will not
	// get there; a stuck key or a lost tablet might.
	perDay = 40

	// remembered is how many earlier questions about the same exercise the
	// model sees, so "e depois?" makes sense.
	remembered = 4

	// maxOutput bounds one reply, thinking included, and so its cost.
	maxOutput = 2000
)

// Turn is one question and the reply she got.
type Turn struct{ Question, Reply string }

// Prompt is what the model is sent: nothing in it says who is asking.
type Prompt struct {
	System string
	Turns  []Turn // oldest first
	Ask    string
}

// Reply is what came back, and what it used.
type Reply struct {
	Text    string
	Refused bool
	Usage   Usage
}

// Usage is the tokens of one or more calls.
type Usage struct {
	Input  int64 `json:"input"`
	Output int64 `json:"output"`
}

func (u *Usage) add(v Usage) { u.Input += v.Input; u.Output += v.Output }

// Model is a language model. Claude is the real one.
type Model interface {
	Reply(ctx context.Context, key, model string, maxTokens int64, p Prompt) (Reply, error)
}

// Tutor answers questions within its settings and budget.
type Tutor struct {
	store   *Store
	model   Model
	speaker Speaker
	now     func() time.Time
	loc     *time.Location

	// One question at a time: there is one child, and it keeps the budget
	// exact without reservations between requests.
	mu sync.Mutex
}

// New returns a Tutor that keeps its settings and log in store. speaker may
// be nil: then replies can only be read. loc decides what a day and a month
// are.
func New(store *Store, model Model, speaker Speaker, now func() time.Time, loc *time.Location) *Tutor {
	return &Tutor{store: store, model: model, speaker: speaker, now: now, loc: loc}
}

// Available reports whether a question would be answered now.
func (t *Tutor) Available() bool {
	if t == nil {
		return false
	}
	s, err := t.store.Settings()
	if err != nil || !s.On || t.store.Key() == "" {
		return false
	}
	spent, err := t.store.Spent(t.now().In(t.loc))
	return err == nil && spent+worst(s.Model) <= s.MonthlyUSD
}

// Question is what she asks, and about what.
type Question struct {
	Device   string
	Session  string
	Position int
	Exercise exact.Exercise
	// Tried are her answers to the exercise so far.
	Tried []string
	Text  string
}

// Said is a reply.
type Said struct {
	Text string
	// Clip names the reading of Text for [Tutor.Speak]. It is empty when
	// the reply can only be read.
	Clip string
}

// Answer returns the reply to show her. It never contains the answer of the
// exercise: a reply that does is asked for again once, and after that she
// gets the exercise's own clue.
func (t *Tutor) Answer(ctx context.Context, q Question) (Said, error) {
	text := strings.Join(strings.Fields(q.Text), " ")
	if text == "" || utf8.RuneCountInString(text) > MaxQuestion {
		return Said{}, ErrBadQuestion
	}
	if t == nil {
		return Said{}, ErrUnavailable
	}

	t.mu.Lock()
	defer t.mu.Unlock()
	if !t.Available() {
		return Said{}, ErrUnavailable
	}
	s, err := t.store.Settings()
	if err != nil {
		return Said{}, err
	}
	now := t.now().In(t.loc)
	log, err := t.store.Entries()
	if err != nil {
		return Said{}, err
	}
	today, turns := 0, []Turn(nil)
	for _, e := range log {
		if e.Device == q.Device && sameDay(e.Time.In(t.loc), now) {
			today++
		}
		if e.Session == q.Session && e.Position == q.Position && e.Reply != "" {
			turns = append(turns, Turn{e.Question, e.Reply})
		}
	}
	if today >= perDay {
		return Said{}, ErrTooMany
	}
	if len(turns) > remembered {
		turns = turns[len(turns)-remembered:]
	}

	// Written down at the highest it can cost before the call, so a crash
	// in the middle can only make the month look more expensive.
	entry := Entry{
		ID: newID(), Time: t.now().UTC(), Device: q.Device, Session: q.Session, Position: q.Position,
		Ref: q.Exercise.Ref().String(), Question: text, Model: s.Model, USD: worst(s.Model), Result: "started",
	}
	if err := t.store.Append(entry); err != nil {
		return Said{}, err
	}

	prompt := Prompt{System: system(q.Exercise, q.Tried), Turns: turns, Ask: hidePersonal(text)}
	var usage Usage
	entry.Result = "ok"
	reply, callErr := t.model.Reply(ctx, t.store.Key(), s.Model, maxOutput, prompt)
	usage.add(reply.Usage)
	said := clean(reply.Text)
	if callErr == nil && !reply.Refused && Reveals(q.Exercise, said) {
		entry.Result = "ok on the second try"
		prompt.System += "\n\nATENÇÃO: a tua última tentativa dizia a resposta ou o resultado da última conta. Não a escrevas, nem em algarismos nem por extenso."
		reply, callErr = t.model.Reply(ctx, t.store.Key(), s.Model, maxOutput, prompt)
		usage.add(reply.Usage)
		said = clean(reply.Text)
	}
	switch {
	case callErr != nil:
		entry.Result = "error"
	case reply.Refused:
		entry.Result, said = "refused", replyRefused
	case said == "":
		entry.Result, said = "empty", replyClue+q.Exercise.Clue
	case Reveals(q.Exercise, said):
		entry.Result, said = "held back", replyClue+q.Exercise.Clue
	}

	entry.Usage = usage
	if usage != (Usage{}) || callErr == nil {
		entry.USD = cost(s.Model, usage)
	}
	if callErr == nil {
		entry.Reply = said
	}
	if err := t.store.Append(entry); err != nil {
		return Said{}, err
	}
	if _, err := t.Forget(); err != nil {
		return Said{}, err
	}
	if callErr != nil {
		return Said{}, fmt.Errorf("tutor: %w", callErr)
	}
	out := Said{Text: said}
	if t.canSpeak(said) {
		out.Clip = entry.ID
	}
	return out, nil
}

// keepWords is how long the words of a question stay in the log, for the
// adults who look after her. After that only its cost is kept.
const keepWords = 30 * 24 * time.Hour

// Forget erases the words of old questions. It runs when the server starts
// and after every question.
func (t *Tutor) Forget() (int, error) { return t.store.Forget(t.now().Add(-keepWords)) }

const (
	replyClue    = "Vamos por partes. "
	replyRefused = "A isso não te consigo responder. Fala com um adulto de quem gostes: ele ajuda-te."
)

// price is in US dollars per million tokens.
type price struct{ in, out float64 }

// prices are the models the tutor can use. Checked 2026-12-16.
var prices = map[string]price{
	"claude-opus-5-5":   {4, 20},
	"claude-sonnet-5-5": {2, 10},
	"claude-haiku-5-5":  {0.10, 0.50},
}

func cost(model string, u Usage) float64 {
	p := prices[model]
	return (float64(u.Input)*p.in + float64(u.Output)*p.out) / 1e6
}

// worst is the most one question can cost: two calls with a prompt far
// longer than any the tutor writes, and the longest replies.
func worst(model string) float64 {
	return cost(model, Usage{Input: 2 * 6000, Output: 2 * maxOutput})
}

func sameDay(a, b time.Time) bool {
	return a.Format(time.DateOnly) == b.Format(time.DateOnly)
}

func newID() string {
	var b [8]byte
	_, _ = rand.Read(b[:]) // never fails (crypto/rand)
	return hex.EncodeToString(b[:])
}
