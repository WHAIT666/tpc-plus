// Package voice turns what the app shows into what it says (ADR-028).
//
// Everything is recorded once, with one voice, so the spoken sentences must
// be a small closed set. Sentences without numbers are said as written.
// Sentences with numbers are said with them when there are few
// combinations, and in general words otherwise: the numbers are on the
// screen anyway.
package voice

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"regexp"
	"strconv"
	"strings"
)

// sentences.txt is the list of what was recorded, one sentence per line.
// `admin voice list` writes it.
//
//go:embed sentences.txt
var recorded string

// Recorded returns every recorded sentence.
func Recorded() []string {
	// A Windows checkout may have CRLF line ends.
	return strings.Split(strings.TrimSpace(strings.ReplaceAll(recorded, "\r", "")), "\n")
}

// ID names the recording of a spoken sentence. It follows from the words,
// so a sentence that changes cannot keep an old recording.
func ID(sentence string) string {
	sum := sha256.Sum256([]byte(sentence))
	return hex.EncodeToString(sum[:8])
}

// rule says how to speak the written sentences that match it.
type rule struct {
	written *regexp.Regexp
	spoken  string // may use $1, $2
	small   int    // when set, only for numbers up to it
}

func on(written, spoken string) rule {
	return rule{written: regexp.MustCompile("^" + written + "$"), spoken: spoken}
}

func upTo(n int, written, spoken string) rule {
	r := on(written, spoken)
	r.small = n
	return r
}

// rules are tried in order; the first match wins.
var rules = []rule{
	// Questions of the guided conversation.
	on(`(Por que número multiplicas o \d+ para dar \d+\?)`, "$1"),
	on(`Quanto é (\d+) × (\d+)\?`, "Quanto é $1 vezes $2?"),
	on(`Quanto é (\d+) ÷ (\d+)\?`, "Quanto é $1 a dividir por $2?"),
	on(`Quanto é \d+ − \d+\?`, "Quanto sobra?"), // hundreds of combinations
	upTo(12, `Tens (\d+) (pedaços?) e (juntas|tiras) (\d+)\. Com quantos ficas\?`, "Tens $1 $2 e $3 $4. Com quantos ficas?"),
	on(`Tens \d+ pedaços? e juntas \d+\. Com quantos ficas\?`, "Junta os pedaços. Com quantos ficas?"),
	on(`Tens \d+ pedaços? e tiras \d+\. Com quantos ficas\?`, "Tira os pedaços. Com quantos ficas?"),
	on(`(Os dois números dividem-se por \d+\.)`, "$1"),
	on(`(Ainda dá para simplificar: os dois dividem-se por \d+\.)`, "$1"),
	on(`Vamos mudar só o \S+, para ter \d+ em baixo\.`, "Vamos mudar só uma das frações, para ficarem com o mesmo número em baixo."),
	on(`O 1 é uma unidade inteira, com \d+ pedaços\.`, "As unidades inteiras também se cortam em pedaços."),
	on(`O \d+ são \d+ unidades inteiras, cada uma com \d+ pedaços\.`, "As unidades inteiras também se cortam em pedaços."),
	on(`Para o \S+ ter \d+ em baixo, multiplica-se por (\d+)\.`, "Para os números de baixo ficarem iguais, multiplica-se por $1."),
	on(`Reparte \d+ em \d+ partes iguais\.`, "Reparte tudo em partes iguais."),
	on(`(Precisas de \d+ dessas partes\.)`, "$1"),

	// Help with a question.
	on(`Conta de \d+ em \d+ até chegares a \d+\.`, "Conta aos saltos até lá chegares."),
	on(`Desenha no quadro filas de \d+, até teres \d+\.`, "Desenha no quadro filas iguais, até teres tudo."),
	on(`Faz \d+ grupos de \d+ e conta tudo\.`, "Faz grupos iguais e conta tudo."),
	on(`Desenha no quadro \d+ filas com \d+ pontos em cada uma\.`, "Desenha no quadro filas de pontos, todas iguais."),
	on(`Pensa na tabuada do (\d+): \d+ vezes quanto dá \d+\?`, "Pensa na tabuada do $1."),
	on(`Reparte \d+ em \d+ grupos iguais\.`, "Reparte tudo em grupos iguais."),
	on(`Desenha \d+ pedaços? no quadro e risca \d+\.`, "Desenha os pedaços no quadro e risca os que tiras."),
	on(`Desenha \d+ pedaços? no quadro e junta \d+\.`, "Desenha os pedaços no quadro e junta os outros."),
	on(`Começa no \d+ e conta \d+ para trás\.`, "Começa no número maior e conta para trás."),
	on(`Começa no \d+ e conta \d+ para a frente\.`, "Começa no primeiro número e conta para a frente."),
	on(`Começa no \d+ e conta para a frente até ao \d+\.`, "Começa no número mais pequeno e conta até ao maior."),
	on(`Faz a conta de subtrair no quadro: \d+ em cima e \d+ em baixo\.`, "Faz a conta de subtrair no quadro, com o número maior em cima."),

	// Clues.
	on(`Quase! \S+ está certo, mas ainda dá para simplificar mais\.`, "Quase! Está certo, mas ainda dá para simplificar mais."),
	on(`Descobre por que número se multiplica o \d+ para dar \d+\.`, "Descobre por que número se multiplicou em baixo."),
	on(`Depois faz o mesmo ao \d+\.`, "Depois faz o mesmo em cima."),
	on(`Procura um número que divida o \d+ e o \d+ ao mesmo tempo\.`, "Procura um número que divida os dois ao mesmo tempo."),
	on(`Multiplica o \d+ e o \d+ pelo mesmo número e procura o resultado nas opções\.`, "Multiplica o de cima e o de baixo pelo mesmo número e procura o resultado nas opções."),
	on(`O \S+ fica como está\.`, "Uma das frações fica como está."),
	on(`Muda só o \S+ para ter \d+ em baixo, e depois (soma|subtrai) só os numeradores\.`, "Muda só a outra, para ficarem com o mesmo número em baixo, e depois $1 só os numeradores."),
	on(`Escreve tudo com denominador \d+\.`, "Escreve tudo com o mesmo denominador."),
	on(`Reparte \d+ em \d+ partes iguais para saberes quanto vale cada parte\.`, "Reparte tudo em partes iguais, para saberes quanto vale cada parte."),
	on(`Depois junta \d+ dessas partes\.`, "Depois junta as partes que a fração pede."),
}

var (
	digit = regexp.MustCompile(`\d`)

	// sentence is a run of text up to its stop. "Quase!" and "Tens … ficas?"
	// stay with what follows, because they are said in one breath.
	sentence = regexp.MustCompile(`(?:Quase! )?(?:Tens \d+ pedaços? e (?:juntas|tiras) \d+\. )?[^.!?]+[.!?]+`)
)

// Say returns the sentences to speak for a text on the screen. It is nil
// when part of the text cannot be spoken, which the tests rule out for
// everything the app offers to read.
func Say(written string) []string {
	var out []string
	for _, s := range sentence.FindAllString(strings.ReplaceAll(written, "\u00a0", " "), -1) {
		spoken, ok := say(strings.TrimSpace(s))
		if !ok {
			return nil
		}
		out = append(out, spoken)
	}
	return out
}

func say(s string) (string, bool) {
	if !digit.MatchString(s) {
		return s, true
	}
	for _, r := range rules {
		m := r.written.FindStringSubmatchIndex(s)
		if m == nil || (r.small > 0 && !allUpTo(s, r.small)) {
			continue
		}
		return string(r.written.ExpandString(nil, r.spoken, s, m)), true
	}
	return "", false
}

var number = regexp.MustCompile(`\d+`)

func allUpTo(s string, n int) bool {
	for _, d := range number.FindAllString(s, -1) {
		if v, err := strconv.Atoi(d); err != nil || v > n {
			return false
		}
	}
	return true
}
