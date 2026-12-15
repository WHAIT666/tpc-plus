// Package feedback writes what the child reads after each answer, in
// European Portuguese. The CLI and the API both use it, so the tablet and
// the terminal always say the same thing.
//
// Everything here is shown to a 10-year-old: short sentences, and always
// what to do next rather than what went wrong.
package feedback

import (
	"errors"
	"fmt"
	"strings"

	"github.com/WHAIT666/tpc-plus/backend/internal/engine/exact"
	"github.com/WHAIT666/tpc-plus/backend/internal/grading"
)

// Feedback is the text for one graded answer.
type Feedback struct {
	// Message is always set.
	Message string

	// Hint explains the misconception behind a wrong option, when there is
	// one; otherwise it is empty.
	Hint string

	// Steps solve the exercise, after a wrong or almost-right answer only:
	// the moment she would otherwise give up is the moment to show the
	// method. Never after invalid input, which must not reveal the answer.
	Steps []string
}

// misconceptionHints explain the mistake behind each distractor.
var misconceptionHints = map[exact.Misconception]string{
	exact.MisconceptionAddSame: "Somar o mesmo número aos dois termos não dá uma fração equivalente. " +
		"Multiplica ou divide os dois termos pelo mesmo número.",
	exact.MisconceptionOneTerm: "Tens de multiplicar os dois termos pelo mesmo número, não só um.",
	exact.MisconceptionSwap:    "Trocaste o numerador com o denominador.",
}

// MisconceptionHint returns the explanation of a misconception, or "" for
// one without an explanation.
func MisconceptionHint(m exact.Misconception) string {
	return misconceptionHints[m]
}

// For returns the feedback for what the child typed for exercise e, graded
// as res.
func For(e exact.Exercise, typed string, res grading.Result) Feedback {
	switch res.Outcome {
	case grading.OutcomeCorrect:
		return Feedback{Message: "Certo!"}
	case grading.OutcomeNotSimplified:
		return Feedback{Message: fmt.Sprintf("Quase! Está certo, mas ainda dá para simplificar mais. Fica %s.", res.Expected), Steps: unbreakable(e.Steps)}
	case grading.OutcomeInvalidInput:
		// Never reveals the answer: typing nonsense must not be a way to
		// see it.
		return Feedback{Message: invalidHint(e, res.Err) + " Tenta outra vez."}
	}

	if e.Kind != grading.KindChoice {
		return Feedback{Message: fmt.Sprintf("Ainda não. A resposta certa é %s.", res.Expected), Steps: unbreakable(e.Steps)}
	}
	return Feedback{
		Message: fmt.Sprintf("Ainda não. A resposta certa é a opção %d: %s.", CorrectOption(e), res.Expected),
		Hint:    chosenMisconceptionHint(e, typed),
		Steps:   unbreakable(e.Steps),
	}
}

// FirstMiss returns the feedback for a first answer that was wrong or not
// simplified, when she gets a second try (ADR-026). It says how to go on and
// never what the answer is.
func FirstMiss(e exact.Exercise, typed string, res grading.Result) Feedback {
	if res.Outcome == grading.OutcomeNotSimplified {
		return Feedback{
			Message: fmt.Sprintf("Quase! %s está certo, mas ainda dá para simplificar mais.", strings.TrimSpace(typed)),
			Hint:    "Continua: procura outro número que divida os dois termos.",
		}
	}
	hint := e.Clue
	if e.Kind == grading.KindChoice {
		// The mistake behind the option she chose says more than a general clue.
		if h := chosenMisconceptionHint(e, typed); h != "" {
			hint = h
		}
	}
	return Feedback{Message: "Ainda não. Lê a pista e tenta outra vez!", Hint: hint}
}

// SecondTry returns the feedback for her second and last answer: praise for
// getting there, or the full solution.
func SecondTry(e exact.Exercise, typed string, res grading.Result) Feedback {
	if res.Outcome == grading.OutcomeCorrect {
		return Feedback{Message: "Certo! Conseguiste à segunda."}
	}
	return For(e, typed, res)
}

// equationSpaces turns the spaces around each operator into no-break spaces,
// so a narrow screen wraps between words but never inside "7 × 4 = 28".
var equationSpaces = strings.NewReplacer(
	" × ", "\u00a0×\u00a0",
	" ÷ ", "\u00a0÷\u00a0",
	" = ", "\u00a0=\u00a0",
	" − ", "\u00a0−\u00a0",
	" + ", "\u00a0+\u00a0",
)

// unbreakable returns the steps with each equation kept on one line.
func unbreakable(steps []string) []string {
	if len(steps) == 0 {
		return nil
	}
	out := make([]string, len(steps))
	for i, s := range steps {
		out[i] = equationSpaces.Replace(s)
	}
	return out
}

// CorrectOption returns the number shown next to the correct option, from 1,
// or 0 when the exercise has none.
func CorrectOption(e exact.Exercise) int {
	for i, o := range e.Options {
		if o.Correct {
			return i + 1
		}
	}
	return 0
}

// chosenMisconceptionHint explains the mistake behind the option the child
// chose, or returns "" when there is nothing to explain.
func chosenMisconceptionHint(e exact.Exercise, typed string) string {
	a, err := grading.Parse(typed, grading.KindInteger)
	if err != nil {
		return ""
	}
	n := a.Value.Num().Int64()
	if n < 1 || n > int64(len(e.Options)) {
		return ""
	}
	return misconceptionHints[e.Options[n-1].Misconception]
}

// invalidHint tells the child how to type the answer after the parser
// rejected it.
func invalidHint(e exact.Exercise, err error) string {
	switch {
	case errors.Is(err, grading.ErrEmpty):
		return "Escreve uma resposta."
	case errors.Is(err, grading.ErrNoSuchOption):
		return fmt.Sprintf("Escolhe o número de uma das opções, de 1 a %d.", len(e.Options))
	case errors.Is(err, grading.ErrNegative):
		return "Aqui não há números negativos."
	case errors.Is(err, grading.ErrZeroDenominator):
		return "O denominador não pode ser 0."
	case errors.Is(err, grading.ErrMixedNumber):
		return "Escreve a resposta só como fração, por exemplo 3/2."
	case errors.Is(err, grading.ErrLeadingZero):
		return "Escreve o número sem zeros à esquerda."
	case errors.Is(err, grading.ErrTooLong), errors.Is(err, grading.ErrTooManyDigits):
		return "Esse número é grande demais."
	default:
		return "Não percebi. " + formHint(e.Kind)
	}
}

// formHint shows the shape of answer the exercise expects.
func formHint(k grading.Kind) string {
	switch k {
	case grading.KindInteger:
		return "Escreve só um número inteiro, por exemplo 8."
	case grading.KindFraction:
		return "Escreve uma fração, por exemplo 3/4."
	case grading.KindDecimal:
		return "Escreve um número decimal, por exemplo 0,75."
	case grading.KindChoice:
		return "Escreve o número da opção."
	default:
		return ""
	}
}
