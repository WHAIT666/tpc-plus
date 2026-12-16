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
}

// defaults: off, until her parents agree.
var defaults = Settings{On: false, Model: "claude-opus-5-5", MonthlyUSD: 5}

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
}

// Store keeps the settings, the API key and the log in files in a
// directory. It reads them on every use, so `admin tutor` needs no restart.
type Store struct{ dir string }

// NewStore returns the store in dir.
func NewStore(dir string) *Store { return &Store{dir: dir} }

func (s *Store) settingsPath() string { return filepath.Join(s.dir, "tutor.json") }
func (s *Store) keyPath() string      { return filepath.Join(s.dir, "tutor.key") }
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
	if c.MonthlyUSD < 0 || c.MonthlyUSD > 50 {
		return fmt.Errorf("tutor settings: monthly limit %.2f, want 0 to 50 dollars", c.MonthlyUSD)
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

// Key returns the API key, or "" when there is none.
func (s *Store) Key() string {
	b, err := os.ReadFile(s.keyPath())
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// SaveKey stores the API key.
func (s *Store) SaveKey(key string) error {
	key = strings.Trim(strings.TrimSpace(key), "\ufeff") // PowerShell may add a byte order mark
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
	log, err := s.Entries()
	if err != nil {
		return 0, err
	}
	total := 0.0
	for _, e := range log {
		if e.Time.In(now.Location()).Format("2006-01") == now.Format("2006-01") {
			total += e.USD
		}
	}
	return total, nil
}

// Forget removes the words of questions older than before and keeps what
// they cost. The budget needs the numbers; nobody needs the words for long.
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
