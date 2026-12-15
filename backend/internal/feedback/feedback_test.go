package feedback

import (
	"strconv"
	"strings"
	"testing"

	"github.com/WHAIT666/tpc-plus/backend/internal/engine/exact"
	"github.com/WHAIT666/tpc-plus/backend/internal/grading"
)

func generate(t *testing.T, skill string, level int, seed uint64) exact.Exercise {
	t.Helper()
	reg, err := exact.Default()
	if err != nil {
		t.Fatal(err)
	}
	g, err := reg.Generator(skill)
	if err != nil {
		t.Fatal(err)
	}
	e, err := g.Generate(seed, level)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func grade(t *testing.T, e exact.Exercise, typed string) grading.Result {
	t.Helper()
	res, err := grading.Grade(typed, e.Key())
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestFor(t *testing.T) {
	simplify := generate(t, exact.SkillEquivalentFractions, 2, 1) // irreducible answer required
	n, d := simplify.Answer.Num().Int64(), simplify.Answer.Denom().Int64()
	right := simplify.Answer.RatString()
	doubled := strconv.FormatInt(2*n, 10) + "/" + strconv.FormatInt(2*d, 10)

	tests := []struct {
		name, typed string
		wantMessage string
		wantHint    string
	}{
		{"correct", right, "Certo!", ""},
		{"not simplified", doubled, "Quase! Está certo, mas ainda dá para simplificar mais. Fica " + right + ".", ""},
		{"wrong", "999/1000", "Ainda não. A resposta certa é " + right + ".", ""},
		{"malformed", "abc", "Não percebi. Escreve uma fração, por exemplo 3/4. Tenta outra vez.", ""},
		{"empty", " ", "Escreve uma resposta. Tenta outra vez.", ""},
		{"negative", "-1/2", "Aqui não há números negativos. Tenta outra vez.", ""},
		{"zero denominator", "1/0", "O denominador não pode ser 0. Tenta outra vez.", ""},
		{"mixed number", "1 1/2", "Escreve a resposta só como fração, por exemplo 3/2. Tenta outra vez.", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := For(simplify, tt.typed, grade(t, simplify, tt.typed))
			if got.Message != tt.wantMessage || got.Hint != tt.wantHint {
				t.Errorf("For(%q) = %+v, want message %q, hint %q", tt.typed, got, tt.wantMessage, tt.wantHint)
			}
		})
	}
}

// A mistake teaches the method: wrong and almost-right answers come with
// the exercise's own steps; a right answer and invalid input do not.
func TestStepsAfterAMistake(t *testing.T) {
	e := generate(t, exact.SkillEquivalentFractions, 2, 1)
	n, d := e.Answer.Num().Int64(), e.Answer.Denom().Int64()
	doubled := strconv.FormatInt(2*n, 10) + "/" + strconv.FormatInt(2*d, 10)

	for typed, want := range map[string]bool{
		"999/1000":           true,
		doubled:              true,
		e.Answer.RatString(): false,
		"abc":                false,
	} {
		got := For(e, typed, grade(t, e, typed))
		if has := len(got.Steps) > 0; has != want {
			t.Errorf("For(%q): steps %q, want steps %v", typed, got.Steps, want)
		}
		if want && strings.ReplaceAll(strings.Join(got.Steps, "|"), "\u00a0", " ") != strings.Join(e.Steps, "|") {
			t.Errorf("For(%q): steps %q, want the exercise's %q", typed, got.Steps, e.Steps)
		}
	}
}

// A sum must never break across lines ("7 ×" then "4 = 28"): the spaces
// around every operator are no-break spaces, and nothing else changes.
func TestStepsKeepEachEquationOnOneLine(t *testing.T) {
	e := generate(t, exact.SkillFractionOfQuantity, 3, 602985228)
	got := For(e, "15", grade(t, e, "15")).Steps
	if len(got) != len(e.Steps) {
		t.Fatalf("steps = %q", got)
	}
	for i, s := range got {
		for _, op := range []string{"×", "÷", "=", "−", "+"} {
			if strings.Contains(s, " "+op) || strings.Contains(s, op+" ") {
				t.Errorf("step %q can break around %s", s, op)
			}
		}
		if strings.ReplaceAll(s, "\u00a0", " ") != e.Steps[i] {
			t.Errorf("step %q changed more than its spaces (was %q)", s, e.Steps[i])
		}
	}
}

func TestInvalidInputNeverRevealsTheAnswer(t *testing.T) {
	e := generate(t, exact.SkillFractionOfQuantity, 1, 5)
	right, err := grading.Format(e.Answer, e.Kind)
	if err != nil {
		t.Fatal(err)
	}
	for _, typed := range []string{"abc", "", "-3", "07", "1/2", strings.Repeat("9", 40)} {
		got := For(e, typed, grade(t, e, typed))
		if strings.Contains(got.Message+got.Hint, right) {
			t.Errorf("For(%q) = %+v reveals the answer %s", typed, got, right)
		}
	}
}

func TestChoiceExplainsTheMisconception(t *testing.T) {
	e := generate(t, exact.SkillEquivalentFractions, 3, 7)
	want := "Ainda não. A resposta certa é a opção " + strconv.Itoa(CorrectOption(e)) + ": "

	for i, o := range e.Options {
		if o.Correct {
			continue
		}
		typed := strconv.Itoa(i + 1)
		got := For(e, typed, grade(t, e, typed))
		if !strings.HasPrefix(got.Message, want) {
			t.Errorf("option %d: message %q, want prefix %q", i+1, got.Message, want)
		}
		if got.Hint == "" || got.Hint != MisconceptionHint(o.Misconception) {
			t.Errorf("option %d (%s): hint %q", i+1, o.Misconception, got.Hint)
		}
	}
}

func TestEveryMisconceptionHasAHint(t *testing.T) {
	for _, m := range []exact.Misconception{
		exact.MisconceptionAddSame, exact.MisconceptionOneTerm, exact.MisconceptionSwap,
		exact.MisconceptionAddDenominators, exact.MisconceptionSubtractDenominators, exact.MisconceptionMultiplierOnly,
	} {
		if MisconceptionHint(m) == "" {
			t.Errorf("no hint for %s", m)
		}
	}
}

func TestCorrectOption(t *testing.T) {
	e := exact.Exercise{Options: []exact.Option{{Text: "a"}, {Text: "b", Correct: true}}}
	if got := CorrectOption(e); got != 2 {
		t.Errorf("CorrectOption = %d, want 2", got)
	}
	if got := CorrectOption(exact.Exercise{}); got != 0 {
		t.Errorf("CorrectOption(no options) = %d, want 0", got)
	}
}
