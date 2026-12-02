package rup

import (
	"archive/tar"
	"bytes"
	"testing"
)

// A multi-file app packed as tar runs, and its files import each other.
func TestRunArchive(t *testing.T) {
	freshStore()
	files := map[string]string{
		"मुख्य.ra": `क = "./क.ra" ल्याउ
प = "परीक्षण_अभिलेख" ल्याउ
प.राख(क.नमस्ते())`,
		"क.ra":   `काम नमस्ते() "नमस्ते क" सकियो`,
		"README": "not a .ra file: skipped",
	}
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	for name, body := range files {
		tw.WriteHeader(&tar.Header{Name: "app/" + name, Mode: 0o600, Size: int64(len(body)), Typeflag: tar.TypeReg})
		tw.Write([]byte(body))
	}
	tw.Close()

	var got string
	RegisterNativeForTest("परीक्षण_अभिलेख", "राख", func(s string) { got = s })
	if code := RunArchive(buf.Bytes(), "मुख्य.ra"); code != 0 {
		t.Fatalf("exit %d", code)
	}
	if got != "नमस्ते क" {
		t.Fatalf("got %q", got)
	}
}
