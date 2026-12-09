package release

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

func valid(code int) Release {
	return Release{
		VersionCode: code,
		VersionName: "0.6.0",
		APKURL:      "https://github.com/WHAIT666/tpc-plus/releases/download/v0.6.0/tpcplus-0.6.0.apk",
		SHA256:      strings.Repeat("a", 64),
	}
}

func TestSetAndLatestAcrossProcesses(t *testing.T) {
	path := filepath.Join(t.TempDir(), "release.json")
	api, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if r, err := api.Latest(); err != nil || r != nil {
		t.Fatalf("no release yet: got %+v, %v", r, err)
	}

	admin, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := admin.Set(valid(6)); err != nil {
		t.Fatal(err)
	}
	if r, err := api.Latest(); err != nil || r == nil || r.VersionCode != 6 {
		t.Errorf("API sees %+v, %v", r, err)
	}
}

func TestSetRefusesOlderOrInvalid(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "release.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Set(valid(6)); err != nil {
		t.Fatal(err)
	}

	bad := []Release{
		valid(6), // not newer
		valid(5), // older
		{VersionCode: 7, VersionName: "", APKURL: valid(7).APKURL, SHA256: valid(7).SHA256},
		{VersionCode: 7, VersionName: "0.7.0", APKURL: "http://example.test/a.apk", SHA256: valid(7).SHA256},
		{VersionCode: 7, VersionName: "0.7.0", APKURL: valid(7).APKURL, SHA256: "ABC"},
	}
	for _, r := range bad {
		if err := s.Set(r); !errors.Is(err, ErrInvalid) {
			t.Errorf("Set(%+v) = %v, want %v", r, err, ErrInvalid)
		}
	}
	if r, _ := s.Latest(); r.VersionCode != 6 {
		t.Errorf("a refused release changed the store: %+v", r)
	}
}
