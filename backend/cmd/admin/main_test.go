package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/WHAIT666/tpc-plus/backend/internal/devices"
)

func admin(t *testing.T, dataDir string, args ...string) (string, error) {
	t.Helper()
	var out, errOut bytes.Buffer
	now := func() time.Time { return time.Date(2026, 12, 9, 18, 0, 0, 0, time.UTC) }
	err := run(args, &out, &errOut, func(k string) string {
		if k == "TPCPLUS_DATA_DIR" {
			return dataDir
		}
		return ""
	}, now)
	return out.String(), err
}

func TestPairDevicesRevoke(t *testing.T) {
	dir := t.TempDir()

	out, err := admin(t, dir, "pair", "-name", "tablet")
	if err != nil {
		t.Fatal(err)
	}
	code := regexp.MustCompile(`[A-HJ-NP-Z2-9]{6}`).FindString(out)
	if code == "" || !strings.Contains(out, `"tablet"`) {
		t.Fatalf("pair printed %q", out)
	}

	// The API pairs with the printed code.
	store, err := devices.Open(filepath.Join(dir, "devices.json"), func() time.Time {
		return time.Date(2026, 12, 9, 18, 1, 0, 0, time.UTC)
	})
	if err != nil {
		t.Fatal(err)
	}
	d, _, err := store.Pair(code)
	if err != nil {
		t.Fatalf("API could not pair with the admin code: %v", err)
	}

	out, err = admin(t, dir, "devices")
	if err != nil || !strings.Contains(out, d.ID) || !strings.Contains(out, "active") {
		t.Errorf("devices = %q, %v", out, err)
	}

	if out, err = admin(t, dir, "revoke", d.ID); err != nil || !strings.Contains(out, d.ID) {
		t.Errorf("revoke = %q, %v", out, err)
	}
	out, _ = admin(t, dir, "devices")
	if !strings.Contains(out, "revoked") {
		t.Errorf("devices after revoke = %q", out)
	}
}

func TestReport(t *testing.T) {
	dir := t.TempDir()
	log := `{"type":"session","t":"2026-12-03T17:00:00Z","device":"d_tab","session":"s1","refs":["a","b","c","d","e"]}
{"type":"attempt","session":"s1","position":1,"outcome":"correct"}
{"type":"attempt","session":"s1","position":2,"outcome":"correct"}
{"type":"attempt","session":"s1","position":3,"outcome":"wrong"}
{"type":"attempt","session":"s1","position":4,"outcome":"correct"}
{"type":"attempt","session":"s1","position":5,"outcome":"correct"}
{"type":"session","t":"2026-12-05T17:00:00Z","device":"d_tab","session":"s2","refs":["a","b","c","d","e"]}
{"type":"attempt","session":"s2","position":1,"outcome":"wrong"}
broken line
`
	if err := os.WriteFile(filepath.Join(dir, "attempts.jsonl"), []byte(log), 0o600); err != nil {
		t.Fatal(err)
	}

	out, err := admin(t, dir, "report")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"d_tab   2026-12-03  1        1          4/5",
		"d_tab   2026-12-05  1        0          0/1",
		"d_tab: completed sessions on 1 different day(s)",
		"warning: 1 unreadable line(s)",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("report missing %q:\n%s", want, out)
		}
	}
}

func TestUsageErrors(t *testing.T) {
	dir := t.TempDir()
	for _, args := range [][]string{nil, {"nope"}, {"revoke"}, {"pair", "extra"}, {"report", "-tz"}} {
		if _, err := admin(t, dir, args...); !errors.Is(err, errUsage) {
			t.Errorf("admin %v: %v, want usage error", args, err)
		}
	}
	if _, err := admin(t, dir, "revoke", "d_nope"); !errors.Is(err, devices.ErrUnknownDevice) {
		t.Errorf("revoke unknown: %v", err)
	}
}

func TestTestsCommands(t *testing.T) {
	dir := t.TempDir()

	out, err := admin(t, dir, "tests", "add", "-subject", "mat", "-date", "2026-12-17", "-topics", "mat.fracoes_equivalentes, mat.fracao_de_quantidade")
	if err != nil {
		t.Fatal(err)
	}
	id := regexp.MustCompile(`t_[a-z0-9]{8}`).FindString(out)
	if id == "" || !strings.Contains(out, "Matemática on 2026-12-17") {
		t.Fatalf("tests add printed %q", out)
	}

	out, err = admin(t, dir, "tests", "list")
	if err != nil || !strings.Contains(out, id) || !strings.Contains(out, "mat.fracoes_equivalentes,mat.fracao_de_quantidade") {
		t.Errorf("tests list = %q, %v", out, err)
	}

	if _, err := admin(t, dir, "tests", "add", "-date", "2026-12-17", "-topics", "mat.nao_existe"); err == nil {
		t.Error("an unknown topic was accepted")
	}
	if _, err := admin(t, dir, "tests", "add"); !errors.Is(err, errUsage) {
		t.Errorf("add without a date: %v", err)
	}

	if out, err = admin(t, dir, "tests", "remove", id); err != nil || !strings.Contains(out, id) {
		t.Errorf("tests remove = %q, %v", out, err)
	}
	out, _ = admin(t, dir, "tests", "list")
	if strings.Contains(out, id) {
		t.Errorf("removed test still listed: %q", out)
	}
}

func TestReleaseCommands(t *testing.T) {
	dir := t.TempDir()
	if out, err := admin(t, dir, "release", "show"); err != nil || !strings.Contains(out, "No release") {
		t.Fatalf("release show = %q, %v", out, err)
	}
	sum := strings.Repeat("b", 64)
	out, err := admin(t, dir, "release", "set", "-code", "6", "-name", "0.6.0",
		"-url", "https://github.com/WHAIT666/tpc-plus/releases/download/v0.6.0/tpcplus-0.6.0.apk", "-sha256", sum)
	if err != nil || !strings.Contains(out, "0.6.0") {
		t.Fatalf("release set = %q, %v", out, err)
	}
	if out, _ = admin(t, dir, "release", "show"); !strings.Contains(out, sum) {
		t.Errorf("release show = %q", out)
	}
	if _, err := admin(t, dir, "release", "set", "-code", "5", "-name", "0.5.0", "-url", "https://x.test/a.apk", "-sha256", sum); err == nil {
		t.Error("an older release was accepted")
	}
}
