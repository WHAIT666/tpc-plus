package attemptlog

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"slices"
	"time"
)

// ReadAll reads every event in the log at path without opening it for
// writing, so it can run while the API is serving. It also returns how many
// lines could not be read. A missing file has no events.
func ReadAll(path string) ([]Event, int, error) {
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, 0, nil
	}
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = f.Close() }()

	var events []Event
	skipped := 0
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		var e Event
		if err := json.Unmarshal(sc.Bytes(), &e); err != nil {
			skipped++
			continue
		}
		events = append(events, e)
	}
	return events, skipped, sc.Err()
}

// Day is one device's practice on one calendar day.
type Day struct {
	Device    string
	Date      string // YYYY-MM-DD in the report's time zone
	Started   int    // sessions started that day
	Completed int    // of those, sessions with every exercise graded
	Answers   int    // graded answers in those sessions
	Correct   int    // of those, correct on the first try
	Recovered int    // wrong at first, then correct on a later try
}

// Report groups sessions by device and by the day they started, in loc (the
// child's time zone: "different days" are her days, not the server's).
// sessionLength is how many graded answers complete a session.
func Report(events []Event, loc *time.Location, sessionLength int) []Day {
	type sessionInfo struct {
		device, date string
		graded       map[int]string // position → outcome, first one only
		recovered    map[int]bool   // positions a later try got right
	}
	sessions := map[string]*sessionInfo{}
	for _, e := range events {
		switch e.Type {
		case TypeSession:
			sessions[e.Session] = &sessionInfo{
				device: e.Device, date: e.Time.In(loc).Format(time.DateOnly), graded: map[int]string{}, recovered: map[int]bool{},
			}
		case TypeAttempt:
			if s, ok := sessions[e.Session]; ok {
				if e.IsRetry() {
					if e.Outcome == "correct" {
						s.recovered[e.Position] = true
					}
					continue
				}
				if _, done := s.graded[e.Position]; !done {
					s.graded[e.Position] = e.Outcome
				}
			}
		}
	}

	byKey := map[[2]string]*Day{}
	for _, s := range sessions {
		k := [2]string{s.device, s.date}
		d, ok := byKey[k]
		if !ok {
			d = &Day{Device: s.device, Date: s.date}
			byKey[k] = d
		}
		d.Started++
		if len(s.graded) >= sessionLength {
			d.Completed++
		}
		for _, outcome := range s.graded {
			d.Answers++
			if outcome == "correct" {
				d.Correct++
			}
		}
		d.Recovered += len(s.recovered)
	}

	days := make([]Day, 0, len(byKey))
	for _, d := range byKey {
		days = append(days, *d)
	}
	slices.SortFunc(days, func(a, b Day) int {
		if a.Device != b.Device {
			if a.Device < b.Device {
				return -1
			}
			return 1
		}
		if a.Date < b.Date {
			return -1
		}
		if a.Date > b.Date {
			return 1
		}
		return 0
	})
	return days
}
