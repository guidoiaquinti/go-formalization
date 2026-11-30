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

var goleanEndIO = errors.New("fixture end-record ReaderAt error")

type goleanEndSource struct {
	*bytes.Reader
	mode int
}

func (r goleanEndSource) ReadAt(p []byte, off int64) (int, error) {
	n, err := r.Reader.ReadAt(p, off)
	if r.mode == 2 {
		err = goleanEndIO
	}
	if r.mode == 1 {
		err = io.EOF
	}
	return n, err
}

func TestGoLeanDirectoryEnd(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_ZIP_DIRECTORY_END"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(bufio.NewReader(file))
	for row := 0; ; row++ {
		var c struct {
			Mode, Fallback int
			Data           []byte
			Want           string
		}
		if err := decoder.Decode(&c); err == io.EOF {
			return
		} else if err != nil {
			t.Fatal(err)
		}
		got := ""
		r, base, err := readDirectoryEnd(goleanEndSource{bytes.NewReader(c.Data), c.Mode}, int64(len(c.Data)))
		switch err {
		case nil:
			if r == nil {
				t.Fatal("nil successful directory record")
			}
			fields := make([]string, len(r.comment))
			for i, value := range []byte(r.comment) {
				fields[i] = strconv.Itoa(int(value))
			}
			if int(r.commentLen) != len(r.comment) {
				t.Fatal("inconsistent comment length")
			}
			got = fmt.Sprintf("%d:%d:%d:%d:%d:%d:%d:%s", r.diskNbr, r.dirDiskNbr, r.dirRecordsThisDisk, r.directoryRecords,
				r.directorySize, r.directoryOffset, base, strings.Join(fields, ","))
		case io.EOF:
			got = "error:1"
		case goleanEndIO:
			got = "error:2"
		case ErrFormat:
			got = "error:3"
		default:
			if err.Error() != "zip: invalid comment length" {
				t.Fatal(err)
			}
			got = "error:4"
		}
		if err != nil && (r != nil || base != 0) {
			t.Fatal("error returned nonzero record or base")
		}
		if got != c.Want {
			t.Fatalf("row %d mode %d length %d: Go %q, Lean %q", row, c.Mode, len(c.Data), got, c.Want)
		}
	}
}
