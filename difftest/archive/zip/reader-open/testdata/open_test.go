package zip

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strconv"
	"strings"
	"testing"
)

type goleanOpenEntry struct {
	Name   string
	Method int
}

func goleanOpenArchive(t *testing.T, entries []goleanOpenEntry) []byte {
	t.Helper()
	var buf bytes.Buffer
	writer := NewWriter(&buf)
	for _, e := range entries {
		payload := []byte{42}
		if e.Method != 0 || strings.HasSuffix(e.Name, "/") {
			payload = nil
		}
		w, err := writer.CreateRaw(&FileHeader{
			Name: e.Name, Method: uint16(e.Method), CRC32: 0x9b9265b,
			CompressedSize64: uint64(len(payload)), UncompressedSize64: uint64(len(payload)),
		})
		if err != nil {
			t.Fatal(err)
		}
		if len(payload) != 0 {
			if _, err := w.Write(payload); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func goleanCheckOpen(t *testing.T, r *Reader, name string) string {
	t.Helper()
	file, err := r.Open(name)
	if r.fileList == nil {
		t.Fatal("Reader.Open skipped file-index initialization")
	}
	if err != nil {
		if file != nil {
			t.Fatal("failed open returned a file")
		}
		if err == ErrAlgorithm {
			return "error:99"
		}
		pathErr, ok := err.(*fs.PathError)
		if !ok || pathErr.Path != name || pathErr.Op != "open" {
			t.Fatalf("unexpected open error: %v", err)
		}
		switch pathErr.Err {
		case fs.ErrInvalid:
			return "invalid"
		case fs.ErrNotExist:
			return "missing"
		default:
			t.Fatalf("unexpected path cause: %v", pathErr.Err)
		}
	}
	if file == nil {
		t.Fatal("success returned nil")
	}
	defer file.Close()
	if dir, ok := file.(*openDir); ok {
		if dir.offset != 0 {
			t.Fatal("directory starts at a nonzero offset")
		}
		names := make([]string, len(dir.files))
		for i, entry := range dir.files {
			raw := []byte(entry.Name())
			fields := make([]string, len(raw))
			for j, b := range raw {
				fields[j] = strconv.Itoa(int(b))
			}
			names[i] = strings.Join(fields, ",")
		}
		return "dir:" + strings.Join(names, ";")
	}
	if b, err := io.ReadAll(file); err != nil || !bytes.Equal(b, []byte{42}) {
		t.Fatalf("file content %x, error %v", b, err)
	}
	return "file"
}

func TestGoLeanReaderOpen(t *testing.T) {
	t.Setenv("GODEBUG", "zipinsecurepath=1")
	fixture, err := os.Open(os.Getenv("GOLEAN_ZIP_READER_OPEN"))
	if err != nil {
		t.Fatal(err)
	}
	defer fixture.Close()
	decoder := gob.NewDecoder(bufio.NewReader(fixture))
	archive := make(map[string][]byte)
	for row := 0; ; row++ {
		var c struct {
			Query   string
			Entries []goleanOpenEntry
			Want    string
		}
		if err := decoder.Decode(&c); err == io.EOF {
			return
		} else if err != nil {
			t.Fatal(err)
		}
		key := fmt.Sprintf("%#v", c.Entries)
		data, ok := archive[key]
		if !ok {
			data = goleanOpenArchive(t, c.Entries)
			archive[key] = data
		}
		reader, err := NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			t.Fatal(err)
		}
		if got := goleanCheckOpen(t, reader, c.Query); got != c.Want {
			t.Fatalf("row %d, path %q, entries %v: Go %q, Lean %q", row, c.Query, c.Entries, got, c.Want)
		}
	}
}
