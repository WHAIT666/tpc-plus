package exact

import (
	"fmt"

	"github.com/WHAIT666/tpc-plus/backend/internal/grading"
)

// SkillCompareFractions is the catalogue ID of comparing fractions.
const SkillCompareFractions = "mat.comparar_fracoes"

// compareFractions generates mat.comparar_fracoes: the missing <, > or =.
//
//	Level 1: a fraction and 1
//	Level 2: one denominator is a multiple of the other, sometimes equal
//	Level 3: unrelated denominators up to 10, with a small common one
//
// Two of the three options are wrong. The one that calls the fraction with
// the bigger numbers the bigger fraction is a mistake children make, and
// feedback names it.
type compareFractions struct{}

func (compareFractions) SkillID() string { return SkillCompareFractions }
func (compareFractions) Title() string   { return "Comparar frações" }
func (compareFractions) Version() int    { return 1 }
func (compareFractions) Levels() int     { return 3 }

func (compareFractions) LevelDescriptions() []string {
	return []string{
		"Maior ou menor do que 1?",
		"Um denominador é múltiplo do outro",
		"Denominadores diferentes",
	}
}

// unrelatedPairs are the denominator pairs for level 3: neither divides the
// other, and the common denominator is at most 30.
var unrelatedPairs = denominatorPairs(func(small, large int) bool {
	return large <= 10 && large%small != 0 && lcm(small, large) <= 30
})

func (g compareFractions) Generate(seed uint64, level int) (Exercise, error) {
	r := newRand(seed, level)
	e := Exercise{SkillID: g.SkillID(), Version: g.Version(), Seed: seed, Level: level, Kind: grading.KindChoice}

	var x, y [2]int
	switch level {
	case 1:
		d := between(r, 2, 12)
		n := d // one in five is exactly 1
		switch k := r.IntN(5); {
		case k < 2:
			n = between(r, 1, d-1)
		case k < 4:
			n = between(r, d+1, 2*d)
		}
		x, y = [2]int{n, d}, [2]int{1, 1}

	case 2:
		p := pick(r, multiplePairs)
		x = [2]int{between(r, 1, p[0]-1), p[0]}
		k := p[1] / p[0]
		y = [2]int{x[0] * k, p[1]} // one in four is equal
		if r.IntN(4) > 0 {
			// Any other numerator below the denominator, each as likely.
			y[0] = between(r, 1, p[1]-2)
			if y[0] >= x[0]*k {
				y[0]++
			}
		}

	case 3:
		p := pick(r, unrelatedPairs)
		x = [2]int{pick(r, coprimes(p[0])), p[0]}
		y = [2]int{pick(r, coprimes(p[1])), p[1]}

	default:
		return Exercise{}, fmt.Errorf("generate %s level %d: %w", g.SkillID(), level, ErrUnknownLevel)
	}
	if level > 1 && r.IntN(2) == 1 {
		x, y = y, x
	}

	sign := compareSign(x, y)
	e.Prompt = fmt.Sprintf("Completa com <, > ou =: %s ? %s", termText(x), termText(y))
	for _, s := range []string{"<", ">", "="} {
		o := Option{Text: s, Correct: s == sign}
		if !o.Correct && (s == "<" && biggerNumbers(y, x) || s == ">" && biggerNumbers(x, y)) {
			o.Misconception = MisconceptionBiggerNumbers
		}
		e.Options = append(e.Options, o)
	}

	if level == 1 {
		e.Clue = "O número de baixo diz quantos pedaços fazem uma unidade inteira. O de cima diz quantos tens."
		e.Guide = []string{
			fmt.Sprintf("Uma unidade inteira são %s.", pieces(x[1])),
			fmt.Sprintf("Aqui tens %s. Falta, sobra ou é mesmo isso?", pieces(x[0])),
			"O sinal abre-se para o lado maior.",
		}
		e.Steps = []string{
			fmt.Sprintf("Uma unidade inteira são %s.", pieces(x[1])),
			fmt.Sprintf("Tens %s: %s.", pieces(x[0]), map[string]string{"<": "falta para chegar a 1", ">": "passa de 1", "=": "é mesmo 1"}[sign]),
			fmt.Sprintf("Por isso, o sinal é %s.", sign),
		}
		return e, nil
	}

	d := lcm(x[1], y[1])
	a, b := x[0]*(d/x[1]), y[0]*(d/y[1])
	e.Clue = "Põe as duas frações com o mesmo número em baixo. Depois compara os de cima. O sinal abre-se para a maior."
	e.Guide = []string{
		fmt.Sprintf("Põe as duas com %d em baixo: %s e %s.", d, rewritten(x, d), rewritten(y, d)),
		fmt.Sprintf("Agora compara os de cima: %d e %d. Há um maior, ou são iguais?", a, b),
		"O sinal abre-se para o lado maior.",
	}
	says := fmt.Sprintf("Os de cima são iguais: %d e %d.", a, b)
	switch sign {
	case "<":
		says = fmt.Sprintf("Compara os de cima: %d é menor do que %d.", a, b)
	case ">":
		says = fmt.Sprintf("Compara os de cima: %d é maior do que %d.", a, b)
	}
	e.Steps = []string{
		fmt.Sprintf("Põe as duas com %d em baixo: %s e %s.", d, rewritten(x, d), rewritten(y, d)),
		says,
		fmt.Sprintf("Por isso, o sinal é %s.", sign),
	}
	e.StepBars = []Bar{fractionBar(x), fractionBar(y)}
	return e, nil
}

// rewritten shows t over d: "1/2 = 5/10", or just t when it already is.
func rewritten(t [2]int, d int) string {
	if t[1] == d {
		return fraction(t[0], t[1])
	}
	return fmt.Sprintf("%s = %s", fraction(t[0], t[1]), fraction(t[0]*(d/t[1]), d))
}

func compareSign(x, y [2]int) string {
	switch a, b := x[0]*y[1], y[0]*x[1]; {
	case a < b:
		return "<"
	case a > b:
		return ">"
	}
	return "="
}

// biggerNumbers reports whether x looks bigger to someone who compares the
// numbers and not the fractions.
func biggerNumbers(x, y [2]int) bool {
	return y[1] > 1 && x[0] >= y[0] && x[1] > y[1]
}
