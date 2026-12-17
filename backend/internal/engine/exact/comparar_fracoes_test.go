package exact_test

import (
	"fmt"
	"testing"

	"github.com/WHAIT666/tpc-plus/backend/internal/engine/exact"
)

// The oracle compares by cross-multiplying the numbers of the prompt.
func TestCompareFractions(t *testing.T) {
	for level := 1; level <= 3; level++ {
		signs := map[string]int{}
		named := 0
		forEachSeed(t, exact.SkillCompareFractions, level, func(e exact.Exercise) {
			var a, b, c, d int64 = 0, 0, 1, 1
			format, want := "Completa com <, > ou =: %d/%d ? %d/%d", 4
			if level == 1 {
				format, want = "Completa com <, > ou =: %d/%d ? 1", 2
			}
			n, _ := fmt.Sscanf(e.Prompt, format, []any{&a, &b, &c, &d}[:want]...)
			if n != want {
				t.Fatalf("seed %d: prompt %q", e.Seed, e.Prompt)
			}
			right := "="
			if a*d < c*b {
				right = "<"
			} else if a*d > c*b {
				right = ">"
			}
			signs[right]++

			if len(e.Options) != 3 {
				t.Fatalf("%q: options %+v", e.Prompt, e.Options)
			}
			for i, o := range e.Options {
				if o.Text != []string{"<", ">", "="}[i] || o.Correct != (o.Text == right) {
					t.Fatalf("%q is %s, options %+v", e.Prompt, right, e.Options)
				}
				if o.Correct && o.Misconception != "" {
					t.Fatalf("%q: the right sign is called a mistake", e.Prompt)
				}
				// Named only when that sign really points to bigger numbers.
				if o.Misconception == exact.MisconceptionBiggerNumbers {
					named++
					left, right := a >= c && b > d, c >= a && d > b
					if o.Text == ">" && !left || o.Text == "<" && !right || o.Text == "=" {
						t.Fatalf("%q: %s is not the bigger numbers", e.Prompt, o.Text)
					}
				}
			}

			switch big, small := max(b, d), min(b, d); level {
			case 1:
				assertInRange(t, e, "denominator", b, 2, 12)
				assertInRange(t, e, "numerator", a, 1, 2*b)
			case 2:
				if big%small != 0 || big > 12 || big == small || a >= b || c >= d {
					t.Fatalf("%q is not level 2", e.Prompt)
				}
			case 3:
				common := b / oracleGCD(b, d) * d
				if big%small == 0 || big > 10 || common > 30 || oracleGCD(a, b) != 1 || oracleGCD(c, d) != 1 || a >= b || c >= d {
					t.Fatalf("%q is not level 3", e.Prompt)
				}
			}
		})
		t.Logf("level %d: %v, %d with the mistake named", level, signs, named)
		if signs["<"] < propertySeeds/4 || signs[">"] < propertySeeds/4 {
			t.Errorf("level %d: signs are not balanced: %v", level, signs)
		}
		if level < 3 && (signs["="] < propertySeeds/10 || signs["="] > propertySeeds/3) {
			t.Errorf("level %d: %d equal fractions", level, signs["="])
		}
		if level > 1 && named == 0 {
			t.Errorf("level %d never names the mistake", level)
		}
	}
}
