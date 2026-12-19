package api

import (
	"archive/tar"
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"
)

func TestExtractRestoreRejectsUnsafeEntries(t *testing.T) {
	for _, name := range []string{"../escape", "/absolute", "data/link"} {
		t.Run(name, func(t *testing.T) {
			directory := t.TempDir()
			path := filepath.Join(directory, "bad.tar.gz")
			file, err := os.Create(path)
			if err != nil {
				t.Fatal(err)
			}
			compressed := gzip.NewWriter(file)
			archive := tar.NewWriter(compressed)
			header := &tar.Header{Name: name, Mode: 0o600, Size: 1, Typeflag: tar.TypeReg}
			if name == "data/link" {
				header.Typeflag = tar.TypeSymlink
				header.Linkname = "../../escape"
				header.Size = 0
			}
			if err := archive.WriteHeader(header); err != nil {
				t.Fatal(err)
			}
			if header.Typeflag == tar.TypeReg {
				if _, err := archive.Write([]byte("x")); err != nil {
					t.Fatal(err)
				}
			}
			archive.Close()
			compressed.Close()
			file.Close()
			if err := extractRestore(path, directory, "git"); err == nil {
				t.Fatal("unsafe archive was accepted")
			}
		})
	}
}
