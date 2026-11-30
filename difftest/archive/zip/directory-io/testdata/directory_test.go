package zip

import (
	"bytes"
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

var directoryIOStored = errors.New("stored directory I/O error")

type directoryIOCallbackPanic struct{}

type directoryIOCloser struct {
	mode, calls int
}

func (*directoryIOCloser) Read([]byte) (int, error) { panic("unexpected Read") }

func (c *directoryIOCloser) Close() error {
	c.calls++
	switch c.mode {
	case 1:
		return directoryIOStored
	case 2:
		panic(directoryIOCallbackPanic{})
	default:
		return nil
	}
}

func directoryIOWire(text string) string {
	cells := make([]string, len(text))
	for i := range cells {
		cells[i] = strconv.Itoa(int(text[i]))
	}
	return strings.Join(cells, ",")
}

func directoryIOError(err error) string {
	switch err {
	case nil:
		return "ok"
	case io.EOF:
		return "eof"
	case directoryIOStored:
		return "stored:1"
	}
	if p, ok := err.(*fs.PathError); ok {
		return fmt.Sprintf("path:%s:%s:%s", directoryIOWire(p.Op), directoryIOWire(p.Path), directoryIOWire(p.Err.Error()))
	}
	return "plain:" + directoryIOWire(err.Error())
}

func observeDirectoryIO(run func() error) (text string) {
	defer func() {
		if p := recover(); p != nil {
			switch e := p.(type) {
			case directoryIOCallbackPanic:
				text = "callback"
			case runtime.Error:
				if !strings.Contains(e.Error(), "nil pointer") {
					panic(p)
				}
				text = "nil"
			default:
				panic(p)
			}
		}
	}()
	return directoryIOError(run())
}

func TestGoLeanDirectoryIO(t *testing.T) {
	type entry struct {
		Flags        uint8
		Name, Header string
	}
	type fixture struct {
		Tag, Size, Offset, Count int
		Path                     string
		Entries                  []entry
		Want                     string
	}
	f, err := os.Open(os.Getenv("GOLEAN_ZIP_DIRECTORY_IO"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	decoder := gob.NewDecoder(f)
	for i := 0; ; i++ {
		var c fixture
		if err := decoder.Decode(&c); err == io.EOF {
			t.Logf("%d pinned Go rows for each of seven ZIP directory I/O methods", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		var reader *dirReader
		var dir *openDir
		if mode := c.Tag % 3; mode != 0 {
			reader = &dirReader{}
			if mode == 2 {
				reader.err = directoryIOStored
			}
			dir = &openDir{e: &fileListEntry{name: c.Path}}
		}
		input := bytes.Repeat([]byte{0xab}, c.Size)
		original := bytes.Clone(input)
		count := func(call func([]byte) (int, error)) string {
			return observeDirectoryIO(func() error {
				n, err := call(input)
				if n != 0 || !bytes.Equal(input, original) {
					t.Fatalf("row %d: directory I/O consumed or changed bytes", i)
				}
				return err
			})
		}
		closeMode := c.Tag / 3 % 4
		spy := &directoryIOCloser{mode: closeMode}
		checksum := &checksumReader{nread: 27, err: io.ErrUnexpectedEOF}
		if closeMode != 3 {
			checksum.rc = spy
		}
		closed := observeDirectoryIO(checksum.Close)
		if checksum.nread != 27 || checksum.err != io.ErrUnexpectedEOF {
			t.Fatalf("row %d: Close changed checksum reader state", i)
		}
		current := &openDir{e: &fileListEntry{name: c.Path}, offset: c.Offset,
			files: make([]fileListEntry, len(c.Entries))}
		for j, spec := range c.Entries {
			row := fileListEntry{name: spec.Name, isDup: spec.Flags&1 != 0, isDir: spec.Flags&2 != 0}
			if spec.Flags&4 != 0 {
				row.file = &File{FileHeader: FileHeader{Name: spec.Header}}
			}
			current.files[j] = row
		}
		readListing := func() string {
			list := "none"
			err := observeDirectoryIO(func() error {
				result, err := current.ReadDir(c.Count)
				if result == nil {
					return err
				}
				names := make([]string, 0, len(result))
				for _, item := range result {
					identity := ""
					for j := range current.files {
						f := &current.files[j]
						switch v := item.(type) {
						case *fileListEntry:
							if v == f {
								identity = fmt.Sprintf("d%d", j)
							}
						case headerFileInfo:
							if f.file != nil && v.fh == &f.file.FileHeader {
								identity = fmt.Sprintf("h%d", j)
							}
						}
					}
					if identity == "" {
						t.Fatalf("row %d: ReadDir lost entry identity", i)
					}
					names = append(names, identity)
				}
				list = strings.Join(names, ",")
				return err
			})
			return fmt.Sprintf("%s:%d:%s", list, current.offset, err)
		}
		got := strings.Join([]string{count(reader.Read), observeDirectoryIO(reader.Close),
			count(dirWriter{}.Write), fmt.Sprintf("%s:%d", closed, spy.calls),
			observeDirectoryIO(dir.Close), count(dir.Read), readListing(), readListing()}, "|")
		if got != c.Want {
			t.Fatalf("row %d %+v: Go got %q, Lean got %q", i, c, got, c.Want)
		}
	}
}
