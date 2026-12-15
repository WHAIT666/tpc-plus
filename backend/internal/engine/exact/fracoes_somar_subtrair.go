package exact

import (
	"fmt"
	"math/big"
	"math/rand/v2"
	"slices"
	"strings"

	"github.com/WHAIT666/tpc-plus/backend/internal/grading"
)

// SkillAddSubtractFractions is the catalogue ID of adding and subtracting
// fractions.
const SkillAddSubtractFractions = "mat.fracoes_somar_subtrair"

// minus is the typographic minus sign used in textbooks, not a hyphen.
const minus = "−"

// addSubtractFractions generates mat.fracoes_somar_subtrair.
//
//	Level 1: same denominator, 2/7 + 3/7
//	Level 2: one denominator is a multiple of the other, 1/4 + 3/8
//	Level 3: three terms whose denominators are multiples, 1 + 1/5 + 1/10
//
// Every level stays inside the 5th-grade Aprendizagens Essenciais, which add
// and subtract fractions only when one denominator is a multiple of the other.
// Unrelated denominators (2/3 − 1/4) are 6th-grade content; version 1 had
// them at level 3. See docs/curriculum-alignment.md.
//
// Fractions are always proper, and the result, and every partial result
// read from left to right, is always positive.
type addSubtractFractions struct{}

func (addSubtractFractions) SkillID() string { return SkillAddSubtractFractions }
func (addSubtractFractions) Title() string   { return "Somar e subtrair frações" }
func (addSubtractFractions) Version() int    { return 2 }
func (addSubtractFractions) Levels() int     { return 3 }

func (addSubtractFractions) LevelDescriptions() []string {
	return []string{
		"Com o mesmo denominador",
		"Um denominador é múltiplo do outro",
		"Três parcelas: 1 + 1/5 + 1/10",
	}
}

// multiplePairs are the denominator pairs for level 2: the larger is 2–4
// times the smaller and at most 12.
var multiplePairs = denominatorPairs(func(small, large int) bool {
	return large%small == 0 && large/small <= 4
})

// chains are the denominators for level 3: x ≤ y ≤ z up to 12, each
// dividing the next, so every pair has one denominator that is a multiple of
// the other and z is a common denominator. They are not all equal. A chain
// that starts at 1 puts a whole number first, as in 1 + 1/5 + 1/10.
var chains = func() [][3]int {
	var out [][3]int
	for x := 1; x <= 12; x++ {
		for y := max(x, 2); y <= 12; y += x {
			for z := y; z <= 12; z += y {
				if x != z && y%x == 0 {
					out = append(out, [3]int{x, y, z})
				}
			}
		}
	}
	return out
}()

func (g addSubtractFractions) Generate(seed uint64, level int) (Exercise, error) {
	r := newRand(seed, level)
	e := Exercise{SkillID: g.SkillID(), Version: g.Version(), Seed: seed, Level: level, Kind: grading.KindFraction}

	var x, y [2]int // the two operands, as numerator and denominator
	switch level {
	case 1:
		// Denominator 3–12. Both operands are proper, so the sum is below 2.
		d := between(r, 3, 12)
		x = [2]int{between(r, 1, d-1), d}
		y = [2]int{between(r, 1, d-1), d}

	case 2:
		p := pick(r, multiplePairs)
		x = [2]int{between(r, 1, p[0]-1), p[0]}
		y = [2]int{between(r, 1, p[1]-1), p[1]}

	case 3:
		return g.threeTerms(r, e), nil

	default:
		return Exercise{}, fmt.Errorf("generate %s level %d: %w", g.SkillID(), level, ErrUnknownLevel)
	}

	if r.IntN(2) == 1 {
		x, y = y, x
	}
	op := "+"
	if r.IntN(2) == 1 {
		op = minus
	}

	vx, vy := big.NewRat(int64(x[0]), int64(x[1])), big.NewRat(int64(y[0]), int64(y[1]))
	switch c := vx.Cmp(vy); {
	case op == minus && c == 0:
		// 1/2 − 2/4 would be 0: add instead.
		op = "+"
	case op == minus && c < 0:
		// Never negative in 5th grade: subtract the smaller from the larger.
		x, y, vx, vy = y, x, vy, vx
	}

	if op == "+" {
		e.Answer = new(big.Rat).Add(vx, vy)
	} else {
		e.Answer = new(big.Rat).Sub(vx, vy)
	}

	e.Steps = addSubtractSteps(x, y, op, e.Answer)
	e.Clue = addSubtractClue(x, y, op)
	e.Guide = addSubtractGuide(x, y, op)
	e.Talk = talkAddSubtract(x, y, op)
	e.Mistakes = addSubtractMistakes(x, y, op, e.Answer)
	if op == minus {
		e.ClueBars = []Bar{fractionBar(x), fractionBar(y)}
		e.GuideBars, e.StepBars = subtractionBars(x, y)
	}
	e.Prompt = fmt.Sprintf("Calcula: %d/%d %s %d/%d", x[0], x[1], op, y[0], y[1])
	return e, nil
}

// threeTerms builds a level 3 exercise: a chain of denominators, a proper
// irreducible numerator for each fraction (a whole number 1–2 when the
// chain starts at 1), and + or − between them, turning a − into + whenever
// it would make a partial result zero or negative.
func (addSubtractFractions) threeTerms(r *rand.Rand, e Exercise) Exercise {
	c := pick(r, chains)
	terms := make([][2]int, 3)
	for i, d := range c {
		if d == 1 {
			terms[i] = [2]int{between(r, 1, 2), 1}
		} else {
			terms[i] = [2]int{pick(r, coprimes(d)), d}
		}
	}
	if c[0] != 1 {
		// Without a whole number the order is free: start anywhere.
		r.Shuffle(len(terms), func(i, j int) { terms[i], terms[j] = terms[j], terms[i] })
	}

	ops := make([]string, 2)
	sum := big.NewRat(int64(terms[0][0]), int64(terms[0][1]))
	for i := range ops {
		v := big.NewRat(int64(terms[i+1][0]), int64(terms[i+1][1]))
		ops[i] = "+"
		if r.IntN(2) == 1 && sum.Cmp(v) > 0 {
			ops[i] = minus
			sum.Sub(sum, v)
		} else {
			sum.Add(sum, v)
		}
	}

	e.Answer = sum
	e.Steps = threeTermSteps(terms, ops, c[2], sum)
	e.Guide = threeTermGuide(terms, ops, c[2])
	e.Talk = talkThreeTerms(terms, ops, c[2])
	e.Clue = fmt.Sprintf("Escreve tudo com denominador %d. Depois faz a conta só com os numeradores, da esquerda para a direita.", c[2])
	e.Prompt = "Calcula: " + termText(terms[0])
	for i, op := range ops {
		e.Prompt += " " + op + " " + termText(terms[i+1])
	}
	return e
}

// termText writes a whole number as itself and a fraction as n/d.
func termText(t [2]int) string {
	if t[1] == 1 {
		return fmt.Sprint(t[0])
	}
	return fmt.Sprintf("%d/%d", t[0], t[1])
}

// threeTermGuide rewrites every term over d and leaves the sum to her.
func threeTermGuide(terms [][2]int, ops []string, d int) []string {
	var conv []string
	expr := ""
	for i, t := range terms {
		n := t[0] * (d / t[1])
		if t[1] != d {
			conv = append(conv, fmt.Sprintf("%s = %d/%d", termText(t), n, d))
		}
		if i > 0 {
			expr += " " + ops[i-1] + " "
		}
		expr += fmt.Sprint(n)
	}
	return []string{
		"Com pedaços do mesmo tamanho fica: " + strings.Join(conv, ", ") + ".",
		fmt.Sprintf("Agora a conta de cima é %s. Quanto dá?", expr),
		fmt.Sprintf("Em baixo fica o %d, porque o tamanho dos pedaços não muda.", d),
	}
}

// threeTermSteps solves a level 3 exercise over the common denominator d,
// the largest one, which every other denominator divides.
func threeTermSteps(terms [][2]int, ops []string, d int, answer *big.Rat) []string {
	var conv []string
	nums := make([]int, len(terms))
	for i, t := range terms {
		nums[i] = t[0] * (d / t[1])
		if t[1] != d {
			conv = append(conv, fmt.Sprintf("%s = %d/%d", termText(t), nums[i], d))
		}
	}
	steps := []string{
		fmt.Sprintf("Os outros denominadores dividem o %d, por isso %d é um denominador comum.", d, d),
		"Escreve tudo com esse denominador: " + strings.Join(conv, ", ") + ".",
	}

	n, expr := nums[0], fmt.Sprint(nums[0])
	for i, op := range ops {
		if op == "+" {
			n += nums[i+1]
		} else {
			n -= nums[i+1]
		}
		expr += fmt.Sprintf(" %s %d", op, nums[i+1])
	}
	steps = append(steps, fmt.Sprintf("Calcula os numeradores: %s = %d. Fica %d/%d.", expr, n, n, d))
	if g := gcd(n, d); g > 1 {
		steps = append(steps, fmt.Sprintf("Simplifica, dividindo os dois termos por %d: %d/%d = %s.", g, n, d, answer.RatString()))
	}
	return steps
}

// addSubtractClue says how to start x op y at levels 1 and 2, where the
// larger denominator is always a common one.
func addSubtractClue(x, y [2]int, op string) string {
	verb := "soma"
	if op == minus {
		verb = "subtrai"
	}
	if x[1] == y[1] {
		return fmt.Sprintf("Os denominadores são iguais, por isso o denominador não muda: %s só os numeradores.", verb)
	}
	change, keep := x, y
	if x[1] > y[1] {
		change, keep = y, x
	}
	// Say what happens to both fractions: "and what do I do with the other
	// one?" is the question this clue gets when it only names one.
	return fmt.Sprintf("O %s fica como está. Muda só o %s para ter %d em baixo, e depois %s só os numeradores.",
		termText(keep), termText(change), keep[1], verb)
}

// addSubtractGuide brings x and y to pieces of the same size and leaves the
// sum or difference to her.
func addSubtractGuide(x, y [2]int, op string) []string {
	d := lcm(x[1], y[1])
	a, b := x[0]*(d/x[1]), y[0]*(d/y[1])
	var guide []string
	for _, f := range [][2]int{x, y} {
		if k := d / f[1]; k > 1 {
			guide = append(guide, fmt.Sprintf("No %s multiplica por %d em baixo e em cima: fica %d/%d.", termText(f), k, f[0]*k, d))
		}
	}
	same := "Os pedaços são todos do mesmo tamanho."
	if len(guide) > 0 {
		same = "Agora os pedaços são" + strings.TrimPrefix(same, "Os pedaços são")
	}
	have := fmt.Sprintf("%d pedaços", a)
	if a == 1 {
		have = "1 pedaço"
	}
	question := "Juntas mais %d. Com quantos ficas?"
	if op == minus {
		question = "Tiras %d. Quantos ficam?"
	}
	return append(guide,
		fmt.Sprintf("%s Tens %s. "+question, same, have, b),
		fmt.Sprintf("Esse número vai para cima. Em baixo fica o %d, porque o tamanho dos pedaços não muda.", d),
	)
}

// addSubtractMistakes is what x op y gives to a child who does the same to
// the denominators as to the numerators. Taking 2/7 from 5/7 that way would
// give 3/0, so she writes just 3.
func addSubtractMistakes(x, y [2]int, op string, answer *big.Rat) []Mistake {
	m := MisconceptionAddDenominators
	num, den := x[0]+y[0], x[1]+y[1]
	if op == minus {
		// She takes the smaller from the larger, whichever comes first.
		m = MisconceptionSubtractDenominators
		num, den = max(x[0]-y[0], y[0]-x[0]), max(x[1]-y[1], y[1]-x[1], 1)
	}
	wrong := big.NewRat(int64(num), int64(den))
	if wrong.Cmp(answer) == 0 {
		return nil
	}
	return []Mistake{{Answer: wrong, Misconception: m}}
}

// fractionBar draws a fraction as it is written.
func fractionBar(f [2]int) Bar {
	return Bar{Label: termText(f), Parts: f[1], Filled: f[0]}
}

// subtractionBars draw x − y over its common denominator: guide has the two
// fractions cut into parts of the same size, and solved adds y's parts
// crossed out of x.
func subtractionBars(x, y [2]int) (guide, solved []Bar) {
	d := lcm(x[1], y[1])
	for _, f := range [][2]int{x, y} {
		b := fractionBar(f)
		if k := d / f[1]; k > 1 {
			b = Bar{Label: fmt.Sprintf("%s = %d/%d", termText(f), f[0]*k, d), Parts: d, Filled: f[0] * k}
		}
		guide = append(guide, b)
	}
	a, b := guide[0].Filled, guide[1].Filled
	solved = append(slices.Clone(guide), Bar{
		Label: fmt.Sprintf("%d/%d − %d/%d = %d/%d", a, d, b, d, a-b, d), Parts: d, Filled: a, Crossed: b,
	})
	return guide, solved
}

// addSubtractSteps solves x op y: bring both to a common denominator (the
// larger one when it is a multiple, the least common multiple otherwise),
// combine the numerators, then simplify when the result allows it.
func addSubtractSteps(x, y [2]int, op string, answer *big.Rat) []string {
	verb := "Soma"
	if op == minus {
		verb = "Subtrai"
	}
	var steps []string
	d := lcm(x[1], y[1])
	if x[1] == y[1] {
		steps = append(steps, fmt.Sprintf("Os denominadores já são iguais: fica %d.", d))
	} else {
		steps = append(steps, fmt.Sprintf("Os denominadores são diferentes. Um denominador comum é %d.", d))
		for _, f := range [][2]int{x, y} {
			if k := d / f[1]; k > 1 {
				steps = append(steps, fmt.Sprintf("%d/%d = %d/%d (multiplica os dois termos por %d).", f[0], f[1], f[0]*k, d, k))
			}
		}
	}
	a, b := x[0]*(d/x[1]), y[0]*(d/y[1])
	n := a + b
	if op == minus {
		n = a - b
	}
	steps = append(steps, fmt.Sprintf("%s os numeradores: %d %s %d = %d. Fica %d/%d.", verb, a, op, b, n, n, d))
	if g := gcd(n, d); g > 1 {
		steps = append(steps, fmt.Sprintf("Simplifica, dividindo os dois termos por %d: %d/%d = %s.", g, n, d, answer.RatString()))
	}
	return steps
}

// denominatorPairs returns every (small, large) with 2 ≤ small < large ≤ 12
// that keep accepts, in increasing order.
func denominatorPairs(keep func(small, large int) bool) [][2]int {
	var out [][2]int
	for small := 2; small <= 12; small++ {
		for large := small + 1; large <= 12; large++ {
			if keep(small, large) {
				out = append(out, [2]int{small, large})
			}
		}
	}
	return out
}

func lcm(a, b int) int {
	return a / gcd(a, b) * b
}
