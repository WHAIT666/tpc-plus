package voice

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/WHAIT666/tpc-plus/backend/internal/engine/exact"
)

// Everything the app can say is on the list of recordings. A new question
// or a reworded hint fails here until it is recorded.
func TestEverythingSaidIsOnTheList(t *testing.T) {
	reg, err := exact.Default()
	if err != nil {
		t.Fatal(err)
	}
	said, err := Inventory(reg, 10_000)
	if err != nil {
		t.Fatal(err)
	}
	list := Recorded()
	if !slices.IsSorted(list) {
		t.Error("sentences.txt is not sorted: write it with `admin voice list`")
	}
	ids := map[string]string{}
	for _, s := range list {
		if other, taken := ids[ID(s)]; taken {
			t.Errorf("%q and %q have the same ID", s, other)
		}
		ids[ID(s)] = s
	}
	for _, s := range said {
		if _, ok := ids[ID(s)]; !ok {
			t.Errorf("%q is not on the list", s)
		}
	}
}

func TestSay(t *testing.T) {
	tests := []struct {
		written string
		want    []string
	}{
		{"Agora faz o mesmo em cima. Quanto é 1 × 2?", []string{"Agora faz o mesmo em cima.", "Quanto é 1 vezes 2?"}},
		{"Quanto é 72\u00a0÷\u00a08?", []string{"Quanto é 72 a dividir por 8?"}},
		{"Tens 5 pedaços e tiras 2. Com quantos ficas?", []string{"Tens 5 pedaços e tiras 2. Com quantos ficas?"}},
		{"Tens 26 pedaços e tiras 3. Com quantos ficas?", []string{"Tira os pedaços. Com quantos ficas?"}},
		{"Isso é o que já saiu. Quanto é 90 − 60?", []string{"Isso é o que já saiu.", "Quanto sobra?"}},
		{"Quase! 6/8 está certo, mas ainda dá para simplificar mais.", []string{"Quase! Está certo, mas ainda dá para simplificar mais."}},
		{"O 5/8 fica como está. A resposta é 3/8.", nil}, // nothing half said
	}
	for _, tt := range tests {
		if got := Say(tt.written); !slices.Equal(got, tt.want) {
			t.Errorf("Say(%q) = %q, want %q", tt.written, got, tt.want)
		}
	}
}

func TestClipsNeedEveryRecording(t *testing.T) {
	dir := t.TempDir()
	s := NewStore(dir)
	text := "Boa! Isso mesmo!"
	write := func(sentence string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, ID(sentence)+".mp3"), []byte("mp3"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	write("Boa!")
	if got := s.Clips(text); got != nil {
		t.Errorf("Clips = %v with one recording missing, want none", got)
	}
	if got := s.Missing([]string{"Boa!", "Isso mesmo!"}); !slices.Equal(got, []string{"Isso mesmo!"}) {
		t.Errorf("Missing = %q", got)
	}
	write("Isso mesmo!")
	if got := s.Clips(text); !slices.Equal(got, []string{ID("Boa!"), ID("Isso mesmo!")}) {
		t.Errorf("Clips = %v", got)
	}
	for _, clip := range []string{"", "../devices", "..%2fdevices", "0123456789abcdeg", "0123456789abcdef0"} {
		if _, ok := s.File(clip); ok {
			t.Errorf("File(%q) found something", clip)
		}
	}
	if (*Store)(nil).Clips("Boa!") != nil {
		t.Error("no store must mean no clips")
	}
}
