package tutor

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// ErrNoClip is returned when there is no such reply to read to this device.
var ErrNoClip = errors.New("no such clip")

// ErrRejected marks a call that the voice service turned down, and so did
// not charge.
var ErrRejected = errors.New("rejected by the voice service")

// Speaker reads a text aloud. ElevenLabs is the real one.
type Speaker interface {
	Speak(ctx context.Context, key, text string) (mp3 []byte, err error)
}

const (
	// speechPrice is in US dollars per character. Checked 2026-12-16.
	speechPrice = 0.08 / 1000

	// maxAloud is the longest reply that can be read, in characters. Three
	// short sentences are about 300.
	maxAloud = 1200

	// speakTimeout is for one reading.
	speakTimeout = 30 * time.Second
)

func speechCost(aloud string) float64 { return float64(length(aloud)) * speechPrice }

// canSpeak reports whether a reply could be read now, within the month's
// limit. The limit is separate from the questions': when the voice runs out,
// she can still ask and read.
func (t *Tutor) canSpeak(reply string) bool {
	said := aloud(reply)
	if t.speaker == nil || said == "" || length(said) > maxAloud {
		return false
	}
	s, err := t.store.Settings()
	if err != nil || !s.Speak || t.store.VoiceKey() == "" {
		return false
	}
	spent, err := t.store.SpentOnVoice(t.now().In(t.loc))
	return err == nil && spent+speechCost(said) <= s.VoiceUSD
}

// Speak returns the recording of a reply that device was given. It is made
// the first time she asks to listen, and kept, so each reply is paid once
// and only when it is wanted (ADR-030).
func (t *Tutor) Speak(ctx context.Context, device, clip string) ([]byte, error) {
	if t == nil {
		return nil, ErrNoClip
	}
	t.mu.Lock()
	defer t.mu.Unlock()

	log, err := t.store.Entries()
	if err != nil {
		return nil, err
	}
	var entry *Entry
	for i := range log {
		if log[i].ID == clip && log[i].Device == device && log[i].Reply != "" {
			entry = &log[i]
		}
	}
	if entry == nil {
		return nil, ErrNoClip // the clip is a path only after this: it is an ID of ours
	}
	mp3, err := os.ReadFile(t.store.spokenPath(clip))
	if err == nil || !errors.Is(err, os.ErrNotExist) {
		return mp3, err
	}
	if !t.canSpeak(entry.Reply) {
		return nil, ErrUnavailable
	}

	// As with the questions: the cost is written before the call.
	said := aloud(entry.Reply)
	before := entry.VoiceUSD
	entry.VoiceUSD += speechCost(said)
	if err := t.store.Append(*entry); err != nil {
		return nil, err
	}
	// Paid for once asked: it is finished and kept even if she moves on.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), speakTimeout)
	defer cancel()
	mp3, err = t.speaker.Speak(ctx, t.store.VoiceKey(), said)
	if errors.Is(err, ErrRejected) {
		entry.VoiceUSD = before
		if err := t.store.Append(*entry); err != nil {
			return nil, err
		}
	}
	if err != nil {
		return nil, fmt.Errorf("speak: %w", err)
	}
	return mp3, t.store.saveSpoken(clip, mp3)
}

func (s *Store) spokenPath(id string) string { return filepath.Join(s.dir, "spoken", id+".mp3") }

func (s *Store) saveSpoken(id string, mp3 []byte) error {
	path := s.spokenPath(id)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return s.replace(path, mp3)
}
