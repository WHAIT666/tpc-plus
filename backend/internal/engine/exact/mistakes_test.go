package exact_test

import (
	"fmt"
	"math/big"
	"testing"

	"github.com/WHAIT666/tpc-plus/backend/internal/engine/exact"
)

// Calling a right answer a mistake would be worse than any missing hint.
func TestMistakesAreWrongAnswers(t *testing.T) {
	reg, err := exact.Default()
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range reg.Generators() {
		for level := 1; level <= g.Levels(); level++ {
			forEachSeed(t, g.SkillID(), level, func(e exact.Exercise) {
				for _, m := range e.Mistakes {
					if m.Misconception == "" || m.Answer.Cmp(e.Answer) == 0 {
						t.Fatalf("%s: %q has the mistake %+v", e.Ref(), e.Prompt, m)
					}
				}
			})
		}
	}
}

// The drawings are recomputed from the prompt: the clue draws the two
// fractions as written, the solution ends in what is left of the first.
func TestSubtractionBars(t *testing.T) {
	for level := 1; level <= 2; level++ {
		seen := 0
		forEachSeed(t, exact.SkillAddSubtractFractions, level, func(e exact.Exercise) {
			var a, b, c, d int
			if n, _ := fmt.Sscanf(e.Prompt, "Calcula: %d/%d − %d/%d", &a, &b, &c, &d); n != 4 {
				if len(e.ClueBars)+len(e.StepBars) > 0 {
					t.Fatalf("%q is not a subtraction but has bars", e.Prompt)
				}
				return
			}
			seen++
			want := []exact.Bar{
				{Label: fmt.Sprintf("%d/%d", a, b), Parts: b, Filled: a},
				{Label: fmt.Sprintf("%d/%d", c, d), Parts: d, Filled: c},
			}
			if len(e.ClueBars) != 2 || e.ClueBars[0] != want[0] || e.ClueBars[1] != want[1] {
				t.Fatalf("%q: clue bars %+v", e.Prompt, e.ClueBars)
			}

			if len(e.StepBars) != level { // level 2 also draws the rewritten fraction
				t.Fatalf("%q: step bars %+v", e.Prompt, e.StepBars)
			}
			last := e.StepBars[len(e.StepBars)-1]
			left := big.NewRat(int64(last.Filled-last.Crossed), int64(last.Parts))
			if left.Cmp(e.Answer) != 0 || last.Parts != max(b, d) || last.Filled > last.Parts || last.Crossed < 1 {
				t.Fatalf("%q: solution bar %+v does not leave %v", e.Prompt, last, e.Answer)
			}
		})
		if seen < propertySeeds/4 {
			t.Errorf("level %d: only %d subtractions", level, seen)
		}
	}
}
