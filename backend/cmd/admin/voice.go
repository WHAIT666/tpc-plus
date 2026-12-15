package main

import (
	"flag"
	"fmt"
	"io"

	"github.com/WHAIT666/tpc-plus/backend/internal/engine/exact"
	"github.com/WHAIT666/tpc-plus/backend/internal/voice"
)

// runVoice lists what the app can say (ADR-028): all of it, to be recorded
// and saved as internal/voice/sentences.txt, or what this server misses.
func runVoice(args []string, stdout, stderr io.Writer, dir string) error {
	if len(args) == 0 {
		return errUsage
	}
	fs := flag.NewFlagSet("voice "+args[0], flag.ContinueOnError)
	fs.SetOutput(stderr)

	switch args[0] {
	case "list":
		seeds := fs.Uint64("seeds", 400_000, "exercises to look at for each skill and level")
		if err := fs.Parse(args[1:]); err != nil || fs.NArg() > 0 {
			return errUsage
		}
		reg, err := exact.Default()
		if err != nil {
			return err
		}
		list, err := voice.Inventory(reg, *seeds)
		if err != nil {
			return err
		}
		for _, s := range list {
			if _, err := fmt.Fprintln(stdout, s); err != nil {
				return err
			}
		}
		return nil

	case "missing":
		if err := fs.Parse(args[1:]); err != nil || fs.NArg() > 0 {
			return errUsage
		}
		missing := voice.NewStore(dir).Missing(voice.Recorded())
		for _, s := range missing {
			if _, err := fmt.Fprintf(stdout, "%s  %s\n", voice.ID(s), s); err != nil {
				return err
			}
		}
		_, err := fmt.Fprintf(stdout, "%d of %d recordings missing\n", len(missing), len(voice.Recorded()))
		return err

	default:
		return errUsage
	}
}
