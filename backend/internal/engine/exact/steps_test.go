package exact_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/WHAIT666/tpc-plus/backend/internal/engine/exact"
	"github.com/WHAIT666/tpc-plus/backend/internal/grading"
)

// Every exercise explains itself: a few short steps, with no formatting
// mistakes, ending with the right answer. A wrong answer shows them to her
// on the tablet, so they must be right for every seed, not just the ones a
// person read.
func TestStepsEndWithTheAnswer(t *testing.T) {
	reg, err := exact.Default()
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range reg.Generators() {
		for level := 1; level <= g.Levels(); level++ {
			for seed := uint64(0); seed < 1000; seed++ {
				e, err := g.Generate(seed, level)
				if err != nil {
					t.Fatal(err)
				}
				if n := len(e.Steps); n < 2 || n > 5 {
					t.Fatalf("%s L%d seed %d: %d steps, want 2–5: %q", g.SkillID(), level, seed, n, e.Steps)
				}
				for _, s := range e.Steps {
					if strings.Contains(s, "%!") || utf8.RuneCountInString(s) > 110 {
						t.Fatalf("%s L%d seed %d: bad step %q", g.SkillID(), level, seed, s)
					}
				}
				want := answerText(e)
				last := e.Steps[len(e.Steps)-1]
				if !endsWithNumber(last, want) {
					t.Fatalf("%s L%d seed %d: last step %q does not end with the answer %s", g.SkillID(), level, seed, last, want)
				}
			}
		}
	}
}

// answerText is the answer as the steps write it: the correct option's
// text, a whole number, n/d, or a decimal with a comma.
func answerText(e exact.Exercise) string {
	if e.Kind == grading.KindChoice {
		for _, o := range e.Options {
			if o.Correct {
				return o.Text
			}
		}
	}
	if e.Kind == grading.KindDecimal {
		s, err := grading.Format(e.Answer, e.Kind)
		if err != nil {
			return err.Error()
		}
		return s
	}
	return e.Answer.RatString()
}

// endsWithNumber reports whether s ends with want followed only by a full
// stop, and not as the tail of a longer number (24 must not match 124).
func endsWithNumber(s, want string) bool {
	s = strings.TrimSuffix(s, ".")
	if !strings.HasSuffix(s, want) {
		return false
	}
	before := strings.TrimSuffix(s, want)
	return before == "" || !strings.ContainsAny(before[len(before)-1:], "0123456789/")
}

// The quantity steps use the method taught in 5th grade: divide by the
// denominator, then multiply by the numerator, then subtract for "what is
// left".
func TestQuantityStepsTeachTheMethod(t *testing.T) {
	reg, _ := exact.Default()
	g, _ := reg.Generator(exact.SkillFractionOfQuantity)
	e, err := g.Generate(602985228, 3) // "comprou 40 rebuçados e comeu 3/5"
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"Divide 40 por 5: 40 ÷ 5 = 8. Isso é 1/5 de 40.",
		"Multiplica pelo numerador: 8 × 3 = 24.",
		"Por isso, 3/5 de 40 é 24.",
	}
	if strings.Join(e.Steps, "|") != strings.Join(want, "|") {
		t.Errorf("steps = %q\nwant %q", e.Steps, want)
	}
}
