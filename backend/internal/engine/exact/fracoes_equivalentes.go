package exact

import (
	"fmt"
	"math/big"
	"math/rand/v2"

	"github.com/WHAIT666/tpc-plus/backend/internal/grading"
)

// SkillEquivalentFractions is the catalogue ID of equivalent fractions.
const SkillEquivalentFractions = "mat.fracoes_equivalentes"

// equivalentFractions generates mat.fracoes_equivalentes.
//
//	Level 1: complete 2/3 = ?/12 (integer answer)
//	Level 2: simplify 18/24 as far as it goes (5th grade calls it simplifying;
//	the word "irredutível" is 6th-grade vocabulary, so the prompt avoids it)
//	Level 3: which fraction is equivalent to 3/5? (4 options)
//
// Every level starts from a proper, irreducible base fraction and scales it
// by a whole-number multiplier, which is how the textbook builds them.
type equivalentFractions struct{}

func (equivalentFractions) SkillID() string { return SkillEquivalentFractions }
func (equivalentFractions) Title() string   { return "Frações equivalentes" }

func (equivalentFractions) LevelDescriptions() []string {
	return []string{
		"Completar: 2/3 = ?/12",
		"Simplificar o mais possível",
		"Escolher a fração equivalente",
	}
}

// Version 1 covers levels 1–3. Adding level 3 did not change the output of
// any existing seed and level, so it did not need a bump.
func (equivalentFractions) Version() int { return 2 }
func (equivalentFractions) Levels() int  { return 3 }

func (g equivalentFractions) Generate(seed uint64, level int) (Exercise, error) {
	r := newRand(seed, level)
	e := Exercise{SkillID: g.SkillID(), Version: g.Version(), Seed: seed, Level: level}

	switch level {
	case 1:
		// Denominator 2–10, multiplier 2–5.
		den := between(r, 2, 10)
		num := pick(r, coprimes(den))
		m := between(r, 2, 5)

		e.Prompt = fmt.Sprintf("Completa: %d/%d = ?/%d", num, den, den*m)
		e.Kind = grading.KindInteger
		e.Answer = big.NewRat(int64(num*m), 1)
		e.Clue = fmt.Sprintf("Descobre por que número se multiplica o %d para dar %d. Depois faz o mesmo ao %d.", den, den*m, num)
		e.Guide = []string{
			fmt.Sprintf("Pensa na tabuada do %d: %d × ? = %d.", den, den, den*m),
			"O número que descobriste multiplica também o número de cima.",
			fmt.Sprintf("Em cima está o %d. Quanto dá?", num),
		}
		e.Talk = talkEquivalent(num, den, m)
		if num > 1 { // with 1 on top, the multiplier is the answer
			e.Mistakes = []Mistake{{Answer: big.NewRat(int64(m), 1), Misconception: MisconceptionMultiplierOnly}}
		}
		e.Steps = []string{
			fmt.Sprintf("O denominador passou de %d para %d: %d × %d = %d.", den, den*m, den, m, den*m),
			fmt.Sprintf("Faz o mesmo ao numerador: %d × %d = %d.", num, m, num*m),
			fmt.Sprintf("Por isso, %d/%d = %d/%d e o número que falta é %d.", num, den, num*m, den*m, num*m),
		}

	case 2:
		// Irreducible base with denominator 2–12, multiplier 2–6.
		den := between(r, 2, 12)
		num := pick(r, coprimes(den))
		m := between(r, 2, 6)

		e.Prompt = fmt.Sprintf("Simplifica %d/%d o mais que conseguires.", num*m, den*m)
		e.Kind = grading.KindFraction
		e.Answer = big.NewRat(int64(num), int64(den))
		e.RequireIrreducible = true
		e.Clue = fmt.Sprintf("Procura um número que divida o %d e o %d ao mesmo tempo. Divide os dois e repete até não dar mais.", num*m, den*m)
		e.Talk = talkSimplify(num, den, m)
		p := smallestFactor(m)
		e.Guide = []string{
			fmt.Sprintf("O %d e o %d podem dividir-se os dois por %d.", num*m, den*m, p),
			fmt.Sprintf("Quanto é %d ÷ %d? E %d ÷ %d?", num*m, p, den*m, p),
			"Olha para os dois números novos: ainda há algum que divida os dois?",
		}
		e.Steps = []string{
			fmt.Sprintf("%d e %d podem dividir-se os dois por %d.", num*m, den*m, m),
			fmt.Sprintf("%d ÷ %d = %d e %d ÷ %d = %d.", num*m, m, num, den*m, m, den),
			fmt.Sprintf("Já não dá para simplificar mais, por isso fica %d/%d.", num, den),
		}

	case 3:
		// Same ranges as level 1: denominator 2–10, multiplier 2–5.
		den := between(r, 2, 10)
		num := pick(r, coprimes(den))
		m := between(r, 2, 5)

		e.Prompt = fmt.Sprintf("Qual destas frações é equivalente a %d/%d?", num, den)
		e.Kind = grading.KindChoice
		e.Options = equivalentOptions(r, num, den, m)
		e.Clue = fmt.Sprintf("Multiplica o %d e o %d pelo mesmo número e procura o resultado nas opções.", num, den)
		e.Guide = []string{
			fmt.Sprintf("Escolhe uma opção e olha para cima: por que número se multiplicou o %d?", num),
			fmt.Sprintf("Agora olha para baixo: o %d foi multiplicado pelo mesmo número?", den),
			"Se não foi, não é essa. Faz o mesmo com a seguinte.",
		}
		e.Steps = []string{
			"Uma fração equivalente tem os dois termos multiplicados pelo mesmo número.",
			fmt.Sprintf("%d × %d = %d e %d × %d = %d.", num, m, num*m, den, m, den*m),
			fmt.Sprintf("Por isso, %d/%d = %d/%d.", num, den, num*m, den*m),
		}

	default:
		return Exercise{}, fmt.Errorf("generate %s level %d: %w", g.SkillID(), level, ErrUnknownLevel)
	}

	return e, nil
}

// smallestFactor returns the smallest divisor of n above 1, for n ≥ 2.
func smallestFactor(n int) int {
	for p := 2; p < n; p++ {
		if n%p == 0 {
			return p
		}
	}
	return n
}

// equivalentOptions returns num·m/den·m and one distractor per
// misconception, shuffled.
//
// None of the distractors is equivalent to num/den, because the base is
// proper and m ≥ 2. They also have different values from each other, with
// one exception handled here: multiplying only the numerator can equal
// adding m to both terms (1/4, m=2: 2/4 and 3/6) or swapping the terms
// (1/2, m=4: 4/2 and 2/1). Multiplying only the denominator never collides,
// so it is used instead.
func equivalentOptions(r *rand.Rand, num, den, m int) []Option {
	add := [2]int{num + m, den + m}
	swap := [2]int{den, num}

	one := [2]int{num * m, den}
	if r.IntN(2) == 1 || sameValue(one, add) || sameValue(one, swap) {
		one = [2]int{num, den * m}
	}

	opts := []Option{
		{Text: fraction(num*m, den*m), Correct: true},
		{Text: fraction(add[0], add[1]), Misconception: MisconceptionAddSame},
		{Text: fraction(one[0], one[1]), Misconception: MisconceptionOneTerm},
		{Text: fraction(swap[0], swap[1]), Misconception: MisconceptionSwap},
	}
	r.Shuffle(len(opts), func(i, j int) { opts[i], opts[j] = opts[j], opts[i] })
	return opts
}

// fraction writes n/d as the child would see it on paper, unsimplified.
func fraction(n, d int) string {
	return fmt.Sprintf("%d/%d", n, d)
}

func sameValue(a, b [2]int) bool {
	return a[0]*b[1] == b[0]*a[1]
}
