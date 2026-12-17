package exact_test

import (
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/WHAIT666/tpc-plus/backend/internal/engine/exact"
)

var roundPrompt = regexp.MustCompile(`^Arredonda (\d+),(\d+) às (unidades|décimas|centésimas)\.$`)

// The oracle rounds the digits of the prompt by adding half a place and
// dividing, which is not how the generator builds them.
func TestRound(t *testing.T) {
	for level, name := range []string{"unidades", "décimas", "centésimas"} {
		level++
		up, next := 0, map[int64]bool{}
		forEachSeed(t, exact.SkillRound, level, func(e exact.Exercise) {
			m := roundPrompt.FindStringSubmatch(e.Prompt)
			if m == nil || m[3] != name {
				t.Fatalf("seed %d: prompt %q", e.Seed, e.Prompt)
			}
			keep, cut := level-1, len(m[2])-(level-1)
			if cut < 1 || cut > 3 || strings.HasSuffix(m[2], "0") || len(m[1]) > 1 && m[1][0] == '0' {
				t.Fatalf("seed %d: prompt %q", e.Seed, e.Prompt)
			}
			n, err := strconv.ParseInt(m[1]+m[2], 10, 64)
			if err != nil {
				t.Fatal(err)
			}
			place, unit := int64(1), int64(1)
			for range cut {
				place *= 10
			}
			for range keep {
				unit *= 10
			}
			want := (n + place/2) / place
			if e.Answer.Cmp(big.NewRat(want, unit)) != 0 {
				t.Fatalf("%q is %v, oracle says %d/%d", e.Prompt, e.Answer, want, unit)
			}
			if keep > 0 && want%10 == 0 {
				t.Fatalf("%q carries to the next place", e.Prompt)
			}
			if want > n/place {
				up++
			}
			next[int64(m[2][keep]-'0')] = true

			// What she wrote on paper: the right digit, and the rest kept.
			kept := big.NewRat(want*place+n%place, unit*place)
			if e.Mistakes[0].Misconception != exact.MisconceptionKeptTheRest || e.Mistakes[0].Answer.Cmp(kept) != 0 {
				t.Fatalf("%q: first mistake %+v, want %v", e.Prompt, e.Mistakes[0], kept)
			}
		})
		assertCovers(t, "next digit", next, 1, 9)
		if up < propertySeeds/3 || up > propertySeeds*2/3 {
			t.Errorf("level %d: %d of %d round up", level, up, propertySeeds)
		}
	}
}
