package tutor

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/WHAIT666/tpc-plus/backend/internal/engine/exact"
	"github.com/WHAIT666/tpc-plus/backend/internal/grading"
)

type fakeModel struct {
	replies []Reply
	err     error
	prompts []Prompt
}

func (f *fakeModel) Reply(_ context.Context, _, _ string, _ int64, p Prompt) (Reply, error) {
	f.prompts = append(f.prompts, p)
	if f.err != nil {
		return Reply{}, f.err
	}
	r := f.replies[min(len(f.prompts), len(f.replies))-1]
	r.Usage = Usage{Input: 1000, Output: 200}
	return r, nil
}

func exercise(t *testing.T, skill string, level int, match func(exact.Exercise) bool) exact.Exercise {
	t.Helper()
	reg, err := exact.Default()
	if err != nil {
		t.Fatal(err)
	}
	g, err := reg.Generator(skill)
	if err != nil {
		t.Fatal(err)
	}
	for seed := uint64(1); seed < 200_000; seed++ {
		e, err := g.Generate(seed, level)
		if err != nil {
			t.Fatal(err)
		}
		if match(e) {
			return e
		}
	}
	t.Fatal("no such exercise")
	return exact.Exercise{}
}

// fiveEighths is 5/8 − 1/4, whose answer is 3/8.
func fiveEighths(t *testing.T) exact.Exercise {
	return exercise(t, exact.SkillAddSubtractFractions, 2, func(e exact.Exercise) bool { return e.Prompt == "Calcula: 5/8 − 1/4" })
}

func newTutor(t *testing.T, m Model) (*Tutor, *Store, *time.Time) {
	t.Helper()
	store := NewStore(t.TempDir())
	if err := store.Save(Settings{On: true, Model: "claude-opus-5-5", MonthlyUSD: 5}); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveKey("sk-ant-test"); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 18, 17, 0, 0, 0, time.UTC)
	return New(store, m, nil, func() time.Time { return now }, time.UTC), store, &now
}

func TestReveals(t *testing.T) {
	sub := fiveEighths(t)
	quantity := exercise(t, exact.SkillFractionOfQuantity, 2, func(e exact.Exercise) bool { return e.Prompt == "Calcula: 3/5 de 40" })
	choice := exercise(t, exact.SkillEquivalentFractions, 3, func(e exact.Exercise) bool { return e.Options[1].Correct })
	right := choice.Options[1].Text

	compare := exercise(t, exact.SkillCompareFractions, 3, func(e exact.Exercise) bool { return e.Prompt == "Completa com <, > ou =: 1/2 ? 2/5" })
	one := exercise(t, exact.SkillCompareFractions, 1, func(e exact.Exercise) bool { return e.Prompt == "Completa com <, > ou =: 7/11 ? 1" })
	round := exercise(t, exact.SkillRound, 2, func(e exact.Exercise) bool { return strings.HasPrefix(e.Prompt, "Arredonda 3,35") })

	tests := []struct {
		e    exact.Exercise
		text string
		want bool
	}{
		{compare, "O 1/2 é maior do que 2/5.", true},
		{compare, "Um meio é maior.", true},
		{compare, "O sinal é >.", true},
		{compare, "As frações 1/2 e 2/5 são iguais.", true},
		{compare, "O 1/2 é igual a 5/10. Que número fica em cima nos 2/5?", false},
		{compare, "Por exemplo, 3/4 é maior do que 1/4, porque tem mais pedaços.", false},
		{compare, "Números maiores não querem dizer fração maior.", false},
		{compare, "Qual é maior, 1/2 ou 2/5?", false},
		{one, "Os 7/11 são menores, e o sinal é menor.", true},
		{one, "Uma unidade inteira são 11 pedaços. Tens 7: chega?", false},
		{round, "Fica 3,4.", true},
		{round, "É três vírgula quatro!", true},
		{round, "O algarismo das décimas é o 3. O que vem a seguir?", false},
		{round, "Em 2,71 às décimas fica 2,7. E no teu?", false},
		{sub, "A resposta é 3/8.", true},
		{sub, "Fica três oitavos!", true},
		{sub, "Também podes escrever 6/16.", true},
		{sub, "Cinco menos dois dá três.", true},
		{sub, "Ficas com 3 pedaços, não é?", true},
		{sub, "O 1/4 é o mesmo que 2/8. Agora, se tens 5 pedaços e tiras 2, quantos ficam?", false},
		{sub, "O 5/8 fica como está. Por que número multiplicas o 4 para dar 8?", false},
		{quantity, "Dá 24.", true},
		{quantity, "São vinte e quatro.", true},
		{quantity, "Cada parte vale 8. Quanto é 3 vezes 8?", false},
		{choice, "É a " + right + ".", true},
		{choice, "Escolhe a opção 2.", true},
		{choice, "Experimenta multiplicar o de cima e o de baixo pelo mesmo número.", false},
	}
	for _, tt := range tests {
		if got := Reveals(tt.e, tt.text); got != tt.want {
			t.Errorf("%s: Reveals(%q) = %v, want %v", tt.e.Prompt, tt.text, got, tt.want)
		}
	}
}

// The worked steps end with the answer, and the guides never have it: for
// every skill and level the filter must tell one from the other.
func TestRevealsKnowsEveryExercise(t *testing.T) {
	reg, err := exact.Default()
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range reg.Generators() {
		for level := 1; level <= g.Levels(); level++ {
			missed, held, n := 0, 0, 0
			for seed := uint64(1); seed <= 3000; seed++ {
				e, err := g.Generate(seed, level)
				if err != nil {
					t.Fatal(err)
				}
				answer := ""
				if e.Kind == grading.KindChoice {
					for _, o := range e.Options {
						if o.Correct {
							answer = o.Text
						}
					}
				} else {
					answer = e.Answer.RatString()
				}
				if e.Kind == grading.KindDecimal {
					answer, _ = grading.Format(e.Answer, e.Kind)
				}
				n++
				inPrompt := strings.Contains(e.Prompt, answer)
				if !Reveals(e, "A resposta é "+answer+".") && !inPrompt {
					missed++
				}
				if Reveals(e, e.Clue) {
					held++
				}
			}
			if missed > 0 || held > 0 {
				t.Errorf("%s level %d: %d answers let through, %d clues held back, of %d", g.SkillID(), level, missed, held, n)
			}
		}
	}
}

func TestAnswer(t *testing.T) {
	e := fiveEighths(t)
	ok := Reply{Text: "O 5/8 fica como está. Por que número multiplicas o 4 para dar 8?"}
	leak := Reply{Text: "É 3/8."}
	ask := Question{Device: "d_1", Session: "s_1", Position: 1, Exercise: e, Tried: []string{"4/4"}, Text: "  o que faço com   os 5/8? liga 912 345 678 ou a@b.pt "}

	t.Run("a good reply", func(t *testing.T) {
		m := &fakeModel{replies: []Reply{ok}}
		tu, store, _ := newTutor(t, m)
		got, err := tu.Answer(context.Background(), ask)
		if err != nil || got.Text != ok.Text {
			t.Fatalf("Answer = %q, %v", got, err)
		}
		p := m.prompts[0]
		if p.Ask != "o que faço com os 5/8? liga […] ou […]" {
			t.Errorf("sent %q: personal data must stay here", p.Ask)
		}
		if strings.Contains(p.System+p.Ask, "d_1") || strings.Contains(p.System+p.Ask, "s_1") {
			t.Error("the prompt says which device is asking")
		}
		if !strings.Contains(p.System, e.Prompt) || !strings.Contains(p.System, "4/4") {
			t.Errorf("the prompt lacks the exercise or her answer: %s", p.System)
		}
		spent, err := store.Spent(time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC))
		if err != nil || math.Abs(spent-0.008) > 1e-9 {
			t.Errorf("spent %v, %v; want 1000 × $4 + 200 × $20 per million", spent, err)
		}

		// The next question about the same exercise remembers this one.
		ask.Text = "e depois?"
		if _, err := tu.Answer(context.Background(), ask); err != nil {
			t.Fatal(err)
		}
		if turns := m.prompts[1].Turns; len(turns) != 1 || turns[0].Reply != ok.Text {
			t.Errorf("remembered %+v", turns)
		}
	})

	t.Run("a leak is asked again", func(t *testing.T) {
		m := &fakeModel{replies: []Reply{leak, ok}}
		tu, _, _ := newTutor(t, m)
		if got, err := tu.Answer(context.Background(), ask); err != nil || got.Text != ok.Text || len(m.prompts) != 2 {
			t.Errorf("Answer = %q, %v after %d calls", got, err, len(m.prompts))
		}
	})

	t.Run("a second leak never reaches her", func(t *testing.T) {
		m := &fakeModel{replies: []Reply{leak, leak}}
		tu, store, _ := newTutor(t, m)
		got, err := tu.Answer(context.Background(), ask)
		if err != nil || !strings.Contains(got.Text, e.Clue) || Reveals(e, got.Text) {
			t.Errorf("Answer = %q, %v; want the clue", got, err)
		}
		log, _ := store.Entries()
		if len(log) != 1 || log[0].Result != "held back" || math.Abs(log[0].USD-0.016) > 1e-9 {
			t.Errorf("log = %+v; both calls cost money", log)
		}
	})

	t.Run("a refusal sends her to an adult", func(t *testing.T) {
		tu, _, _ := newTutor(t, &fakeModel{replies: []Reply{{Refused: true}}})
		if got, err := tu.Answer(context.Background(), ask); err != nil || !strings.Contains(got.Text, "adulto") {
			t.Errorf("Answer = %q, %v", got, err)
		}
	})

	t.Run("a failed call keeps its worst cost", func(t *testing.T) {
		tu, store, now := newTutor(t, &fakeModel{err: errors.New("no network")})
		if _, err := tu.Answer(context.Background(), ask); err == nil {
			t.Fatal("no error")
		}
		if spent, _ := store.Spent(*now); spent != worst("claude-opus-5-5") {
			t.Errorf("spent %v, want the worst case: the call may have been charged", spent)
		}
	})

	t.Run("bad questions", func(t *testing.T) {
		m := &fakeModel{replies: []Reply{ok}}
		tu, _, _ := newTutor(t, m)
		for _, text := range []string{"", "   ", strings.Repeat("a", MaxQuestion+1)} {
			q := ask
			q.Text = text
			if _, err := tu.Answer(context.Background(), q); !errors.Is(err, ErrBadQuestion) {
				t.Errorf("question of %d characters: %v", len(text), err)
			}
		}
		if len(m.prompts) > 0 {
			t.Error("a bad question was sent")
		}
	})
}

// The month can never cost more than the limit, whatever happens.
func TestTheLimitHolds(t *testing.T) {
	m := &fakeModel{replies: []Reply{{Text: "Pensa na tabuada do 4."}}}
	tu, store, now := newTutor(t, m)
	limit := 0.2
	if err := store.Save(Settings{On: true, Model: "claude-opus-5-5", MonthlyUSD: limit}); err != nil {
		t.Fatal(err)
	}
	q := Question{Device: "d_1", Session: "s_1", Position: 1, Exercise: fiveEighths(t), Text: "não percebo"}
	var err error
	for range 100 {
		if _, err = tu.Answer(context.Background(), q); err != nil {
			break
		}
	}
	if !errors.Is(err, ErrUnavailable) || tu.Available() {
		t.Fatalf("stopped with %v, available %v", err, tu.Available())
	}
	if spent, _ := store.Spent(*now); spent > limit {
		t.Errorf("spent %v, over the limit of %v", spent, limit)
	}

	*now = now.AddDate(0, 1, 0)
	if !tu.Available() {
		t.Error("a new month must start again from zero")
	}
}

func TestOffUntilAnAdultTurnsItOn(t *testing.T) {
	store := NewStore(t.TempDir())
	tu := New(store, &fakeModel{}, nil, time.Now, time.UTC)
	if tu.Available() || (*Tutor)(nil).Available() {
		t.Error("available without settings")
	}
	if err := store.Save(Settings{On: true, Model: "claude-opus-5-5", MonthlyUSD: 5}); err != nil {
		t.Fatal(err)
	}
	if tu.Available() {
		t.Error("available without a key")
	}
	if err := store.SaveKey("\ufeffsk-ant-abc\r\n"); err != nil || store.Key() != "sk-ant-abc" {
		t.Errorf("key = %q, %v", store.Key(), err)
	}
	if !tu.Available() {
		t.Error("not available with key and settings")
	}
	for _, key := range []string{"", "abc", "sk-ant-a b"} {
		if store.SaveKey(key) == nil {
			t.Errorf("SaveKey(%q) was accepted", key)
		}
	}
	if store.Save(Settings{On: true, Model: "gpt", MonthlyUSD: 5}) == nil || store.Save(Settings{On: true, Model: "claude-opus-5-5", MonthlyUSD: 500}) == nil {
		t.Error("bad settings were accepted")
	}
}

func TestADailyLimitPerDevice(t *testing.T) {
	tu, _, now := newTutor(t, &fakeModel{replies: []Reply{{Text: "Pensa na tabuada do 4."}}})
	q := Question{Device: "d_1", Session: "s_1", Position: 1, Exercise: fiveEighths(t), Text: "não percebo"}
	for range perDay {
		if _, err := tu.Answer(context.Background(), q); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := tu.Answer(context.Background(), q); !errors.Is(err, ErrTooMany) {
		t.Errorf("question %d: %v", perDay+1, err)
	}
	*now = now.AddDate(0, 0, 1)
	if _, err := tu.Answer(context.Background(), q); err != nil {
		t.Errorf("the next day: %v", err)
	}
}

func TestForgetKeepsTheCost(t *testing.T) {
	tu, store, now := newTutor(t, &fakeModel{replies: []Reply{{Text: "Pensa na tabuada do 4."}}})
	q := Question{Device: "d_1", Session: "s_1", Position: 1, Exercise: fiveEighths(t), Text: "segredo"}
	if _, err := tu.Answer(context.Background(), q); err != nil {
		t.Fatal(err)
	}
	before, _ := store.Spent(*now)
	if n, err := store.Forget(now.Add(time.Hour)); n != 1 || err != nil {
		t.Fatalf("Forget = %d, %v", n, err)
	}
	if raw, _ := os.ReadFile(store.logPath()); strings.Contains(string(raw), "segredo") || strings.Contains(string(raw), "tabuada") {
		t.Errorf("the words are still there: %s", raw)
	}
	if after, _ := store.Spent(*now); after != before {
		t.Errorf("spent %v after, %v before", after, before)
	}
}

// Nobody has to remember to erase them.
func TestOldWordsGoAwayByThemselves(t *testing.T) {
	tu, store, now := newTutor(t, &fakeModel{replies: []Reply{{Text: "Pensa na tabuada do 4."}}})
	q := Question{Device: "d_1", Session: "s_1", Position: 1, Exercise: fiveEighths(t), Text: "primeira"}
	if _, err := tu.Answer(context.Background(), q); err != nil {
		t.Fatal(err)
	}
	*now = now.AddDate(0, 0, 31)
	q.Text = "segunda"
	if _, err := tu.Answer(context.Background(), q); err != nil {
		t.Fatal(err)
	}
	log, err := store.Entries()
	if err != nil || len(log) != 2 || log[0].Question != "" || log[0].Reply != "" || log[1].Question != "segunda" {
		t.Errorf("log = %+v, %v", log, err)
	}
}

// The request the API gets, and how its replies are read.
func TestClaude(t *testing.T) {
	var got struct {
		Model        string                  `json:"model"`
		MaxTokens    int                     `json:"max_tokens"`
		OutputConfig struct{ Effort string } `json:"output_config"`
		System       []struct{ Text string }
		Messages     []struct {
			Role    string
			Content []struct{ Text string }
		}
	}
	reply := `{"id":"msg_1","type":"message","role":"assistant","model":"claude-opus-5-5","stop_reason":"end_turn",
		"content":[{"type":"thinking","thinking":"","signature":"x"},{"type":"text","text":"Olá!"}],"usage":{"input_tokens":10,"output_tokens":5}}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer sk-ant-test" {
			t.Error("the key is not in the request")
		}
		body, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(body, &got); err != nil {
			t.Error(err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, reply)
	}))
	defer srv.Close()

	c := Claude{BaseURL: srv.URL}
	p := Prompt{System: "regras", Turns: []Turn{{"a?", "b"}}, Ask: "c?"}
	r, err := c.Reply(context.Background(), "sk-ant-test", "claude-opus-5-5", 2000, p)
	if err != nil || r.Text != "Olá!" || r.Refused || r.Usage != (Usage{Input: 10, Output: 5}) {
		t.Fatalf("Reply = %+v, %v", r, err)
	}
	if got.Model != "claude-opus-5-5" || got.MaxTokens != 2000 || got.OutputConfig.Effort != "low" || got.System[0].Text != "regras" {
		t.Errorf("request = %+v", got)
	}
	if len(got.Messages) != 3 || got.Messages[1].Role != "assistant" || got.Messages[2].Content[0].Text != "c?" {
		t.Errorf("messages = %+v", got.Messages)
	}

	reply = strings.Replace(reply, `"end_turn"`, `"refusal"`, 1)
	if r, err = c.Reply(context.Background(), "sk-ant-test", "claude-opus-5-5", 2000, p); err != nil || !r.Refused {
		t.Errorf("refusal: %+v, %v", r, err)
	}
	reply = strings.Replace(reply, `"refusal"`, `"max_tokens"`, 1)
	if r, err = c.Reply(context.Background(), "sk-ant-test", "claude-opus-5-5", 2000, p); err != nil || r.Text != "" {
		t.Errorf("a reply cut in the middle: %+v, %v", r, err)
	}
}
