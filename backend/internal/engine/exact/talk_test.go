package exact_test

import (
	"math/big"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/WHAIT666/tpc-plus/backend/internal/engine/exact"
	"github.com/WHAIT666/tpc-plus/backend/internal/grading"
)

// Answering every question leads to the answer of the exercise, for every
// seed: the last number, or the last two as a fraction.
func TestTalksLeadToTheAnswer(t *testing.T) {
	sentences := map[string]bool{}
	forEachTalk(t, func(e exact.Exercise) {
		n := len(e.Talk)
		if n < 1 || n > 7 {
			t.Fatalf("%s: %q has %d questions", e.Ref(), e.Prompt, n)
		}
		last := big.NewRat(int64(e.Talk[n-1].Answer), 1)
		if e.Kind == grading.KindFraction {
			top, bottom := int64(e.Talk[n-2].Answer), int64(e.Talk[n-1].Answer)
			last = big.NewRat(top, bottom)
			if e.RequireIrreducible && oracleGCD(top, bottom) != 1 {
				t.Fatalf("%s: %q ends in %d/%d, which is not simplified", e.Ref(), e.Prompt, top, bottom)
			}
		}
		if e.Kind == grading.KindDecimal {
			// Rounding: the conversation ends in the digit that she then
			// writes as the last one of the number.
			if want := answerText(e); !strings.HasSuffix(want, last.RatString()) {
				t.Fatalf("%s: %q ends in %v, want %s", e.Ref(), e.Prompt, last, want)
			}
		} else if last.Cmp(e.Answer) != 0 {
			t.Fatalf("%s: %q ends in %v, want %v", e.Ref(), e.Prompt, last, e.Answer)
		}
		for _, q := range e.Talk {
			for _, s := range q.Say {
				sentences[s] = true
			}
		}
	})
	chars := 0
	for s := range sentences {
		chars += utf8.RuneCountInString(s)
	}
	t.Logf("%d different sentences, %d characters to record", len(sentences), chars)
}

// Help brings in no new number, so it cannot contain the answer, and each
// question has more than one way to explain it.
func TestHelpGivesNothingAway(t *testing.T) {
	forEachTalk(t, func(e exact.Exercise) {
		for _, q := range e.Talk {
			say := strings.Join(q.Say, " ")
			if !strings.HasSuffix(say, "?") || strings.Contains(say, "%!") || utf8.RuneCountInString(say) > 130 {
				t.Fatalf("%s: bad question %q", e.Ref(), say)
			}
			if q.Answer < 1 || q.Answer > 999 {
				t.Fatalf("%s: %q has the answer %d", e.Ref(), say, q.Answer)
			}
			if len(q.Help) < 2 || q.Help[0] == q.Help[1] {
				t.Fatalf("%s: %q has no second explanation: %q", e.Ref(), say, q.Help)
			}
			known := number.FindAllString(say, -1)
			for _, h := range q.Help {
				for _, n := range number.FindAllString(h, -1) {
					if !slices.Contains(known, n) {
						t.Fatalf("%s: help %q brings %s into %q", e.Ref(), h, n, say)
					}
				}
			}
		}
	})
}

// forEachTalk visits every generated exercise; only choices have no talk.
func forEachTalk(t *testing.T, check func(exact.Exercise)) {
	t.Helper()
	reg, err := exact.Default()
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range reg.Generators() {
		for level := 1; level <= g.Levels(); level++ {
			forEachSeed(t, g.SkillID(), level, func(e exact.Exercise) {
				if e.Kind == grading.KindChoice {
					if len(e.Talk) > 0 {
						t.Fatalf("%s: a choice has a talk", e.Ref())
					}
					return
				}
				check(e)
			})
		}
	}
}
