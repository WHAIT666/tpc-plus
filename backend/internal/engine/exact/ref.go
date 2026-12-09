package exact

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
)

var (
	// ErrBadRef is returned for text that is not an exercise reference.
	ErrBadRef = errors.New("not an exercise reference")

	// ErrVersionGone is returned when a reference names a generator version
	// that no longer exists, so the exercise cannot be reproduced.
	ErrVersionGone = errors.New("generator version no longer exists")
)

// Ref identifies one exercise exactly: skill@version:level:seed
// (ADR-022). The server regenerates the exercise from it to grade an
// answer, so the answer never has to leave the server.
type Ref struct {
	SkillID string
	Version int
	Level   int
	Seed    uint64
}

// refPattern matches the ExerciseRef pattern in api/openapi.yaml; numbers
// are bounded so they always parse.
var refPattern = regexp.MustCompile(`^([a-z]+\.[a-z_]+)@([0-9]{1,4}):([0-9]{1,4}):([0-9]{1,20})$`)

// Ref returns the exercise's reference.
func (e Exercise) Ref() Ref {
	return Ref{SkillID: e.SkillID, Version: e.Version, Level: e.Level, Seed: e.Seed}
}

// String writes the reference as skill@version:level:seed.
func (r Ref) String() string {
	return fmt.Sprintf("%s@%d:%d:%d", r.SkillID, r.Version, r.Level, r.Seed)
}

// ParseRef reads a reference written by Ref.String.
func ParseRef(s string) (Ref, error) {
	m := refPattern.FindStringSubmatch(s)
	if m == nil {
		return Ref{}, fmt.Errorf("parse ref %q: %w", s, ErrBadRef)
	}
	version, _ := strconv.Atoi(m[2]) // at most 4 digits
	level, _ := strconv.Atoi(m[3])
	seed, err := strconv.ParseUint(m[4], 10, 64)
	if err != nil {
		return Ref{}, fmt.Errorf("parse ref %q: seed: %w", s, ErrBadRef)
	}
	return Ref{SkillID: m[1], Version: version, Level: level, Seed: seed}, nil
}

// Regenerate rebuilds the exercise a reference names. It fails with
// ErrUnknownSkill, ErrVersionGone or ErrUnknownLevel.
func (r *Registry) Regenerate(ref Ref) (Exercise, error) {
	g, err := r.Generator(ref.SkillID)
	if err != nil {
		return Exercise{}, err
	}
	if ref.Version != g.Version() {
		return Exercise{}, fmt.Errorf("regenerate %s: have version %d: %w", ref, g.Version(), ErrVersionGone)
	}
	return g.Generate(ref.Seed, ref.Level)
}
