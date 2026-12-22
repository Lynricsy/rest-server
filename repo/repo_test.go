package repo

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

type failingEntry struct {
	os.DirEntry
	err error
}

func (e failingEntry) Info() (os.FileInfo, error) { return nil, e.err }

func TestBlobFromEntry(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"complete", "removed", "upload.rest-server-temp123"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("12345"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	items, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	entries := make(map[string]os.DirEntry)
	for _, item := range items {
		entries[item.Name()] = item
	}

	// modify the directory after its entries were read
	if err := os.Remove(filepath.Join(dir, "removed")); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(dir, "upload.rest-server-temp123"), filepath.Join(dir, "upload")); err != nil {
		t.Fatal(err)
	}

	ioErr := &os.PathError{Op: "lstat", Path: "complete", Err: syscall.EIO}
	tests := []struct {
		name   string
		entry  os.DirEntry
		blob   Blob
		listed bool
		err    error
	}{
		{"complete file", entries["complete"], Blob{Name: "complete", Size: 5}, true, nil},
		{"file removed after reading the directory", entries["removed"], Blob{}, false, nil},
		{"upload finished after reading the directory", entries["upload.rest-server-temp123"], Blob{}, false, nil},
		{"other error", failingEntry{entries["complete"], ioErr}, Blob{}, false, syscall.EIO},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			blob, listed, err := blobFromEntry(test.entry)
			if !errors.Is(err, test.err) {
				t.Fatalf("want error %v, got %v", test.err, err)
			}
			if blob != test.blob || listed != test.listed {
				t.Errorf("want (%v, %v), got (%v, %v)", test.blob, test.listed, blob, listed)
			}
		})
	}
}
