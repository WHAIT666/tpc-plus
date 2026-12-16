package main

import (
	"flag"
	"fmt"
	"io"
	"time"

	"github.com/WHAIT666/tpc-plus/backend/internal/tutor"
)

// runTutor manages who answers her own questions (ADR-029) and whether the
// replies can be listened to (ADR-030).
func runTutor(args []string, stdin io.Reader, stdout, stderr io.Writer, dir string, now func() time.Time) error {
	if len(args) == 0 {
		return errUsage
	}
	fs := flag.NewFlagSet("tutor "+args[0], flag.ContinueOnError)
	fs.SetOutput(stderr)
	store := tutor.NewStore(dir)
	lisbon, err := time.LoadLocation("Europe/Lisbon")
	if err != nil {
		return err
	}
	settings, err := store.Settings()
	if err != nil {
		return err
	}

	switch args[0] {
	case "status":
		if err := fs.Parse(args[1:]); err != nil || fs.NArg() > 0 {
			return errUsage
		}

	case "key":
		if err := fs.Parse(args[1:]); err != nil || fs.NArg() > 0 {
			return errUsage
		}
		if err := saveKey(stdin, store.SaveKey); err != nil {
			return err
		}

	case "voice":
		if err := fs.Parse(args[1:]); err != nil || fs.NArg() != 1 {
			return errUsage
		}
		switch fs.Arg(0) {
		case "key":
			if err := saveKey(stdin, store.SaveVoiceKey); err != nil {
				return err
			}
		case "on", "off":
			settings.Speak = fs.Arg(0) == "on"
			if err := store.Save(settings); err != nil {
				return err
			}
		default:
			return errUsage
		}

	case "on", "off":
		if err := fs.Parse(args[1:]); err != nil || fs.NArg() > 0 {
			return errUsage
		}
		settings.On = args[0] == "on"
		if err := store.Save(settings); err != nil {
			return err
		}

	case "set":
		fs.StringVar(&settings.Model, "model", settings.Model, "claude-opus-5-5, claude-sonnet-5-5 or claude-haiku-5-5")
		fs.Float64Var(&settings.MonthlyUSD, "limit", settings.MonthlyUSD, "the most a month may cost, in US dollars")
		fs.Float64Var(&settings.VoiceUSD, "voice-limit", settings.VoiceUSD, "the most reading aloud may cost in a month, in US dollars")
		if err := fs.Parse(args[1:]); err != nil || fs.NArg() > 0 {
			return errUsage
		}
		if err := store.Save(settings); err != nil {
			return err
		}

	case "questions":
		n := fs.Int("n", 20, "how many, newest last")
		if err := fs.Parse(args[1:]); err != nil || fs.NArg() > 0 {
			return errUsage
		}
		log, err := store.Entries()
		if err != nil {
			return err
		}
		for _, e := range log[max(len(log)-max(*n, 0), 0):] {
			_, _ = fmt.Fprintf(stdout, "%s  %s  (%s, %s)\n  P: %s\n  R: %s\n", e.Time.In(lisbon).Format("2006-01-02 15:04"), e.Ref, e.Result, e.Model, e.Question, e.Reply)
		}
		return nil

	case "forget":
		days := fs.Int("days", 30, "keep the words of this many days")
		if err := fs.Parse(args[1:]); err != nil || fs.NArg() > 0 || *days < 0 {
			return errUsage
		}
		n, err := store.Forget(now().AddDate(0, 0, -*days))
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(stdout, "Erased the words of %d question(s).\n", n)
		return err

	default:
		return errUsage
	}

	// Every change ends by saying where things stand. Never the key.
	spent, err := store.Spent(now().In(lisbon))
	if err != nil {
		return err
	}
	onVoice, err := store.SpentOnVoice(now().In(lisbon))
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(stdout, "Questions: %s. Key: %s. Model: %s. This month: $%.2f of $%.2f.\nVoice: %s. Key: %s. This month: $%.2f of $%.2f.\n",
		onOff(settings.On), saved(store.Key()), settings.Model, spent, settings.MonthlyUSD,
		onOff(settings.Speak), saved(store.VoiceKey()), onVoice, settings.VoiceUSD)
	return err
}

func saveKey(stdin io.Reader, save func(string) error) error {
	b, err := io.ReadAll(io.LimitReader(stdin, 4096))
	if err != nil {
		return err
	}
	return save(string(b))
}

func onOff(v bool) string {
	if v {
		return "on"
	}
	return "off"
}

func saved(key string) string {
	if key == "" {
		return "missing"
	}
	return "saved"
}
