package exact

import "fmt"

// Question is one small step of an exercise, asked on its own (ADR-027).
// Every answer is a whole number, so she types it on the same keypad.
type Question struct {
	// Say is the question, one sentence per item. The sentences are kept
	// apart because many exercises share them.
	Say []string `json:"say"`

	Answer int `json:"answer"`

	// Help explains this step after a wrong answer, another way each time.
	// It has no number that is not already in Say, so it cannot give the
	// answer away.
	Help []string `json:"help"`
}

// askMultiplier asks for the k in a × k = b.
func askMultiplier(a, b int) Question {
	return Question{
		Say:    []string{fmt.Sprintf("Por que número multiplicas o %d para dar %d?", a, b)},
		Answer: b / a,
		Help: []string{
			fmt.Sprintf("Conta de %d em %d até chegares a %d. Quantas vezes contaste?", a, a, b),
			fmt.Sprintf("Desenha no quadro filas de %d, até teres %d. Quantas filas são?", a, b),
		},
	}
}

// askTimes asks for a × b, after an optional lead.
func askTimes(a, b int, lead ...string) Question {
	return Question{
		Say:    append(lead, fmt.Sprintf("Quanto é %d × %d?", a, b)),
		Answer: a * b,
		Help: []string{
			fmt.Sprintf("Faz %d grupos de %d e conta tudo.", a, b),
			fmt.Sprintf("Desenha no quadro %d filas com %d pontos em cada uma. Quantos pontos são?", a, b),
		},
	}
}

// askDivide asks for a ÷ b, which is exact, after an optional lead.
func askDivide(a, b int, lead ...string) Question {
	return Question{
		Say:    append(lead, fmt.Sprintf("Quanto é %d ÷ %d?", a, b)),
		Answer: a / b,
		Help: []string{
			fmt.Sprintf("Pensa na tabuada do %d: %d vezes quanto dá %d?", b, b, a),
			fmt.Sprintf("Reparte %d em %d grupos iguais. Quantos ficam em cada grupo?", a, b),
		},
	}
}

// askPieces asks how many pieces there are after op: a and b more, or a
// with b taken away.
func askPieces(a int, op string, b int, lead ...string) Question {
	if op == minus {
		return Question{
			Say:    append(lead, fmt.Sprintf("Tens %s e tiras %d. Com quantos ficas?", pieces(a), b)),
			Answer: a - b,
			Help: []string{
				fmt.Sprintf("Desenha %s no quadro e risca %d. Conta os que sobraram.", pieces(a), b),
				fmt.Sprintf("Começa no %d e conta %d para trás.", a, b),
			},
		}
	}
	return Question{
		Say:    append(lead, fmt.Sprintf("Tens %s e juntas %d. Com quantos ficas?", pieces(a), b)),
		Answer: a + b,
		Help: []string{
			fmt.Sprintf("Desenha %s no quadro e junta %d. Conta tudo.", pieces(a), b),
			fmt.Sprintf("Começa no %d e conta %d para a frente.", a, b),
		},
	}
}

// askBottom asks for the denominator d of the result.
func askBottom(d int) Question {
	return Question{
		Say:    []string{"Esse número vai para cima.", "E em baixo, que número fica?"},
		Answer: d,
		Help: []string{
			"O número de baixo diz o tamanho dos pedaços. Juntar ou tirar pedaços não muda o tamanho deles.",
			"Olha para as duas frações quando já têm o mesmo número em baixo. É esse que fica.",
		},
	}
}

// pieces writes n pieces, in the singular for one.
func pieces(n int) string {
	if n == 1 {
		return "1 pedaço"
	}
	return fmt.Sprintf("%d pedaços", n)
}

// talkEquivalent completes num/den = ?/den·m.
func talkEquivalent(num, den, m int) []Question {
	return []Question{
		askMultiplier(den, den*m),
		askTimes(num, m, "Agora faz o mesmo em cima."),
	}
}

// talkSimplify takes num·m/den·m down to num/den, one prime factor of m at
// a time.
func talkSimplify(num, den, m int) []Question {
	var talk []Question
	lead := "Os dois números dividem-se por %d."
	for m > 1 {
		p := smallestFactor(m)
		talk = append(talk,
			askDivide(num*m, p, fmt.Sprintf(lead, p)),
			askDivide(den*m, p, "Agora o de baixo."),
		)
		m /= p
		lead = "Ainda dá para simplificar: os dois dividem-se por %d."
	}
	return talk
}

// talkAddSubtract solves x op y, where one denominator is a multiple of the
// other.
func talkAddSubtract(x, y [2]int, op string) []Question {
	d := lcm(x[1], y[1])
	lead := "Os pedaços já são todos do mesmo tamanho."
	var talk []Question
	for _, f := range [][2]int{x, y} {
		if k := d / f[1]; k > 1 {
			q := askMultiplier(f[1], d)
			q.Say = append([]string{fmt.Sprintf("Vamos mudar só o %s, para ter %d em baixo.", termText(f), d)}, q.Say...)
			talk = append(talk, q, askTimes(f[0], k, "Agora faz o mesmo em cima."))
			lead = "Agora os pedaços são todos do mesmo tamanho."
		}
	}
	return append(talk, askPieces(x[0]*(d/x[1]), op, y[0]*(d/y[1]), lead), askBottom(d))
}

// talkThreeTerms solves a level 3 sum over d, which every denominator
// divides.
func talkThreeTerms(terms [][2]int, ops []string, d int) []Question {
	var talk []Question
	for _, t := range terms {
		switch t[1] {
		case d: // already in pieces of the right size
		case 1:
			whole := fmt.Sprintf("O 1 é uma unidade inteira, com %d pedaços.", d)
			if t[0] > 1 {
				whole = fmt.Sprintf("O %d são %d unidades inteiras, cada uma com %d pedaços.", t[0], t[0], d)
			}
			talk = append(talk, askTimes(t[0], d, whole))
		default:
			q := askTimes(t[0], d/t[1], fmt.Sprintf("Para o %s ter %d em baixo, multiplica-se por %d.", termText(t), d, d/t[1]), "Faz o mesmo em cima.")
			talk = append(talk, q)
		}
	}
	total := terms[0][0] * (d / terms[0][1])
	lead := "Agora os pedaços são todos do mesmo tamanho."
	for i, op := range ops {
		n := terms[i+1][0] * (d / terms[i+1][1])
		q := askPieces(total, op, n, lead)
		talk, total = append(talk, q), q.Answer
		lead = "Falta a última parte da conta."
	}
	return append(talk, askBottom(d))
}

// talkQuantity finds num/den of q, and then what is left of q when the
// story asks for it.
func talkQuantity(q, num, den int, remaining bool) []Question {
	part := q / den
	talk := []Question{askDivide(q, den, fmt.Sprintf("Reparte %d em %d partes iguais.", q, den))}
	if num > 1 {
		talk = append(talk, askTimes(num, part, fmt.Sprintf("Precisas de %d dessas partes.", num)))
	}
	if remaining {
		gone := num * part
		talk = append(talk, Question{
			Say:    []string{"Isso é o que já saiu.", fmt.Sprintf("Quanto é %d − %d?", q, gone)},
			Answer: q - gone,
			Help: []string{
				fmt.Sprintf("Começa no %d e conta para a frente até ao %d. Quanto andaste?", gone, q),
				fmt.Sprintf("Faz a conta de subtrair no quadro: %d em cima e %d em baixo.", q, gone),
			},
		})
	}
	return talk
}
