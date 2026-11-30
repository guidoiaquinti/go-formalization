package zip

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

var goleanInitFault = errors.New("fixture Reader.init fault")

type goleanInitSource struct {
	*bytes.Reader
	mode, position int
}

func (r *goleanInitSource) ReadAt(p []byte, off int64) (int, error) {
	if r.mode == 4 || r.mode == 2 && off == int64(r.position) {
		return 0, goleanInitFault
	}
	if r.mode == 3 && off == int64(r.position) {
		return 0, io.EOF
	}
	return r.Reader.ReadAt(p, off)
}

func TestGoLeanZipReaderInit(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_ZIP_READER_INIT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	old, had := os.LookupEnv("GODEBUG")
	defer func() {
		if had {
			_ = os.Setenv("GODEBUG", old)
		} else {
			_ = os.Unsetenv("GODEBUG")
		}
	}()
	dec := gob.NewDecoder(bufio.NewReader(file))
	octets := func(raw []byte) string {
		cells := make([]string, len(raw))
		for i, b := range raw {
			cells[i] = strconv.Itoa(int(b))
		}
		return strings.Join(cells, ",")
	}
	for row := 0; ; row++ {
		var c struct {
			Mode, Prefix int
			Strict       bool
			Names        []string
			Data         []byte
			Want         string
		}
		if err := dec.Decode(&c); err == io.EOF {
			return
		} else if err != nil {
			t.Fatal(err)
		}
		mode := "zipinsecurepath=1"
		if c.Strict {
			mode = "zipinsecurepath=0"
		}
		if err := os.Setenv("GODEBUG", mode); err != nil {
			t.Fatal(err)
		}
		input := &goleanInitSource{bytes.NewReader(c.Data), c.Mode, c.Prefix + 20}
		var reader Reader
		err := reader.init(input, int64(len(c.Data)))
		code := 0
		switch err {
		case nil:
		case io.EOF:
			code = 1
		case goleanInitFault:
			code = 2
		case ErrFormat:
			code = 3
		case io.ErrUnexpectedEOF:
			code = 6
		case ErrInsecurePath:
			code = 7
		default:
			t.Fatal(err)
		}
		if reader.r != nil && reader.r != input {
			t.Fatal("Reader.init changed source identity")
		}
		var list []string
		for _, f := range reader.File {
			if f.zip != &reader || f.zipr != input {
				t.Fatal("entry lost reader or source pointer")
			}
			list = append(list, fmt.Sprintf("%d:%s", f.headerOffset, octets([]byte(f.Name))))
		}
		got := fmt.Sprintf("%d:%t:%t:%d|%s|%s", code, reader.r != nil, reader.File != nil, reader.baseOffset, octets([]byte(reader.Comment)), strings.Join(list, ";"))
		if got != c.Want {
			t.Fatalf("row %d mode %d: Go %q, Lean %q", row, c.Mode, got, c.Want)
		}
	}
}
