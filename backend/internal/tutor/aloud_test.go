package tutor

import (
	"regexp"
	"strings"
	"testing"

	"github.com/WHAIT666/tpc-plus/backend/internal/engine/exact"
)

func TestAloud(t *testing.T) {
	for text, want := range map[string]string{
		"O 4/12 pode ficar como está.":           "O quatro doze avos pode ficar como está.",
		"Só 1/4 e 1/2, mas 3/2 e 2/3.":           "Só um quarto e um meio, mas três meios e dois terços.",
		"Corta em 2 fatias, 1 fatia e 1 pedaço.": "Corta em duas fatias, uma fatia e um pedaço.",
		"São 2 partes, 22 vezes.":                "São duas partes, vinte e duas vezes.",
		"3 × 3 dá 9; 12 ÷ 4 = 3; 5 − 2; 7 - 1":   "três vezes três dá nove; doze a dividir por quatro é igual a três; cinco menos dois; sete menos um",
		"2 x 3 x 4":             "duas vezes três vezes quatro",
		"Quanto é 1/10 = ?/30?": "Quanto é um décimo é igual a quantos trinta avos?",
		"100, 101, 250 e 1 234 ou 1234, 1100 e 2005.": "cem, cento e um, duzentos e cinquenta e um duzentos e trinta e quatro ou mil duzentos e trinta e quatro, mil e cem e dois mil e cinco.",
		"Tens 200 bolachas.":                          "Tens duzentas bolachas.",
		"2,5 e 0,05 e 3,0":                            "dois vírgula cinco e zero vírgula zero cinco e três vírgula zero",
		"Arredonda 3,3571.":                           "Arredonda três vírgula três cinco sete um.",
		"Estás no 5.º ano.":                           "Estás no 5.º ano.",
		"Liga para o SOS Criança, 116 111.":           "Liga para o SOS Criança, um, um, seis, um, um, um.",
		"Corta 1 a 1.":                                "Corta um a um.",
		"guarda-chuva e 123456":                       "guarda-chuva e 123456",
		"1/2 > 2/5 e 3,36 < 4":                        "um meio maior do que dois quintos e três vírgula trinta e seis menor do que quatro",
	} {
		if got := aloud(text); got != want {
			t.Errorf("aloud(%q)\n got %q\nwant %q", text, got, want)
		}
	}
}

// Every text of the app's own exercises must come out without a symbol or a
// digit left for the voice to guess.
func TestAloudLeavesNothingToGuess(t *testing.T) {
	reg, err := exact.Default()
	if err != nil {
		t.Fatal(err)
	}
	guess := regexp.MustCompile(`[\d/×÷−+=]`)
	for _, g := range reg.Generators() {
		for level := 1; level <= g.Levels(); level++ {
			for seed := uint64(1); seed <= 1000; seed++ {
				e, err := g.Generate(seed, level)
				if err != nil {
					t.Fatal(err)
				}
				for _, text := range append([]string{e.Prompt, e.Clue}, e.Steps...) {
					if said := aloud(text); guess.MatchString(strings.ReplaceAll(said, "5.º", "")) {
						t.Fatalf("%s: %q is said %q", e.Ref(), text, said)
					}
				}
			}
		}
	}
}
