package exact_test

import (
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/WHAIT666/tpc-plus/backend/internal/engine/exact"
)

var number = regexp.MustCompile(`\d+`)

// A clue is shown before the second try, so it must not do the exercise for
// her. It states no equality and no number that is not already in the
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
