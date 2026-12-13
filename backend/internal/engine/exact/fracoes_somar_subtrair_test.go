package exact_test

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/WHAIT666/tpc-plus/backend/internal/engine/exact"
	"github.com/WHAIT666/tpc-plus/backend/internal/grading"
)

var sumTemplate = regexp.MustCompile(`^Calcula: (\d+)/(\d+) (?:\+|−) (\d+)/(\d+)$`)

// sumCase is one add/subtract exercise read back from its prompt.
type sumCase struct {
	a, b, c, d int64 // a/b op c/d
	minus      bool
}

// checkSum reads the prompt, recomputes the answer with int64 and checks
// what every level shares: proper operands and a positive result.
func checkSum(t *testing.T, e exact.Exercise, template *regexp.Regexp) sumCase {
	t.Helper()

	n := promptNumbers(t, e, template)
	s := sumCase{a: n[0], b: n[1], c: n[2], d: n[3], minus: strings.Contains(e.Prompt, " − ")}

	if e.Kind != grading.KindFraction {
		t.Fatalf("seed %d: kind %v, want fraction", e.Seed, e.Kind)
	}
	if s.a < 1 || s.a >= s.b || s.c < 1 || s.c >= s.d {
		t.Fatalf("seed %d: %q: operands are not proper fractions", e.Seed, e.Prompt)
	}

	num := s.a*s.d + s.c*s.b
	if s.minus {
		num = s.a*s.d - s.c*s.b
	}
	den := s.b * s.d
	if num <= 0 {
		t.Fatalf("seed %d: %q: result %d/%d is not positive", e.Seed, e.Prompt, num, den)
	}
	g := oracleGCD(num, den)
	assertAnswer(t, e, num/g, den/g)
	return s
}

func TestPropertyAddSubtractFractionsLevel1(t *testing.T) {
	dens, ops := map[int64]bool{}, map[bool]bool{}

	forEachSeed(t, exact.SkillAddSubtractFractions, 1, func(e exact.Exercise) {
		s := checkSum(t, e, sumTemplate)

		if s.b != s.d {
			t.Fatalf("seed %d: %q: denominators differ", e.Seed, e.Prompt)
		}
		assertInRange(t, e, "denominator", s.b, 3, 12)
		if e.RequireIrreducible {
			t.Fatalf("seed %d: level 1 requires irreducible", e.Seed)
		}
		if !s.minus && s.a+s.c >= 2*s.b {
			t.Fatalf("seed %d: %q: sum is not below 2", e.Seed, e.Prompt)
		}

		dens[s.b], ops[s.minus] = true, true
	})

	assertCovers(t, "denominator", dens, 3, 12)
	assertBothOps(t, ops)
}

func TestPropertyAddSubtractFractionsLevel2(t *testing.T) {
	want := oraclePairs(func(small, large int64) bool { return large%small == 0 && large/small <= 4 })
	pairs, ops := map[[2]int64]bool{}, map[bool]bool{}

	forEachSeed(t, exact.SkillAddSubtractFractions, 2, func(e exact.Exercise) {
		s := checkSum(t, e, sumTemplate)

		p := [2]int64{min(s.b, s.d), max(s.b, s.d)}
		if !want[p] {
			t.Fatalf("seed %d: %q: denominators %v are not a 2–4× multiple pair up to 12", e.Seed, e.Prompt, p)
		}
		if e.RequireIrreducible {
			t.Fatalf("seed %d: level 2 requires irreducible", e.Seed)
		}

		pairs[p], ops[s.minus] = true, true
	})

	assertCoversPairs(t, pairs, want)
	assertBothOps(t, ops)
}

func TestPropertyAddSubtractFractionsLevel3(t *testing.T) {
	want := oracleChains()
	chains, ops, wholes := map[[3]int64]bool{}, map[bool]bool{}, map[int64]bool{}

	forEachSeed(t, exact.SkillAddSubtractFractions, 3, func(e exact.Exercise) {
		m := threeTermTemplate.FindStringSubmatch(e.Prompt)
		if m == nil {
			t.Fatalf("seed %d: prompt %q does not match the level 3 template", e.Seed, e.Prompt)
		}
		if e.Kind != grading.KindFraction || e.RequireIrreducible {
			t.Fatalf("seed %d: kind %v, irreducible %v; want fraction, false", e.Seed, e.Kind, e.RequireIrreducible)
		}

		var nums, dens [3]int64
		for i, term := range []string{m[1], m[3], m[5]} {
			nums[i], dens[i] = parseTerm(t, term)
			if dens[i] == 1 {
				if i != 0 || nums[i] < 1 || nums[i] > 2 {
					t.Fatalf("seed %d: %q: whole number %d at term %d", e.Seed, e.Prompt, nums[i], i+1)
				}
				wholes[nums[i]] = true
				continue
			}
			if nums[i] < 1 || nums[i] >= dens[i] || oracleGCD(nums[i], dens[i]) != 1 {
				t.Fatalf("seed %d: %q: %d/%d is not proper and irreducible", e.Seed, e.Prompt, nums[i], dens[i])
			}
		}

		// Every pair of denominators: one is a multiple of the other (the
		// 5th-grade rule), and they are not all the same.
		for i := range dens {
			for j := i + 1; j < len(dens); j++ {
				if dens[i]%dens[j] != 0 && dens[j]%dens[i] != 0 {
					t.Fatalf("seed %d: %q: neither %d nor %d is a multiple of the other", e.Seed, e.Prompt, dens[i], dens[j])
				}
			}
		}
		sorted := dens
		slices.Sort(sorted[:])
		if !want[sorted] {
			t.Fatalf("seed %d: %q: denominators %v are not a chain", e.Seed, e.Prompt, sorted)
		}

		// Left to right over the common denominator, every partial result
		// stays positive.
		d := sorted[2]
		n := nums[0] * (d / dens[0])
		for i, op := range []string{m[2], m[4]} {
			v := nums[i+1] * (d / dens[i+1])
			if op == "−" {
				n -= v
				ops[true] = true
			} else {
				n += v
				ops[false] = true
			}
			if n <= 0 {
				t.Fatalf("seed %d: %q: partial result %d/%d is not positive", e.Seed, e.Prompt, n, d)
			}
		}
		g := oracleGCD(n, d)
		assertAnswer(t, e, n/g, d/g)

		// Simplifying is not required at this level: the unsimplified
		// result is right too.
		res, err := grading.Grade(fmt.Sprintf("%d/%d", n, d), e.Key())
		if err != nil || res.Outcome != grading.OutcomeCorrect {
			t.Fatalf("seed %d: unsimplified %d/%d graded %v, %v", e.Seed, n, d, res.Outcome, err)
		}

		chains[sorted] = true
	})

	for c := range want {
		if !chains[c] {
			t.Errorf("denominators %v never generated", c)
		}
	}
	assertBothOps(t, ops)
	if !wholes[1] || !wholes[2] {
		t.Errorf("whole numbers seen %v, want 1 and 2", wholes)
	}
}

var threeTermTemplate = regexp.MustCompile(`^Calcula: (\d+(?:/\d+)?) (\+|−) (\d+/\d+) (\+|−) (\d+/\d+)$`)

// parseTerm reads "n/d" or a whole number "n" (denominator 1).
func parseTerm(t *testing.T, s string) (num, den int64) {
	t.Helper()
	n, d, ok := strings.Cut(s, "/")
	if !ok {
		d = "1"
	}
	a, err1 := strconv.ParseInt(n, 10, 64)
	b, err2 := strconv.ParseInt(d, 10, 64)
	if err1 != nil || err2 != nil {
		t.Fatalf("term %q: %v %v", s, err1, err2)
	}
	return a, b
}

// oracleChains lists the sorted denominators level 3 may use: x ≤ y ≤ z ≤ 12,
// x divides y, y divides z, y at least 2 (only the first term can be a whole
// number) and not all equal.
func oracleChains() map[[3]int64]bool {
	out := map[[3]int64]bool{}
	for x := int64(1); x <= 12; x++ {
		for y := max(x, 2); y <= 12; y++ {
			for z := y; z <= 12; z++ {
				if y%x == 0 && z%y == 0 && x != z {
					out[[3]int64{x, y, z}] = true
				}
			}
		}
	}
	return out
}

// oraclePairs lists (small, large) denominators 2–12 that keep accepts.
func oraclePairs(keep func(small, large int64) bool) map[[2]int64]bool {
	out := map[[2]int64]bool{}
	for small := int64(2); small <= 12; small++ {
		for large := small + 1; large <= 12; large++ {
			if keep(small, large) {
				out[[2]int64{small, large}] = true
			}
		}
	}
	return out
}

func assertCoversPairs(t *testing.T, seen, want map[[2]int64]bool) {
	t.Helper()
	for p := range want {
		if !seen[p] {
			t.Errorf("denominator pair %v never generated in %d seeds", p, propertySeeds)
		}
	}
}

func assertBothOps(t *testing.T, ops map[bool]bool) {
	t.Helper()
	if !ops[false] || !ops[true] {
		t.Errorf("operations seen: + %v, − %v; want both", ops[false], ops[true])
	}
}
