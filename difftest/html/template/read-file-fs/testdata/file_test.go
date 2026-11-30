package template

import (
	"encoding/gob"
	"errors"
	"io/fs"
	"os"
	"testing"
	"testing/fstest"
)

type scriptedFileFS struct {
	path  string
	calls int
	data  []byte
	err   error
}

func (*scriptedFileFS) Open(string) (fs.File, error) { panic("unexpected fallback") }
func (s *scriptedFileFS) ReadFile(name string) ([]byte, error) {
	s.path = name
	s.calls++
	return s.data, s.err
}

func TestGoLeanReadFileFS(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TEMPLATE_FILE_FS"))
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
	sentinel := errors.New("scripted read error")
	backend := new(scriptedFileFS)
	read := readFileFS(backend)
	for i, r := range rows {
		backend.data = []byte{byte(i), 0xff}
		backend.err = nil
		if i%2 == 0 {
			backend.err = sentinel
		}
		name, data, err := read(r.Path)
		if name != r.Base || backend.path != r.Path || backend.calls != i+1 || len(data) != 2 || &data[0] != &backend.data[0] || err != backend.err {
			t.Fatalf("row %d path %q: name %q, bytes %x, error %v, callback %q count %d", i, r.Path, name, data, err, backend.path, backend.calls)
		}
	}
	// Embed the FS interface to exercise fs.ReadFile's Open fallback.
	fallback := readFileFS(struct{ fs.FS }{fstest.MapFS{"dir/page": {Data: []byte("body")}}})
	if name, data, err := fallback("dir/page"); name != "page" || string(data) != "body" || err != nil {
		t.Fatalf("fallback result: %q %q %v", name, data, err)
	}
	if name, _, err := fallback("dir/missing"); name != "missing" || !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("fallback error: %q %v", name, err)
	}
	t.Logf("%d scripted paths and two Open fallback cases passed", len(rows))
}
