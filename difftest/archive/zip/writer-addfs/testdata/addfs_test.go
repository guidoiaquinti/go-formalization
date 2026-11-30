package zip

import (
	"bytes"
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"
	"testing"
	"testing/fstest"
)

var goleanAddFSErrors = [...]error{
	nil,
	errors.New("root stat failure"),
	errors.New("directory read failure"),
	errors.New("entry info failure"),
	nil,
	errors.New("compressor construction failure"),
	errors.New("source open failure"),
	errors.New("source read failure"),
	errors.New("ignored source close failure"),
	errors.New("destination write failure"),
}

type goleanAddFS struct {
	mapFS          fstest.MapFS
	mode           int
	target         string
	opened, closed []string
}

func (f *goleanAddFS) Stat(name string) (fs.FileInfo, error) {
	if f.mode == 1 && name == "." {
		return nil, goleanAddFSErrors[1]
	}
	return f.mapFS.Stat(name)
}

func (f *goleanAddFS) ReadDir(name string) ([]fs.DirEntry, error) {
	if f.mode == 2 && name == f.target {
		return nil, goleanAddFSErrors[2]
	}
	entries, err := f.mapFS.ReadDir(name)
	if f.mode == 3 {
		for i, e := range entries {
			if name == "." && e.Name() == f.target || name+"/"+e.Name() == f.target {
				entries[i] = goleanAddFSEntry{DirEntry: e}
			}
		}
	}
	return entries, err
}

type goleanAddFSEntry struct{ fs.DirEntry }

func (goleanAddFSEntry) Info() (fs.FileInfo, error) { return nil, goleanAddFSErrors[3] }

func (f *goleanAddFS) Open(name string) (fs.File, error) {
	f.opened = append(f.opened, name)
	if f.mode == 6 && name == f.target {
		return nil, goleanAddFSErrors[6]
	}
	file, err := f.mapFS.Open(name)
	if err != nil {
		return nil, err
	}
	return &goleanAddFSFile{File: file, fs: f, name: name}, nil
}

type goleanAddFSFile struct {
	fs.File
	fs   *goleanAddFS
	name string
}

func (f *goleanAddFSFile) Read(p []byte) (int, error) {
	n, err := f.File.Read(p)
	if f.fs.mode == 7 && f.name == f.fs.target {
		return n, goleanAddFSErrors[7]
	}
	return n, err
}

func (f *goleanAddFSFile) Close() error {
	f.fs.closed = append(f.fs.closed, f.name)
	err := f.File.Close()
	if f.fs.mode == 8 && f.name == f.fs.target {
		return goleanAddFSErrors[8]
	}
	return err
}

type goleanAddFSCompressor struct {
	bytes.Buffer
	fail bool
}

func (c *goleanAddFSCompressor) Write(p []byte) (int, error) {
	if c.fail {
		return 0, goleanAddFSErrors[9]
	}
	return c.Buffer.Write(p)
}

func (*goleanAddFSCompressor) Close() error { return nil }

func TestGoLeanWriterAddFS(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_ZIP_WRITER_ADDFS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	dec := gob.NewDecoder(file)
	names := []string{"a", "d", "d/b", "d/c", "z"}
	payloads := [][]byte{nil, {0}, []byte("data"), {0xff, 1, 0}}
	compressorNames := []string{"a", "d/b", "d/c", "z"}
	for row := 0; ; row++ {
		var c struct {
			Mode, Target, Payload int
			Want                  string
		}
		if err := dec.Decode(&c); err == io.EOF {
			return
		} else if err != nil {
			t.Fatal(err)
		}
		target := "."
		if c.Target < len(names) {
			target = names[c.Target]
		}
		f := &goleanAddFS{mapFS: make(fstest.MapFS), mode: c.Mode, target: target}
		for _, name := range names {
			entry := &fstest.MapFile{Data: payloads[c.Payload], Mode: 0604}
			if name == "d" {
				entry.Mode = fs.ModeDir | 0750
				entry.Data = nil
			} else if c.Mode == 4 && name == target {
				entry.Mode = fs.ModeSymlink | 0777
			}
			f.mapFS[name] = entry
		}
		w := NewWriter(io.Discard)
		var compressed []*goleanAddFSCompressor
		calls := 0
		w.RegisterCompressor(Deflate, func(io.Writer) (io.WriteCloser, error) {
			name := compressorNames[calls]
			calls++
			if c.Mode == 5 && name == target {
				return nil, goleanAddFSErrors[5]
			}
			sink := &goleanAddFSCompressor{fail: c.Mode == 9 && name == target}
			compressed = append(compressed, sink)
			return sink, nil
		})
		err := w.AddFS(f)
		code := 0
		if err != nil {
			for i, sentinel := range goleanAddFSErrors {
				if err == sentinel {
					code = i
					break
				}
			}
			if code == 0 {
				if err.Error() != "zip: cannot add non-regular file" {
					t.Fatalf("row %d: %v", row, err)
				}
				code = 4
			}
		}
		var headers []string
		for _, h := range w.dir {
			headers = append(headers, h.Name)
			if h.Name == "d/" {
				if h.Method != Store || h.Mode() != fs.ModeDir|0750 {
					t.Fatalf("row %d: wrong directory metadata", row)
				}
			} else if h.Method != Deflate || h.Mode() != 0604 {
				t.Fatalf("row %d: wrong file metadata", row)
			}
		}
		got := fmt.Sprintf("%d|%s|%s|%s", code, strings.Join(headers, ","), strings.Join(f.opened, ","), strings.Join(f.closed, ","))
		if got != c.Want {
			t.Fatalf("row %d mode %d target %q: Go %q, Lean %q", row, c.Mode, target, got, c.Want)
		}
		for i, sink := range compressed {
			want := payloads[c.Payload]
			if (c.Mode == 6 || c.Mode == 9) && compressorNames[i] == target {
				want = nil
			}
			if !bytes.Equal(sink.Bytes(), want) {
				t.Fatalf("row %d: bytes written for %q = %x, want %x", row, compressorNames[i], sink.Bytes(), want)
			}
		}
	}
}
