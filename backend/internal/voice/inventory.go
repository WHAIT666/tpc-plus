package voice

import (
	"fmt"
	"slices"

	"github.com/WHAIT666/tpc-plus/backend/internal/engine/exact"
	"github.com/WHAIT666/tpc-plus/backend/internal/feedback"
)

// Inventory returns, sorted, every sentence the app can say for the
// exercises of the first seeds seeds. It fails when one of them cannot be
// spoken.
func Inventory(reg *exact.Registry, seeds uint64) ([]string, error) {
	set := map[string]bool{}
	add := func(written string) error {
		said := Say(written)
		if said == nil {
			return fmt.Errorf("cannot say %q", written)
		}
		for _, s := range said {
			set[s] = true
		}
		return nil
	}

	for _, s := range feedback.Spoken() {
		if err := add(s); err != nil {
			return nil, err
		}
	}
	for _, g := range reg.Generators() {
		for level := 1; level <= g.Levels(); level++ {
			for seed := uint64(1); seed <= seeds; seed++ {
				e, err := g.Generate(seed, level)
				if err != nil {
					return nil, err
				}
				written := []string{e.Clue}
				for _, q := range e.Talk {
					written = append(append(written, q.Say...), q.Help...)
				}
				for _, w := range written {
					if err := add(w); err != nil {
						return nil, fmt.Errorf("%s: %w", e.Ref(), err)
					}
				}
			}
		}
	}

	out := make([]string, 0, len(set))
	for s := range set {
		out = append(out, s)
	}
	slices.Sort(out)
	return out, nil
}
