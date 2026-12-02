package rup

import (
	"archive/tar"
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"ratna/api"
)

// Run runs a रत्न program with the रूप module available (call Register
// first). dir is where "./x.ra" ल्याउ looks for files: "" on Android, where
// the app is one file built into the APK. It returns the process exit code.
func Run(src, dir string) int { return api.Run(src, dir) }

// RunArchive runs a multi-file app built into an APK: tarData holds the
// app's .ra files (packed by build-android.sh, because go:embed refuses
// Devanagari file names). They are unpacked into the app's own folder, so
// `"./x.ra" ल्याउ` works, and entry (e.g. "मुख्य.ra") runs.
func RunArchive(tarData []byte, entry string) int {
	base, err := storeDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, "✗ "+err.Error())
		return 1
	}
	dir := filepath.Join(base, "app")
	if err := unpackRa(tarData, dir); err != nil {
		fmt.Fprintln(os.Stderr, "✗ एपका फाइल खोल्न सकिएन: "+err.Error())
		return 1
	}
	src, err := os.ReadFile(filepath.Join(dir, entry))
	if err != nil {
		fmt.Fprintln(os.Stderr, "✗ "+entry+" भेटिएन")
		return 1
	}
	return Run(string(src), dir)
}

// unpackRa writes the .ra files of a tar archive into dir (flat: names
// only, nothing outside dir).
func unpackRa(tarData []byte, dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tr := tar.NewReader(bytes.NewReader(tarData))
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		name := filepath.Base(hdr.Name)
		if hdr.Typeflag != tar.TypeReg || filepath.Ext(name) != ".ra" {
			continue
		}
		b, err := io.ReadAll(io.LimitReader(tr, 4<<20))
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, name), b, 0o600); err != nil {
			return err
		}
	}
}
