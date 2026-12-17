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
	"slices"
	"strings"

	"github.com/WHAIT666/tpc-plus/backend/internal/engine/exact"
	"github.com/WHAIT666/tpc-plus/backend/internal/grading"
)

// Feedback is the text for one graded answer.
type Feedback struct {
	// Message is always set.
	Message string

	// Hint explains the misconception behind a wrong answer, when it is a
	// known one; otherwise it is empty. After a Miss it can also be a clue.
	Hint string

	// Steps solve the exercise, after a wrong or almost-right answer only:
	// the moment she would otherwise give up is the moment to show the
	// method. Never after invalid input, which must not reveal the answer.
	Steps []string

	// Bars draw what Hint or Steps say, for the exercises that have them.
	Bars []exact.Bar
}

// misconceptionHints explain the mistake behind each distractor.
var misconceptionHints = map[exact.Misconception]string{
	exact.MisconceptionAddSame: "Somar o mesmo número aos dois termos não dá uma fração equivalente. " +
		"Multiplica ou divide os dois termos pelo mesmo número.",
	exact.MisconceptionOneTerm: "Tens de multiplicar os dois termos pelo mesmo número, não só um.",
	exact.MisconceptionSwap:    "Trocaste o numerador com o denominador.",
	exact.MisconceptionAddDenominators: "Somaste também os denominadores. O denominador só diz o tamanho dos pedaços: " +
		"esse não se soma.",
	exact.MisconceptionSubtractDenominators: "Subtraíste também os denominadores. O denominador só diz o tamanho dos pedaços: " +
		"esse não se subtrai.",
	exact.MisconceptionMultiplierOnly: "Descobriste por que número se multiplica. Falta multiplicar o numerador por ele.",
	exact.MisconceptionBiggerNumbers: "Números maiores não fazem uma fração maior. " +
		"Põe as duas com o mesmo número em baixo, e só depois compara os de cima.",
	exact.MisconceptionKeptTheRest: "Falta cortar. Depois da casa que te pedem não fica mais nada.",
	exact.MisconceptionOnlyCut:     "Cortaste, e falta o resto. Se o algarismo a seguir for de cinco para cima, o da casa pedida sobe um.",
	exact.MisconceptionRoundedUp:   "O algarismo a seguir é menor do que cinco, por isso o da casa pedida não sobe: fica igual.",
	exact.MisconceptionDigitOnly:   "Esse é o algarismo certo. Agora escreve o número todo, com o que está antes dele.",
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
		return Feedback{Message: fmt.Sprintf("Ainda não. A resposta certa é %s.", res.Expected), Hint: misconceptionHints[typedMistake(e, typed)], Steps: unbreakable(e.Steps)}
	}
	return Feedback{
		Message: fmt.Sprintf("Ainda não. A resposta certa é a opção %d: %s.", CorrectOption(e), res.Expected),
		Hint:    chosenMisconceptionHint(e, typed),
		Steps:   unbreakable(e.Steps),
	}
}

// Miss returns the feedback for a wrong or not simplified answer from an app
// that lets her try until she gets there (ADR-026). It never contains the
// answer. Each miss explains in another way:
//
//	1st: the mistake she made, when it is a known one, and how to start
//	2nd: everything worked out except the last operation
//	3rd on: a similar exercise, from another, solved from start to end
//
// another returns a different exercise of the same kind for each miss.
func Miss(e exact.Exercise, typed string, res grading.Result, miss int, another func() (exact.Exercise, error)) (Feedback, error) {
	if res.Outcome == grading.OutcomeNotSimplified {
		almost := fmt.Sprintf(missNotSimplified, strings.TrimSpace(typed))
		if miss == 1 {
			return Feedback{Message: almost, Hint: missAlmost}, nil
		}
		f, err := Miss(e, typed, grading.Result{Outcome: grading.OutcomeWrong}, miss, another)
		f.Message = almost
		return f, err
	}

	switch miss {
	case 1:
		return Feedback{Message: missFirst, Hint: firstHint(e, typed), Bars: e.ClueBars}, nil
	case 2:
		return Feedback{Message: missSecond, Steps: unbreakable(e.Guide), Bars: e.GuideBars}, nil
	}
	x, err := another()
	if err != nil {
		return Feedback{}, err
	}
	return Feedback{
		Message: missLater,
		Hint:    equationSpaces.Replace(x.Prompt),
		Steps:   unbreakable(x.Steps),
		Bars:    x.StepBars,
	}, nil
}

// StepUnreadable answers something that is not a whole number, in the
// guided conversation.
const StepUnreadable = "Aqui a resposta é só um número inteiro. Tenta outra vez."

// StepHelp explains a question of the guided conversation after her nth
// wrong answer to it, in another way each time.
func StepHelp(q exact.Question, n int) string {
	return stepWrong + " " + q.Help[(n-1)%len(q.Help)]
}

// StepRight is the praise for question step of steps.
func StepRight(step, steps int) string {
	if step == steps {
		return "Conseguiste todos os passos! Agora escreve a resposta."
	}
	return stepPraise[(step-1)%len(stepPraise)]
}

// Aloud is what is read of the feedback for her nth miss. The guide and the
// solved example stay on the screen: they are full of numbers, and the
// conversation says the same better.
func Aloud(f Feedback, miss int) string {
	if miss == 1 {
		return f.Message + " " + f.Hint
	}
	return f.Message
}

// Spoken returns the texts of this package that the app can read aloud,
// apart from what an exercise brings. Each is exactly as it is shown.
func Spoken() []string {
	out := []string{
		missFirst, missSecond, missLater, missAlmost, StepUnreadable, stepWrong,
		fmt.Sprintf(missNotSimplified, "6/8"),
		StepRight(1, 1),
	}
	for _, hint := range misconceptionHints {
		out = append(out, hint)
	}
	return append(out, stepPraise[:]...)
}

// What she reads after a miss.
const (
	missFirst         = "Ainda não. Lê a pista e tenta outra vez!"
	missSecond        = "Estás quase! Vamos juntos, passo a passo."
	missLater         = "Não desistas! Vê este exemplo e depois faz igual no teu."
	missNotSimplified = "Quase! %s está certo, mas ainda dá para simplificar mais."
	missAlmost        = "Continua: procura outro número que divida os dois termos."
	stepWrong         = "Ainda não."
)

var stepPraise = [...]string{"Boa!", "Isso mesmo!", "Muito bem!"}

// firstHint names the mistake behind her answer, when it is a known one, and
// says how to go on.
func firstHint(e exact.Exercise, typed string) string {
	if e.Kind == grading.KindChoice {
		if h := chosenMisconceptionHint(e, typed); h != "" {
			return h
		}
		return e.Clue
	}
	switch m := typedMistake(e, typed); m {
	case "":
		return e.Clue
	case exact.MisconceptionAddDenominators, exact.MisconceptionSubtractDenominators:
		// These say what not to do; the clue says what to do instead.
		return misconceptionHints[m] + " " + e.Clue
	default:
		return misconceptionHints[m]
	}
}

// Persisted is the praise for getting there after one or more misses.
func Persisted() Feedback {
	return Feedback{Message: "Certo! Não desististe e conseguiste."}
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

// typedMistake names the mistake behind a typed answer, or returns "" when
// it is not one the exercise knows.
func typedMistake(e exact.Exercise, typed string) exact.Misconception {
	if len(e.Mistakes) == 0 {
		return ""
	}
	a, err := grading.Parse(typed, e.Kind)
	if err != nil {
		return ""
	}
	for _, m := range e.Mistakes {
		if a.Value.Cmp(m.Answer) == 0 {
			return m.Misconception
		}
	}
	return ""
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
	case errors.Is(err, grading.ErrZeroDenominator) && subtracts(e):
		// 5/7 − 2/7 → 3/0: the denominators were subtracted too.
		return "O denominador não pode ser 0: os denominadores não se subtraem."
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

// subtracts reports whether e is a subtraction whose denominators a child
// may subtract too.
func subtracts(e exact.Exercise) bool {
	return slices.ContainsFunc(e.Mistakes, func(m exact.Mistake) bool {
		return m.Misconception == exact.MisconceptionSubtractDenominators
	})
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
