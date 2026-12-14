//go:build linux

package toukibo_parser

import (
	"os"
	"path/filepath"
	"testing"
)

// countOpenFDs returns how many descriptors of this process point at path.
// Only the given input file is counted so unrelated descriptors do not matter.
func countOpenFDs(t *testing.T, path string) int {
	t.Helper()
	target, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatal(err)
	}
	target, err = filepath.Abs(target)
	if err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir("/proc/self/fd")
	if err != nil {
		t.Skipf("/proc/self/fd is not available: %v", err)
	}
	n := 0
	for _, e := range entries {
		link, err := os.Readlink(filepath.Join("/proc/self/fd", e.Name()))
		if err != nil {
			continue // closed while listing (e.g. the directory fd itself)
		}
		if link == target {
			n++
		}
	}
	return n
}

func assertPathAPIsCloseFile(t *testing.T, path string, wantErr bool) {
	t.Helper()
	if got := countOpenFDs(t, path); got != 0 {
		t.Fatalf("input file is already open before the test: %d fds", got)
	}
	t.Run("ParseByPDFPath", func(t *testing.T) {
		_, err := ParseByPDFPath(path)
		if (err != nil) != wantErr {
			t.Fatalf("ParseByPDFPath error = %v, wantErr %v", err, wantErr)
		}
		if got := countOpenFDs(t, path); got != 0 {
			t.Fatalf("ParseByPDFPath left %d fds open for %s", got, path)
		}
	})
	t.Run("GetContentByPDFPath", func(t *testing.T) {
		_, err := GetContentByPDFPath(path)
		if (err != nil) != wantErr {
			t.Fatalf("GetContentByPDFPath error = %v, wantErr %v", err, wantErr)
		}
		if got := countOpenFDs(t, path); got != 0 {
			t.Fatalf("GetContentByPDFPath left %d fds open for %s", got, path)
		}
	})
}

func TestPathAPIsCloseInvalidPDF(t *testing.T) {
	path := filepath.Join(t.TempDir(), "invalid.pdf")
	if err := os.WriteFile(path, []byte("this is not a PDF file\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	assertPathAPIsCloseFile(t, path, true)
}

func TestPathAPIsCloseValidPDF(t *testing.T) {
	const path = "testdata/pdf/sample1.pdf"
	if _, err := os.Stat(path); err != nil {
		t.Skipf("test data is not available (run make get/sample): %v", err)
	}
	assertPathAPIsCloseFile(t, path, false)
}
