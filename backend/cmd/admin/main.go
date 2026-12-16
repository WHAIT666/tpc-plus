// Command admin manages a TPC+ server's devices and reads its attempt log.
// It runs next to the API, against the same data directory
// (TPCPLUS_DATA_DIR, default "data"); in production:
//
//	docker compose exec api /admin pair -name tablet
//
// Commands:
//
//	pair [-name NAME]           print a single-use pairing code, valid 15 minutes
//	devices                     list paired devices
//	revoke DEVICE_ID            stop a device from using the API
//	report [-tz Europe/Lisbon]  sessions per device and day
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"text/tabwriter"
	"time"
	_ "time/tzdata" // the container has no zoneinfo; the report needs Europe/Lisbon

	"github.com/WHAIT666/tpc-plus/backend/internal/attemptlog"
	"github.com/WHAIT666/tpc-plus/backend/internal/devices"
	"github.com/WHAIT666/tpc-plus/backend/internal/httpapi"
)

const usage = `usage: admin <command> [flags]

  pair [-name NAME]           print a single-use pairing code, valid 15 minutes
  devices                     list paired devices
  revoke DEVICE_ID            stop a device from using the API
  report [-tz Europe/Lisbon]  sessions per device and day
  tests add -subject mat -date YYYY-MM-DD [-topics a,b]
  tests list                  the test calendar
  tests remove TEST_ID
  release set -code N -name X.Y.Z -url HTTPS_URL -sha256 HEX
  release show                the release offered to devices
  tutor status                her own questions: on or off, model, spending
  tutor key                   save the Claude API key, read from standard input
  tutor on | off
  tutor set [-model ID] [-limit USD] [-voice-limit USD]
  tutor voice key             save the ElevenLabs API key, read from standard input
  tutor voice on | off        replies can be listened to
  tutor questions [-n 20]     what she asked and what she was told
  tutor forget [-days 30]     erase the words of older questions
  voice list                  every sentence the app can say, to be recorded
  voice missing               the recordings this server does not have

The data directory is TPCPLUS_DATA_DIR (default "data").
`

var errUsage = errors.New("bad usage")

func main() {
	err := run(os.Args[1:], os.Stdout, os.Stderr, os.Getenv, time.Now)
	if errors.Is(err, errUsage) {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "admin:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer, getenv func(string) string, now func() time.Time) error {
	if len(args) == 0 {
		return errUsage
	}
	dataDir := getenv("TPCPLUS_DATA_DIR")
	if dataDir == "" {
		dataDir = "data"
	}
	devicesPath := filepath.Join(dataDir, "devices.json")

	cmd, rest := args[0], args[1:]
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fs.SetOutput(stderr)

	switch cmd {
	case "pair":
		name := fs.String("name", "tablet", "a name to recognise the device by")
		if err := fs.Parse(rest); err != nil || fs.NArg() > 0 {
			return errUsage
		}
		if err := os.MkdirAll(dataDir, 0o700); err != nil {
			return err
		}
		store, err := devices.Open(devicesPath, now)
		if err != nil {
			return err
		}
		code, expires, err := store.NewCode(*name)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(stdout, "Pairing code for %q: %s\nValid until %s (single use).\n",
			*name, code, expires.Local().Format("15:04"))
		return err

	case "devices":
		if err := fs.Parse(rest); err != nil || fs.NArg() > 0 {
			return errUsage
		}
		store, err := devices.Open(devicesPath, now)
		if err != nil {
			return err
		}
		list, err := store.Devices()
		if err != nil {
			return err
		}
		tw := tabwriter.NewWriter(stdout, 0, 0, 2, ' ', 0)
		_, _ = fmt.Fprintln(tw, "ID\tNAME\tPAIRED\tSTATUS")
		for _, d := range list {
			status := "active"
			if !d.Active() {
				status = "revoked " + d.RevokedAt.Local().Format(time.DateOnly)
			}
			_, _ = fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", d.ID, d.Name, d.PairedAt.Local().Format(time.DateOnly), status)
		}
		return tw.Flush()

	case "revoke":
		if err := fs.Parse(rest); err != nil || fs.NArg() != 1 {
			return errUsage
		}
		store, err := devices.Open(devicesPath, now)
		if err != nil {
			return err
		}
		if err := store.Revoke(fs.Arg(0)); err != nil {
			return err
		}
		_, err = fmt.Fprintf(stdout, "Revoked %s.\n", fs.Arg(0))
		return err

	case "release":
		return runRelease(rest, stdout, stderr, filepath.Join(dataDir, "release.json"))

	case "tutor":
		return runTutor(rest, os.Stdin, stdout, stderr, dataDir, now)

	case "voice":
		return runVoice(rest, stdout, stderr, filepath.Join(dataDir, "voice"))

	case "tests":
		return runTests(rest, stdout, stderr, filepath.Join(dataDir, "tests.json"))

	case "report":
		tz := fs.String("tz", "Europe/Lisbon", "time zone that decides what a day is")
		if err := fs.Parse(rest); err != nil || fs.NArg() > 0 {
			return errUsage
		}
		loc, err := time.LoadLocation(*tz)
		if err != nil {
			return err
		}
		events, skipped, err := attemptlog.ReadAll(filepath.Join(dataDir, "attempts.jsonl"))
		if err != nil {
			return err
		}
		return printReport(stdout, attemptlog.Report(events, loc, httpapi.SessionLength), skipped)

	default:
		return errUsage
	}
}

func printReport(w io.Writer, days []attemptlog.Day, skipped int) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(tw, "DEVICE\tDATE\tSTARTED\tCOMPLETED\tCORRECT\tLATER")
	completedDays := map[string]int{}
	for _, d := range days {
		_, _ = fmt.Fprintf(tw, "%s\t%s\t%d\t%d\t%d/%d\t%d\n", d.Device, d.Date, d.Started, d.Completed, d.Correct, d.Answers, d.Recovered)
		if d.Completed > 0 {
			completedDays[d.Device]++
		}
	}
	if err := tw.Flush(); err != nil {
		return err
	}

	_, _ = fmt.Fprintln(w)
	for _, d := range days {
		if n, ok := completedDays[d.Device]; ok {
			_, _ = fmt.Fprintf(w, "%s: completed sessions on %d different day(s)\n", d.Device, n)
			delete(completedDays, d.Device)
		}
	}
	if skipped > 0 {
		_, _ = fmt.Fprintf(w, "warning: %d unreadable line(s) in the log\n", skipped)
	}
	return nil
}
