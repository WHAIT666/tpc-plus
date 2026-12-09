package main

import (
	"flag"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/WHAIT666/tpc-plus/backend/internal/calendar"
	"github.com/WHAIT666/tpc-plus/backend/internal/engine/exact"
)

// runTests handles `admin tests add|list|remove` (ADR-024). Only subject,
// date and topics are stored: never free text about the child.
func runTests(args []string, stdout, stderr io.Writer, path string) error {
	if len(args) == 0 {
		return errUsage
	}
	store, err := calendar.Open(path)
	if err != nil {
		return err
	}

	switch args[0] {
	case "add":
		fs := flag.NewFlagSet("tests add", flag.ContinueOnError)
		fs.SetOutput(stderr)
		subject := fs.String("subject", "mat", "mat or hgp")
		date := fs.String("date", "", "test date, YYYY-MM-DD")
		topics := fs.String("topics", "", "comma-separated skill IDs the test covers (optional)")
		if err := fs.Parse(args[1:]); err != nil || fs.NArg() > 0 || *date == "" {
			return errUsage
		}
		list, err := checkTopics(*topics)
		if err != nil {
			return err
		}
		t, err := store.Add(*subject, *date, list)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(stdout, "Added %s: %s on %s.\n", t.ID, calendar.Subjects[t.Subject], t.Date)
		return err

	case "list":
		if len(args) > 1 {
			return errUsage
		}
		tests, err := store.Tests()
		if err != nil {
			return err
		}
		tw := tabwriter.NewWriter(stdout, 0, 0, 2, ' ', 0)
		_, _ = fmt.Fprintln(tw, "ID\tDATE\tSUBJECT\tTOPICS")
		for _, t := range tests {
			topics := strings.Join(t.Topics, ",")
			if topics == "" {
				topics = "(all)"
			}
			_, _ = fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", t.ID, t.Date, t.Subject, topics)
		}
		return tw.Flush()

	case "remove":
		if len(args) != 2 {
			return errUsage
		}
		if err := store.Remove(args[1]); err != nil {
			return err
		}
		_, err := fmt.Fprintf(stdout, "Removed %s.\n", args[1])
		return err

	default:
		return errUsage
	}
}

// checkTopics splits a comma-separated list and checks every skill exists.
func checkTopics(s string) ([]string, error) {
	if strings.TrimSpace(s) == "" {
		return nil, nil
	}
	reg, err := exact.Default()
	if err != nil {
		return nil, err
	}
	var out []string
	for _, id := range strings.Split(s, ",") {
		id = strings.TrimSpace(id)
		if _, err := reg.Generator(id); err != nil {
			return nil, fmt.Errorf("topic %q: %w (skills: %s)", id, err, strings.Join(reg.SkillIDs(), ", "))
		}
		out = append(out, id)
	}
	return out, nil
}
