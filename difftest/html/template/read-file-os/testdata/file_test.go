package template

import (
	"encoding/gob"
	"errors"
	"io/fs"
	"os"
	"strings"
	"testing"
)

func TestGoLeanReadFileOS(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TEMPLATE_FILE_OS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct{ Path, Base string }
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 60_011 {
		t.Fatalf("got %d cases, expected 60011", len(rows))
	}
	t.Chdir(t.TempDir())
	if err := os.Mkdir("dir", 0700); err != nil {
		t.Fatal(err)
	}
	const body = "body\x00\xff"
	if err := os.WriteFile("dir/page", []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	for i, r := range rows {
		name, data, err := readFileOS(r.Path)
		if name != r.Base {
			t.Fatalf("row %d path %q: name %q, expected %q", i, r.Path, name, r.Base)
		}
		if dir, rest, ok := strings.Cut(strings.TrimPrefix(r.Path, "./"), "/"); ok && dir == "dir" && strings.TrimLeft(rest, "/") == "page" {
			if err != nil || string(data) != body {
				t.Fatalf("row %d path %q: read %q, error %v", i, r.Path, data, err)
			}
		} else {
			var pathErr *fs.PathError
			if !errors.As(err, &pathErr) || pathErr.Path != r.Path || len(data) != 0 {
				t.Fatalf("row %d path %q: read %q, error %v", i, r.Path, data, err)
			}
		}
	}
	t.Logf("all %d cases passed", len(rows))
}
