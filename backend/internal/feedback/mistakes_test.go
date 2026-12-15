package feedback

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WHAIT666/tpc-plus/backend/internal/engine/exact"
)

// subtraction returns the first subtraction of a level and its terms.
func subtraction(t *testing.T, level int) (e exact.Exercise, a, b, c, d int) {
	t.Helper()
	for seed := uint64(1); seed < 100; seed++ {
		e = generate(t, exact.SkillAddSubtractFractions, level, seed)
		if n, _ := fmt.Sscanf(e.Prompt, "Calcula: %d/%d − %d/%d", &a, &b, &c, &d); n == 4 && b >= d {
			return e, a, b, c, d
		}
	}
	t.Fatal("no subtraction found")
	return
}

// Subtracting the denominators too is named as such, with a drawing, both
// before the second try and next to the solution.
func TestSubtractingTheDenominatorsIsExplained(t *testing.T) {
	want := MisconceptionHint(exact.MisconceptionSubtractDenominators)

	e, a, b, c, d := subtraction(t, 2)
	typed := fmt.Sprintf("%d/%d", max(a-c, c-a), b-d)
	first := FirstMiss(e, typed, grade(t, e, typed))
	if first.Hint != want+" "+e.Clue || len(first.Bars) != 2 {
		t.Errorf("%s → %s: FirstMiss = %+v", e.Prompt, typed, first)
	}
	if last := For(e, typed, grade(t, e, typed)); last.Hint != want || len(last.Bars) != 2 {
		t.Errorf("%s → %s: For = %+v", e.Prompt, typed, last)
	}

	// Any other wrong answer gets the general clue.
	if got := FirstMiss(e, "99/100", grade(t, e, "99/100")); got.Hint != e.Clue {
		t.Errorf("hint = %q, want the clue", got.Hint)
	}

	// With equal denominators the mistake ends in n/0.
	e, a, _, c, _ = subtraction(t, 1)
	typed = fmt.Sprintf("%d/0", a-c)
	if got := FirstMiss(e, typed, grade(t, e, typed)); got.Hint == "" {
		t.Errorf("%q: %+v", typed, got)
	}
	if got := For(e, typed, grade(t, e, typed)); !strings.Contains(got.Message, "não se subtraem") {
		t.Errorf("%s → %s: %q", e.Prompt, typed, got.Message)
	}
}

func TestAnsweringWithTheMultiplierIsExplained(t *testing.T) {
	for seed := uint64(1); seed < 100; seed++ {
		e := generate(t, exact.SkillEquivalentFractions, 1, seed)
		if len(e.Mistakes) == 0 {
			continue
		}
		typed := e.Mistakes[0].Answer.RatString()
		if got := FirstMiss(e, typed, grade(t, e, typed)); got.Hint != MisconceptionHint(exact.MisconceptionMultiplierOnly) {
			t.Errorf("%s → %s: hint %q", e.Prompt, typed, got.Hint)
		}
		return
	}
	t.Fatal("no exercise with this mistake")
}
