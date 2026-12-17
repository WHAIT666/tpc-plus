// Package exact generates maths exercises whose answers are computed, not
// guessed: mode A of TPC+. Every generator is deterministic, so a skill ID,
// generator version, seed and level reproduce an exercise exactly.
package exact

import (
	"errors"
	"math/big"
	"math/rand/v2"

	"github.com/WHAIT666/tpc-plus/backend/internal/grading"
)

// ErrUnknownLevel is returned by Generate for a level the skill does not
// have.
var ErrUnknownLevel = errors.New("unknown level")

// Exercise is one generated exercise with its answer key.
type Exercise struct {
	SkillID string `json:"skill_id"`
	Version int    `json:"version"`
	Seed    uint64 `json:"seed"`
	Level   int    `json:"level"`

	// Prompt is shown to the child, in European Portuguese.
	Prompt string `json:"prompt"`

	Kind grading.Kind `json:"kind"`

	// Answer is the canonical answer for every kind except KindChoice.
	Answer             *big.Rat `json:"answer,omitempty"`
	RequireIrreducible bool     `json:"require_irreducible,omitempty"`

	// Options are the choices of a KindChoice exercise, in display order.
	// Exactly one is correct.
	Options []Option `json:"options,omitempty"`

	// Steps solve the exercise with its own numbers, one short sentence
	// each, ending with the answer. Feedback shows them after a wrong or
	// almost-right answer, so a mistake teaches the method instead of only
	// revealing the result. They explain; they never change the exercise,
	// so adding or rewording them does not need a version bump.
	Steps []string `json:"steps,omitempty"`

	// Clue says how to start, shown after a first wrong answer (ADR-026).
	// It must never give the result away, not even an
	// intermediate one: it holds no "=" and no number that is not already
	// in the prompt. Like Steps, rewording it needs no version bump.
	Clue string `json:"clue,omitempty"`

	// Guide goes further than Clue, for the second wrong answer: it works
	// out everything except the last operation, which it leaves as a
	// question. It never states the answer.
	Guide []string `json:"guide,omitempty"`

	// Talk solves the exercise as a conversation (ADR-027): one small
	// question at a time, each answered by her. Their answers lead to
	// Answer: the last one is it, or the last two are its terms. Choices
	// have none.
	Talk []Question `json:"talk,omitempty"`

	// Mistakes are the wrong answers that known misconceptions lead to, so
	// feedback on a typed answer can name the mistake, as it does for the
	// options of a choice. None of them equals Answer.
	Mistakes []Mistake `json:"mistakes,omitempty"`

	// ClueBars, GuideBars and StepBars draw what Clue, Guide and Steps say.
	// Only StepBars show the result. Like Steps, they explain the exercise
	// and never change it.
	ClueBars  []Bar `json:"clue_bars,omitempty"`
	GuideBars []Bar `json:"guide_bars,omitempty"`
	StepBars  []Bar `json:"step_bars,omitempty"`
}

// Mistake is a wrong typed answer and the misconception it comes from.
type Mistake struct {
	Answer        *big.Rat      `json:"answer"`
	Misconception Misconception `json:"misconception"`
}

// Bar is a fraction drawn as a bar cut into equal parts. The first Filled
// parts are coloured, and the last Crossed of those are taken away.
type Bar struct {
	Label   string `json:"label"`
	Parts   int    `json:"parts"`
	Filled  int    `json:"filled"`
	Crossed int    `json:"crossed,omitempty"`
}

// Option is one choice of a KindChoice exercise.
type Option struct {
	Text    string `json:"text"`
	Correct bool   `json:"correct,omitempty"`

	// Misconception names the mistake that leads a child to this wrong
	// option, so feedback can explain it. Empty for the correct option.
	Misconception Misconception `json:"misconception,omitempty"`
}

// Misconception is a known reasoning mistake that a distractor is built
// from. Distractors come from real mistakes, never random numbers.
type Misconception string

const (
	// MisconceptionAddSame adds the same number to both terms: 3/5 → 5/7.
	MisconceptionAddSame Misconception = "add_same_to_both_terms"

	// MisconceptionOneTerm multiplies only one term: 3/5 → 6/5 or 3/10.
	MisconceptionOneTerm Misconception = "multiply_one_term"

	// MisconceptionSwap swaps numerator and denominator: 3/5 → 5/3.
	MisconceptionSwap Misconception = "swap_terms"

	// MisconceptionAddDenominators adds the denominators too: 1/4 + 3/8 → 4/12.
	MisconceptionAddDenominators Misconception = "add_denominators"

	// MisconceptionSubtractDenominators subtracts them: 5/8 − 1/4 → 4/4.
	MisconceptionSubtractDenominators Misconception = "subtract_denominators"

	// MisconceptionMultiplierOnly answers with the multiplier instead of
	// the numerator: 3/4 = ?/20 → 5.
	MisconceptionMultiplierOnly Misconception = "multiplier_only"

	// MisconceptionBiggerNumbers compares the numbers and not the
	// fractions: 2/5 > 1/2, because 2 and 5 are bigger than 1 and 2.
	MisconceptionBiggerNumbers Misconception = "bigger_numbers"

	// MisconceptionKeptTheRest rounds the right digit and keeps what
	// follows: 3,357 to the tenths → 3,457.
	MisconceptionKeptTheRest Misconception = "kept_the_rest"

	// MisconceptionOnlyCut cuts without rounding up: 3,357 → 3,3.
	MisconceptionOnlyCut Misconception = "only_cut"

	// MisconceptionRoundedUp rounds up when it should not: 3,327 → 3,4.
	MisconceptionRoundedUp Misconception = "rounded_up"

	// MisconceptionDigitOnly answers with the digit alone: 3,357 → 4.
	MisconceptionDigitOnly Misconception = "digit_only"
)

// Key returns the answer key the grader checks the child's answer against.
// A choice exercise without exactly one correct option gives a key the
// grader rejects with grading.ErrInvalidKey.
func (e Exercise) Key() grading.Key {
	k := grading.Key{
		Kind:               e.Kind,
		Value:              e.Answer,
		RequireIrreducible: e.RequireIrreducible,
	}
	if e.Kind != grading.KindChoice {
		return k
	}

	k.Choice = -1
	correct := 0
	for i, o := range e.Options {
		k.Options = append(k.Options, o.Text)
		if o.Correct {
			k.Choice = i
			correct++
		}
	}
	if correct != 1 {
		k.Choice = -1
	}
	return k
}

// Generator produces the exercises of one skill.
type Generator interface {
	// SkillID is the catalogue ID, e.g. "mat.fracoes_equivalentes".
	SkillID() string

	// Title names the skill for the child, in European Portuguese.
	Title() string

	// LevelDescriptions describe each level for the child, from level 1;
	// there is one per level.
	LevelDescriptions() []string

	// Version is bumped whenever the exercise for some seed and level
	// changes, so stored attempts can still be reproduced.
	Version() int

	// Levels is the number of levels; levels are numbered from 1.
	Levels() int

	// Generate returns the exercise for seed and level. The same version,
	// seed and level give the same exercise on any machine.
	Generate(seed uint64, level int) (Exercise, error)
}

// newRand returns the random source for one exercise. It is always an
// explicitly seeded PCG, never the global functions of math/rand/v2, whose
// seed is random. Mixing in the level makes the same seed give unrelated
// exercises at different levels.
//
// Go does not promise that every helper of rand.Rand returns the same
// values forever; the golden tests catch it if a Go upgrade changes them.
func newRand(seed uint64, level int) *rand.Rand {
	return rand.New(rand.NewPCG(seed, uint64(level)))
}

// between returns a uniform integer in [lo, hi].
func between(r *rand.Rand, lo, hi int) int {
	return lo + r.IntN(hi-lo+1)
}

// pick returns a uniform element of xs, which must not be empty.
func pick[T any](r *rand.Rand, xs []T) T {
	return xs[r.IntN(len(xs))]
}

// coprimes returns the numerators 1..den-1 that make an irreducible
// fraction with den, in increasing order.
func coprimes(den int) []int {
	var out []int
	for n := 1; n < den; n++ {
		if gcd(n, den) == 1 {
			out = append(out, n)
		}
	}
	return out
}

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}
