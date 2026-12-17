package tutor

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// aloud rewrites a reply the way a person reads it. A voice service guesses
// how to say "4/12" or a lone "1", and nobody hears the guess before she
// does, so the numbers go as words.
func aloud(text string) string {
	text = strings.ReplaceAll(text, "\u00a0", " ")
	text = strings.ReplaceAll(text, "116 111", "um, um, seis, um, um, um") // SOS Criança
	for range 2 {                                                          // twice: "2 x 3 x 4" shares a number
		text = timesSign.ReplaceAllString(text, "$1 vezes $2")
		text = minusSign.ReplaceAllString(text, "$1 menos $2")
	}

	var b strings.Builder
	last := 0
	for _, m := range numeral.FindAllStringSubmatchIndex(text, -1) {
		b.WriteString(text[last:m[0]])
		b.WriteString(sayNumeral(text, m))
		last = m[1]
	}
	b.WriteString(text[last:])
	return strings.Join(strings.Fields(signs.Replace(b.String())), " ")
}

var (
	timesSign = regexp.MustCompile(`(\d) ?[x×*] ?(\d)`)
	minusSign = regexp.MustCompile(`(\d) ?[-−–] ?(\d)`)
	signs     = strings.NewReplacer("×", " vezes ", "÷", " a dividir por ", "−", " menos ", "+", " mais ", "=", " é igual a ", "<", " menor do que ", ">", " maior do que ")

	// A fraction (also "?/30"), a decimal, or a whole number.
	numeral  = regexp.MustCompile(`(\d+|\?) ?/ ?(\d+)|(\d+),(\d+)|\d+`)
	ordinal  = regexp.MustCompile(`^\.?[ºª]`)
	nextWord = regexp.MustCompile(`^ (\p{L}+)`)
)

func sayNumeral(text string, m []int) string {
	whole, after := text[m[0]:m[1]], text[m[1]:]
	number := func(i int) (int, bool) {
		n, err := strconv.Atoi(text[m[i]:m[i+1]])
		return n, err == nil && n < 10_000
	}
	switch {
	case m[2] >= 0: // fraction
		d, ok := number(4)
		if !ok {
			return whole
		}
		if text[m[2]:m[3]] == "?" {
			return "quantos " + parts(d, true)
		}
		n, ok := number(2)
		if !ok {
			return whole
		}
		return words(n, false) + " " + parts(d, n != 1)
	case m[6] >= 0: // decimal: the places are read as a number, zeros first
		n, ok := number(6)
		digits := text[m[8]:m[9]]
		if !ok {
			return whole
		}
		if len(digits) > 2 { // 3,3571: digit by digit, as in class
			said := words(n, false) + " vírgula"
			for _, d := range digits {
				said += " " + small[d-'0']
			}
			return said
		}
		places, _ := number(8)
		zeros := len(digits) - len(strings.TrimLeft(digits, "0"))
		if places == 0 {
			zeros-- // the last one is said by words
		}
		return words(n, false) + " vírgula " + strings.Repeat("zero ", zeros) + words(places, false)
	}
	n, err := strconv.Atoi(whole)
	if err != nil || n >= 10_000 || ordinal.MatchString(after) {
		return whole
	}
	fem := false
	if w := nextWord.FindStringSubmatch(after); w != nil {
		fem = feminine(strings.ToLower(w[1]))
	}
	return words(n, fem)
}

// parts names the pieces of a fraction: quartos, doze avos.
func parts(d int, plural bool) string {
	names := map[int]string{
		2: "meio", 3: "terço", 4: "quarto", 5: "quinto", 6: "sexto", 7: "sétimo", 8: "oitavo", 9: "nono", 10: "décimo",
		100: "centésimo", 1000: "milésimo",
	}
	name, ok := names[d]
	switch {
	case d < 2:
		return "sobre " + words(d, false)
	case !ok:
		return words(d, false) + " avos"
	case plural:
		return name + "s"
	}
	return name
}

// feminine reports whether a counted thing takes "uma" and "duas". It only
// has to know the things that come up in 5th-grade exercises.
func feminine(noun string) bool {
	if slices.Contains([]string{"parte", "partes", "vez", "vezes", "fração", "frações"}, noun) {
		return true
	}
	if slices.Contains([]string{"dia", "dias", "problema", "problemas", "grama", "gramas", "a", "para", "cada"}, noun) {
		return false
	}
	return strings.HasSuffix(noun, "a") || strings.HasSuffix(noun, "as")
}

var (
	small = []string{
		"zero", "um", "dois", "três", "quatro", "cinco", "seis", "sete", "oito", "nove", "dez",
		"onze", "doze", "treze", "catorze", "quinze", "dezasseis", "dezassete", "dezoito", "dezanove",
	}
	tenWords     = []string{"", "", "vinte", "trinta", "quarenta", "cinquenta", "sessenta", "setenta", "oitenta", "noventa"}
	hundredWords = []string{"", "cento", "duzentos", "trezentos", "quatrocentos", "quinhentos", "seiscentos", "setecentos", "oitocentos", "novecentos"}
)

// words writes n, from 0 to 9999, in European Portuguese.
func words(n int, fem bool) string {
	switch {
	case fem && n == 1:
		return "uma"
	case fem && n == 2:
		return "duas"
	case n < 20:
		return small[n]
	case n < 100:
		return and(tenWords[n/10], n%10, fem)
	case n == 100:
		return "cem"
	case n < 1000:
		h := hundredWords[n/100]
		if fem && n >= 200 {
			h = strings.TrimSuffix(h, "os") + "as"
		}
		return and(h, n%100, fem)
	}
	thousands := "mil"
	if n >= 2000 {
		thousands = words(n/1000, fem) + " mil"
	}
	rest := n % 1000
	if rest > 100 && rest%100 != 0 {
		return thousands + " " + words(rest, fem) // mil duzentos e trinta
	}
	return and(thousands, rest, fem)
}

func and(head string, rest int, fem bool) string {
	if rest == 0 {
		return head
	}
	return head + " e " + words(rest, fem)
}

// length is how many characters a voice service charges for.
func length(text string) int { return utf8.RuneCountInString(text) }
