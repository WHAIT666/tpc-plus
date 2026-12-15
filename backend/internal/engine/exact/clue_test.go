package exact_test

import (
	"math/big"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/WHAIT666/tpc-plus/backend/internal/engine/exact"
	"github.com/WHAIT666/tpc-plus/backend/internal/grading"
)

var number = regexp.MustCompile(`\d+`)

// A clue comes after the first miss, so it must not do the exercise for her. It states no equality and no number that is not already in the
// prompt: neither the answer nor an intermediate result can slip in.
func TestCluesRevealNothingNew(t *testing.T) {
	reg, err := exact.Default()
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range reg.Generators() {
		for level := 1; level <= g.Levels(); level++ {
			forEachSeed(t, g.SkillID(), level, func(e exact.Exercise) {
				if e.Clue == "" || strings.Contains(e.Clue, "%!") || utf8.RuneCountInString(e.Clue) > 130 {
					t.Fatalf("%s: bad clue %q", e.Ref(), e.Clue)
				}
				if strings.Contains(e.Clue, "=") {
					t.Fatalf("%s: clue %q works something out", e.Ref(), e.Clue)
				}
				prompt := number.FindAllString(e.Prompt, -1)
				for _, n := range number.FindAllString(e.Clue, -1) {
					if !slices.Contains(prompt, n) {
						t.Fatalf("%s: clue %q has %s, which is not in the prompt %q", e.Ref(), e.Clue, n, e.Prompt)
					}
				}
			})
		}
	}
}

// The guide works everything out except the last operation. It asks a
// question and never states the result: not as a fraction, simplified or
// not, and not after an "=" or a "fica".
func TestGuidesStopBeforeTheAnswer(t *testing.T) {
	reg, err := exact.Default()
	if err != nil {
		t.Fatal(err)
	}
	fraction := regexp.MustCompile(`\d+/\d+`)
	term := regexp.MustCompile(`\d+(?:/\d+)?`)
	result := regexp.MustCompile(`(?:=|fica|dá) (\d+)(?:[.,;?]|$)`)
	for _, g := range reg.Generators() {
		for level := 1; level <= g.Levels(); level++ {
			forEachSeed(t, g.SkillID(), level, func(e exact.Exercise) {
				all := strings.Join(e.Guide, " ")
				if len(e.Guide) < 2 || len(e.Guide) > 4 || !strings.Contains(all, "?") || strings.Contains(all, "%!") {
					t.Fatalf("%s: bad guide %q", e.Ref(), e.Guide)
				}
				for _, s := range e.Guide {
					if utf8.RuneCountInString(s) > 110 {
						t.Fatalf("%s: long step %q", e.Ref(), s)
					}
				}
				// For a whole-number answer, not even an intermediate result
				// may equal it: 2/3 of 39 leaves 13, which is also one part.
				if e.Kind == grading.KindInteger {
					prompt := number.FindAllString(e.Prompt, -1)
					for _, n := range number.FindAllString(all, -1) {
						if n == e.Answer.RatString() && !slices.Contains(prompt, n) {
							t.Fatalf("%s: %q has its answer %s in the guide %q", e.Ref(), e.Prompt, n, e.Guide)
						}
					}
				}
				texts := slices.Clone(e.Guide)
				for _, b := range slices.Concat(e.ClueBars, e.GuideBars) {
					if b.Crossed > 0 {
						t.Fatalf("%s: bar %+v shows the result", e.Ref(), b)
					}
					texts = append(texts, b.Label)
				}
				for _, s := range texts {
					for _, f := range fraction.FindAllString(s, -1) {
						// Rewriting a fraction of the prompt is the point of the
						// guide, even when it happens to equal the result.
						if gradesRight(t, e, f) && !slices.ContainsFunc(term.FindAllString(e.Prompt, -1), func(p string) bool { return sameValue(p, f) }) {
							t.Fatalf("%s: %q gives %s away in %q", e.Ref(), e.Prompt, f, s)
						}
					}
					for _, m := range result.FindAllStringSubmatch(s, -1) {
						if e.Kind == grading.KindInteger && gradesRight(t, e, m[1]) && !strings.Contains(e.Prompt, m[1]) {
							t.Fatalf("%s: %q gives %s away in %q", e.Ref(), e.Prompt, m[1], s)
						}
					}
				}
			})
		}
	}
}

func sameValue(a, b string) bool {
	x, okX := new(big.Rat).SetString(a)
	y, okY := new(big.Rat).SetString(b)
	return okX && okY && x.Cmp(y) == 0
}

func gradesRight(t *testing.T, e exact.Exercise, typed string) bool {
	t.Helper()
	if e.Kind == grading.KindChoice {
		return slices.ContainsFunc(e.Options, func(o exact.Option) bool { return o.Correct && o.Text == typed })
	}
	res, err := grading.Grade(typed, e.Key())
	if err != nil {
		t.Fatal(err)
	}
	return res.Outcome == grading.OutcomeCorrect
}
