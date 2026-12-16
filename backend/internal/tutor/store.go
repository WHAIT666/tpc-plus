package tutor

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Settings are what an adult chooses with `admin tutor`.
type Settings struct {
	On         bool    `json:"on"`
	Model      string  `json:"model"`
	MonthlyUSD float64 `json:"monthly_usd"`

	// Speak lets her listen to the replies, within its own limit (ADR-030).
	Speak    bool    `json:"speak"`
	VoiceUSD float64 `json:"voice_usd"`
}

// defaults: off, until her parents agree.
var defaults = Settings{On: false, Model: "claude-opus-5-5", MonthlyUSD: 5, Speak: false, VoiceUSD: 6}

// Entry is one question. The log is about a child: it stays on the server,
// readable only by the service, for the adults who look after her.
type Entry struct {
	ID       string    `json:"id"`
	Time     time.Time `json:"t"`
	Device   string    `json:"device"`
	Session  string    `json:"session"`
	Position int       `json:"position"`
	Ref      string    `json:"ref"`
	Question string    `json:"question"`
	Reply    string    `json:"reply,omitempty"`
	Result   string    `json:"result"`
	Model    string    `json:"model"`
	Usage    Usage     `json:"usage"`
	USD      float64   `json:"usd"`
	VoiceUSD float64   `json:"voice_usd,omitempty"`
}

// Store keeps the settings, the API key and the log in files in a
// directory. It reads them on every use, so `admin tutor` needs no restart.
type Store struct{ dir string }

// NewStore returns the store in dir.
func NewStore(dir string) *Store { return &Store{dir: dir} }

func (s *Store) settingsPath() string { return filepath.Join(s.dir, "tutor.json") }
func (s *Store) keyPath() string      { return filepath.Join(s.dir, "tutor.key") }
func (s *Store) voiceKeyPath() string { return filepath.Join(s.dir, "voice.key") }
func (s *Store) logPath() string      { return filepath.Join(s.dir, "tutor.jsonl") }

// Settings returns the current settings.
func (s *Store) Settings() (Settings, error) {
	out := defaults
	b, err := os.ReadFile(s.settingsPath())
	if errors.Is(err, os.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return Settings{}, err
	}
	if err := json.Unmarshal(b, &out); err != nil {
		return Settings{}, fmt.Errorf("tutor settings: %w", err)
	}
	return out, out.check()
}

func (c Settings) check() error {
	if _, ok := prices[c.Model]; !ok {
		return fmt.Errorf("tutor settings: unknown model %q", c.Model)
	}
	for _, limit := range []float64{c.MonthlyUSD, c.VoiceUSD} {
		if limit < 0 || limit > 50 {
			return fmt.Errorf("tutor settings: monthly limit %.2f, want 0 to 50 dollars", limit)
		}
	}
	return nil
}

// Save stores the settings.
func (s *Store) Save(c Settings) error {
	if err := c.check(); err != nil {
		return err
	}
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return s.replace(s.settingsPath(), b)
}

// Key returns the Claude API key, or "" when there is none.
func (s *Store) Key() string { return readKey(s.keyPath()) }

// VoiceKey returns the ElevenLabs API key, or "" when there is none.
func (s *Store) VoiceKey() string { return readKey(s.voiceKeyPath()) }

func readKey(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// cleanKey drops what comes with a pasted key: spaces, line ends and the
// byte order mark PowerShell may add.
func cleanKey(key string) string { return strings.Trim(strings.TrimSpace(key), "\ufeff") }

// SaveVoiceKey stores the ElevenLabs API key.
func (s *Store) SaveVoiceKey(key string) error {
	key = cleanKey(key)
	if len(key) < 20 || strings.ContainsAny(key, " \t\r\n") || strings.HasPrefix(key, "sk-ant-") {
		return errors.New("that does not look like an ElevenLabs API key")
	}
	return s.replace(s.voiceKeyPath(), []byte(key+"\n"))
}

// SaveKey stores the Claude API key.
func (s *Store) SaveKey(key string) error {
	key = cleanKey(key)
	if !strings.HasPrefix(key, "sk-ant-") || strings.ContainsAny(key, " \t\r\n") {
		return errors.New("that does not look like an API key (sk-ant-…)")
	}
	return s.replace(s.keyPath(), []byte(key+"\n"))
}

// replace writes a file only the service can read, all or nothing.
func (s *Store) replace(path string, b []byte) error {
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(s.dir, filepath.Base(path)+".*") // 0600
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(f.Name()) }() // gone already when the rename worked
	if _, err := f.Write(b); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

// Append writes e to the log. A second entry with the same ID replaces the
// first when the log is read.
func (s *Store) Append(e Entry) error {
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(s.logPath(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("tutor log: %w", err)
	}
	if _, err := f.Write(append(b, '\n')); err != nil {
		_ = f.Close()
		return fmt.Errorf("tutor log: %w", err)
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return fmt.Errorf("tutor log: %w", err)
	}
	return f.Close()
}

// Entries returns the log, oldest first. A line that cannot be read is an
// error: skipping it would hide what it cost.
func (s *Store) Entries() ([]Entry, error) {
	f, err := os.Open(s.logPath())
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("tutor log: %w", err)
	}
	defer func() { _ = f.Close() }()

	var out []Entry
	at := map[string]int{}
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	for n := 1; sc.Scan(); n++ {
		var e Entry
		if err := json.Unmarshal(sc.Bytes(), &e); err != nil {
			return nil, fmt.Errorf("tutor log, line %d: %w", n, err)
		}
		if i, ok := at[e.ID]; ok {
			out[i] = e
			continue
		}
		at[e.ID] = len(out)
		out = append(out, e)
	}
	return out, sc.Err()
}

// Spent is what the questions of now's month cost, in dollars.
func (s *Store) Spent(now time.Time) (float64, error) {
	return s.sum(now, func(e Entry) float64 { return e.USD })
}

// SpentOnVoice is what reading replies aloud cost in now's month.
func (s *Store) SpentOnVoice(now time.Time) (float64, error) {
	return s.sum(now, func(e Entry) float64 { return e.VoiceUSD })
}

func (s *Store) sum(now time.Time, of func(Entry) float64) (float64, error) {
	log, err := s.Entries()
	if err != nil {
		return 0, err
	}
	total := 0.0
	for _, e := range log {
		if e.Time.In(now.Location()).Format("2006-01") == now.Format("2006-01") {
			total += of(e)
		}
	}
	return total, nil
}

// Forget removes the words and the readings of questions older than before,
// and keeps what they cost. The budget needs the numbers; nobody needs the words for long.
func (s *Store) Forget(before time.Time) (int, error) {
	log, err := s.Entries()
	if err != nil {
		return 0, err
	}
	var b strings.Builder
	n := 0
	for _, e := range log {
		if e.Time.Before(before) && (e.Question != "" || e.Reply != "") {
			e.Question, e.Reply = "", ""
			if err := os.Remove(s.spokenPath(e.ID)); err != nil && !errors.Is(err, os.ErrNotExist) {
				return 0, err
			}
			n++
		}
		line, err := json.Marshal(e)
		if err != nil {
			return 0, err
		}
		b.Write(line)
		b.WriteByte('\n')
	}
	if n == 0 {
		return 0, nil
	}
	return n, s.replace(s.logPath(), []byte(b.String()))
}
