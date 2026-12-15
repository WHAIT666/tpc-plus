package voice

import (
	"os"
	"path/filepath"
	"regexp"
)

// Store is the directory with the recordings, one <id>.mp3 per sentence.
// The files are not in the repository: the voice is licensed, the code is
// not (ADR-028).
type Store struct{ dir string }

// NewStore returns the store in dir, which may not exist yet.
func NewStore(dir string) *Store { return &Store{dir: dir} }

var id = regexp.MustCompile(`^[0-9a-f]{16}$`)

// File returns the path of a recording, if there is one.
func (s *Store) File(clip string) (string, bool) {
	if s == nil || !id.MatchString(clip) {
		return "", false
	}
	path := filepath.Join(s.dir, clip+".mp3")
	info, err := os.Stat(path)
	return path, err == nil && info.Mode().IsRegular() && info.Size() > 0
}

// Clips returns the recordings that read text aloud, in order. It is nil
// when any of them is missing: half an explanation is worse than none, and
// the app then offers nothing to listen to.
func (s *Store) Clips(text string) []string {
	if s == nil {
		return nil
	}
	var clips []string
	for _, sentence := range Say(text) {
		c := ID(sentence)
		if _, ok := s.File(c); !ok {
			return nil
		}
		clips = append(clips, c)
	}
	return clips
}

// Missing returns the sentences of list without a recording.
func (s *Store) Missing(list []string) []string {
	var out []string
	for _, sentence := range list {
		if _, ok := s.File(ID(sentence)); !ok {
			out = append(out, sentence)
		}
	}
	return out
}
