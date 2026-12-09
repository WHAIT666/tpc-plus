package main

import (
	"flag"
	"fmt"
	"io"

	"github.com/WHAIT666/tpc-plus/backend/internal/release"
)

// runRelease handles `admin release set|show` (ADR-023). The release
// workflow calls `set` after publishing a signed APK.
func runRelease(args []string, stdout, stderr io.Writer, path string) error {
	if len(args) == 0 {
		return errUsage
	}
	store, err := release.Open(path)
	if err != nil {
		return err
	}

	switch args[0] {
	case "set":
		fs := flag.NewFlagSet("release set", flag.ContinueOnError)
		fs.SetOutput(stderr)
		var r release.Release
		fs.IntVar(&r.VersionCode, "code", 0, "version code, higher than the current one")
		fs.StringVar(&r.VersionName, "name", "", "version name, e.g. 0.6.0")
		fs.StringVar(&r.APKURL, "url", "", "https URL of the signed APK")
		fs.StringVar(&r.SHA256, "sha256", "", "SHA-256 of the APK, lowercase hex")
		if err := fs.Parse(args[1:]); err != nil || fs.NArg() > 0 {
			return errUsage
		}
		if err := store.Set(r); err != nil {
			return err
		}
		_, err := fmt.Fprintf(stdout, "Devices will now update to %s (code %d).\n", r.VersionName, r.VersionCode)
		return err

	case "show":
		r, err := store.Latest()
		if err != nil {
			return err
		}
		if r == nil {
			_, err = fmt.Fprintln(stdout, "No release published yet.")
			return err
		}
		_, err = fmt.Fprintf(stdout, "%s (code %d)\n%s\nsha256 %s\n", r.VersionName, r.VersionCode, r.APKURL, r.SHA256)
		return err

	default:
		return errUsage
	}
}
