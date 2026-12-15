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

// miss is the feedback for her nth wrong answer, with a fixed example.
func miss(t *testing.T, e exact.Exercise, typed string, n int) Feedback {
	t.Helper()
	f, err := Miss(e, typed, grade(t, e, typed), n, func() (exact.Exercise, error) {
		return exact.Exercise{Prompt: "Exemplo", Steps: []string{"a", "b"}}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// Each miss explains in another way, and from the third on by example.
func TestEachMissExplainsInAnotherWay(t *testing.T) {
	e, _, _, _, _ := subtraction(t, 2)
	if f := miss(t, e, "99/100", 1); f.Hint != e.Clue || f.Steps != nil || len(f.Bars) != 2 {
		t.Errorf("1st miss: %+v", f)
	}
	if f := miss(t, e, "99/100", 2); f.Hint != "" || len(f.Steps) != len(e.Guide) || len(f.Bars) != 2 {
		t.Errorf("2nd miss: %+v", f)
	}
	for n := 3; n < 6; n++ {
		if f := miss(t, e, "99/100", n); f.Hint != "Exemplo" || len(f.Steps) != 2 {
			t.Errorf("miss %d: %+v", n, f)
		}
	}
}

// Subtracting the denominators too is named as such, with a drawing.
func TestSubtractingTheDenominatorsIsExplained(t *testing.T) {
	want := MisconceptionHint(exact.MisconceptionSubtractDenominators)

	e, a, b, c, d := subtraction(t, 2)
	typed := fmt.Sprintf("%d/%d", max(a-c, c-a), b-d)
	first := miss(t, e, typed, 1)
	if first.Hint != want+" "+e.Clue || len(first.Bars) != 2 {
		t.Errorf("%s → %s: first miss = %+v", e.Prompt, typed, first)
	}
	if last := For(e, typed, grade(t, e, typed)); last.Hint != want {
		t.Errorf("%s → %s: For = %+v", e.Prompt, typed, last)
	}

	// Any other wrong answer gets the general clue.
	if got := miss(t, e, "99/100", 1); got.Hint != e.Clue {
		t.Errorf("hint = %q, want the clue", got.Hint)
	}

	// With equal denominators the mistake ends in n/0.
	e, a, _, c, _ = subtraction(t, 1)
	typed = fmt.Sprintf("%d/0", a-c)
	if got := miss(t, e, typed, 1); got.Hint == "" {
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
		if got := miss(t, e, typed, 1); got.Hint != MisconceptionHint(exact.MisconceptionMultiplierOnly) {
			t.Errorf("%s → %s: hint %q", e.Prompt, typed, got.Hint)
		}
		return
	}
	t.Fatal("no exercise with this mistake")
}
