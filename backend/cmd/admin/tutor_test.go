package main

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestTutorSettings(t *testing.T) {
	dir := t.TempDir()
	now := func() time.Time { return time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC) }
	run := func(stdin string, args ...string) (string, error) {
		var out bytes.Buffer
		err := runTutor(args, strings.NewReader(stdin), &out, &out, dir, now)
		return out.String(), err
	}

	out, err := run("", "status")
	if err != nil || !strings.Contains(out, "Questions: off. Key: missing.") {
		t.Fatalf("status = %q, %v", out, err)
	}
	out, err = run("sk-ant-secret\r\n", "key")
	if err != nil || !strings.Contains(out, "Key: saved") || strings.Contains(out, "secret") {
		t.Fatalf("key = %q, %v", out, err)
	}
	if out, err = run("", "on"); err != nil || !strings.Contains(out, "Questions: on.") {
		t.Fatalf("on = %q, %v", out, err)
	}
	if out, err = run("", "set", "-model", "claude-sonnet-5-5", "-limit", "3"); err != nil || !strings.Contains(out, "claude-sonnet-5-5. This month: $0.00 of $3.00") {
		t.Fatalf("set = %q, %v", out, err)
	}
	if out, err = run("", "off"); err != nil || !strings.Contains(out, "Questions: off.") || !strings.Contains(out, "$3.00") {
		t.Fatalf("off = %q, %v", out, err)
	}
	out, err = run("a-voice-key-of-some-length\r\n", "voice", "key")
	if err != nil || !strings.Contains(out, "Voice: off. Key: saved. This month: $0.00 of $6.00") || strings.Contains(out, "some-length") {
		t.Fatalf("voice key = %q, %v", out, err)
	}
	if out, err = run("", "voice", "on"); err != nil || !strings.Contains(out, "Voice: on.") || !strings.Contains(out, "Questions: off.") {
		t.Fatalf("voice on = %q, %v", out, err)
	}
	if out, err = run("", "set", "-voice-limit", "2"); err != nil || !strings.Contains(out, "of $2.00") || !strings.Contains(out, "of $3.00") {
		t.Fatalf("voice limit = %q, %v", out, err)
	}
	if _, err = run("sk-ant-the-other-key-by-mistake", "voice", "key"); err == nil {
		t.Error("the Claude key was saved as the voice key")
	}
	for _, bad := range [][]string{{}, {"nope"}, {"voice"}, {"voice", "x"}, {"set", "-voice-limit", "900"}, {"set", "-model", "x"}, {"set", "-limit", "900"}, {"forget", "-days", "-1"}} {
		if _, err := run("", bad...); err == nil {
			t.Errorf("tutor %v was accepted", bad)
		}
	}
	if _, err := run("hello", "key"); err == nil {
		t.Error("something that is not a key was saved")
	}
}
