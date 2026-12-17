package exact

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestRefRoundTrip(t *testing.T) {
	reg, err := Default()
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range reg.Generators() {
		for level := 1; level <= g.Levels(); level++ {
			for _, seed := range []uint64{0, 1, 812, 1<<64 - 1} {
				e, err := g.Generate(seed, level)
				if err != nil {
					t.Fatal(err)
				}

				s := e.Ref().String()
				ref, err := ParseRef(s)
				if err != nil {
					t.Fatalf("ParseRef(%q): %v", s, err)
				}
				again, err := reg.Regenerate(ref)
				if err != nil {
					t.Fatalf("Regenerate(%q): %v", s, err)
				}
				if !reflect.DeepEqual(again, e) {
					t.Errorf("Regenerate(%q) = %+v, want %+v", s, again, e)
				}
			}
		}
	}
}

func TestRefString(t *testing.T) {
	r := Ref{SkillID: SkillEquivalentFractions, Version: 1, Level: 3, Seed: 812}
	if got, want := r.String(), "mat.fracoes_equivalentes@1:3:812"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}

func TestParseRefRejects(t *testing.T) {
	for _, s := range []string{
		"",
		"mat.fracoes_equivalentes",
		"mat.fracoes_equivalentes@1:3",
		"mat.fracoes_equivalentes@1:3:-1",
		"mat.fracoes_equivalentes@1:3:18446744073709551616", // 2^64
		"MAT.x@1:1:1",
		"mat.fracoes_equivalentes@1:3:812 ",
		"mat.fracoes_equivalentes@99999:3:812",
		strings.Repeat("a", 300),
	} {
		if _, err := ParseRef(s); !errors.Is(err, ErrBadRef) {
			t.Errorf("ParseRef(%q) error = %v, want %v", s, err, ErrBadRef)
		}
	}
}

func TestRegenerateFailures(t *testing.T) {
	reg, err := Default()
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		ref  Ref
		want error
	}{
		{Ref{SkillID: "mat.nao_existe", Version: 1, Level: 1}, ErrUnknownSkill},
		{Ref{SkillID: SkillEquivalentFractions, Version: equivalentFractions{}.Version() + 1, Level: 1}, ErrVersionGone},
		// Version 1 had "Escreve a fração irredutível" at level 2; it is retired.
		{Ref{SkillID: SkillEquivalentFractions, Version: 1, Level: 2}, ErrVersionGone},
		{Ref{SkillID: SkillAddSubtractFractions, Version: 1, Level: 3}, ErrVersionGone},
		{Ref{SkillID: SkillEquivalentFractions, Version: equivalentFractions{}.Version(), Level: 9}, ErrUnknownLevel},
	}
	for _, tt := range tests {
		if _, err := reg.Regenerate(tt.ref); !errors.Is(err, tt.want) {
			t.Errorf("Regenerate(%s) error = %v, want %v", tt.ref, err, tt.want)
		}
	}
}

func TestEveryGeneratorDescribesEachLevel(t *testing.T) {
	reg, err := Default()
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range reg.Generators() {
		if g.Title() == "" {
			t.Errorf("%s has no title", g.SkillID())
		}
		if got := len(g.LevelDescriptions()); got != g.Levels() {
			t.Errorf("%s: %d level descriptions for %d levels", g.SkillID(), got, g.Levels())
		}
	}
}

func TestGeneratorsKeepTeachingOrder(t *testing.T) {
	reg, err := Default()
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, g := range reg.Generators() {
		got = append(got, g.SkillID())
	}
	want := []string{SkillEquivalentFractions, SkillCompareFractions, SkillAddSubtractFractions, SkillFractionOfQuantity, SkillRound}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Generators() order = %v, want %v", got, want)
	}
}
