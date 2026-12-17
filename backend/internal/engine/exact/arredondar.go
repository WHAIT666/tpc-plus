package exact

import (
	"fmt"
	"math/big"

	"github.com/WHAIT666/tpc-plus/backend/internal/grading"
)

// SkillRound is the catalogue ID of rounding decimals.
const SkillRound = "mat.arredondar"

// rounding generates mat.arredondar: a decimal to the nearest
//
//	Level 1: unit
//	Level 2: tenth
//	Level 3: hundredth
//
// The digit that is rounded is 1–8, so rounding never carries to the next
// place: 3,96 to the tenths is a different idea, for another day.
type rounding struct{}

func (rounding) SkillID() string { return SkillRound }
func (rounding) Title() string   { return "Arredondar" }
func (rounding) Version() int    { return 1 }
func (rounding) Levels() int     { return 3 }

func (rounding) LevelDescriptions() []string {
	return []string{"Às unidades", "Às décimas", "Às centésimas"}
}

// places are the names of the places, by level, and how to find them.
var places = [...]struct {
	name  string
	where [2]string // two ways to find it
	next  string    // the digit after it
}{
	{"unidades", [2]string{"As unidades estão mesmo antes da vírgula.", "Põe o dedo na vírgula e anda uma casa para a esquerda."}, "Salta a vírgula: é o primeiro algarismo depois dela."},
	{"décimas", [2]string{"As décimas são a primeira casa depois da vírgula.", "Põe o dedo na vírgula e anda uma casa para a direita."}, "É o segundo algarismo depois da vírgula."},
	{"centésimas", [2]string{"As centésimas são a segunda casa depois da vírgula.", "Põe o dedo na vírgula e anda duas casas para a direita."}, "É o terceiro algarismo depois da vírgula."},
}

func (g rounding) Generate(seed uint64, level int) (Exercise, error) {
	if level < 1 || level > len(places) {
		return Exercise{}, fmt.Errorf("generate %s level %d: %w", g.SkillID(), level, ErrUnknownLevel)
	}
	r := newRand(seed, level)
	e := Exercise{SkillID: g.SkillID(), Version: g.Version(), Seed: seed, Level: level, Kind: grading.KindDecimal}

	// The number is head·digit·next·tail, read without its comma.
	digit, next := between(r, 1, 8), between(r, 1, 9)
	head := 0
	switch level {
	case 2:
		head = between(r, 1, 19)
	case 3:
		head = between(r, 10, 199) // units and tenths
	}
	kept := head*10 + digit // the answer before rounding
	tail, extra := 0, between(r, 0, 2)
	if extra > 0 {
		tail = between(r, 0, pow10(extra-1)-1)*10 + between(r, 1, 9) // does not end in 0
	}
	rest := next*pow10(extra) + tail
	decimals := level - 1
	all := extra + 1 // digits that are cut

	rounded, risen := kept, digit
	if next >= 5 {
		rounded, risen = kept+1, digit+1
	}

	place := places[level-1]
	e.Prompt = fmt.Sprintf("Arredonda %s às %s.", decimal(kept*pow10(all)+rest, decimals+all), place.name)
	e.Answer = big.NewRat(int64(rounded), int64(pow10(decimals)))
	answer := decimal(rounded, decimals)

	e.Mistakes = []Mistake{
		{Answer: big.NewRat(int64(rounded*pow10(all)+rest), int64(pow10(decimals+all))), Misconception: MisconceptionKeptTheRest},
	}
	if next >= 5 {
		e.Mistakes = append(e.Mistakes, Mistake{Answer: big.NewRat(int64(kept), int64(pow10(decimals))), Misconception: MisconceptionOnlyCut})
	} else {
		e.Mistakes = append(e.Mistakes, Mistake{Answer: big.NewRat(int64(kept+1), int64(pow10(decimals))), Misconception: MisconceptionRoundedUp})
	}
	if decimals > 0 {
		e.Mistakes = append(e.Mistakes, Mistake{Answer: big.NewRat(int64(risen), 1), Misconception: MisconceptionDigitOnly})
	}

	e.Clue = fmt.Sprintf("Vê o algarismo logo a seguir às %s. De cinco para cima, sobe um. Abaixo de cinco, fica igual. O resto corta-se.", place.name)
	e.Guide = []string{
		fmt.Sprintf("Na casa das %s está o %d.", place.name, digit),
		fmt.Sprintf("Logo a seguir vem o %d. Sobe um ou fica igual?", next),
		"Depois corta tudo o que vem a seguir.",
	}
	e.Talk = []Question{
		{
			Say:    []string{"Olha para o número do exercício.", fmt.Sprintf("Que algarismo está na casa das %s?", place.name)},
			Answer: digit,
			Help:   place.where[:],
		},
		{
			Say:    []string{"E que algarismo vem logo a seguir?"},
			Answer: next,
			Help:   []string{place.next, "Escreve o número no quadro e aponta para o algarismo à direita desse."},
		},
		{
			Say:    []string{"De cinco para cima, sobe um. Abaixo de cinco, fica igual.", fmt.Sprintf("Com que algarismo ficam as %s?", place.name)},
			Answer: risen,
			Help: []string{
				"Compara com o cinco o algarismo que vem a seguir.",
				"Se ele for cinco, seis, sete, oito ou nove, sobe um. Se não for, fica igual.",
			},
		},
	}

	e.Steps = []string{fmt.Sprintf("Na casa das %s está o %d, e a seguir vem o %d.", place.name, digit, next)}
	if next >= 5 {
		e.Steps = append(e.Steps, fmt.Sprintf("De 5 para cima, sobe um: o %d passa a %d.", digit, risen))
	} else {
		e.Steps = append(e.Steps, fmt.Sprintf("O %d é menor do que 5, por isso o %d fica igual.", next, digit))
	}
	e.Steps = append(e.Steps, fmt.Sprintf("Corta-se tudo o que vem a seguir: fica %s.", answer))
	return e, nil
}

// decimal writes n with its last places digits after a comma: 3357 with 3
// places is 3,357.
func decimal(n, places int) string {
	if places == 0 {
		return fmt.Sprint(n)
	}
	p := pow10(places)
	return fmt.Sprintf("%d,%0*d", n/p, places, n%p)
}

func pow10(n int) int {
	p := 1
	for range n {
		p *= 10
	}
	return p
}
