package zip

import (
	"bytes"
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
	"testing"
)

type recordRead struct {
	data  []byte
	err   error
	count int
	calls []string
}

func (r *recordRead) ReadAt(dst []byte, offset int64) (int, error) {
	r.calls = append(r.calls, fmt.Sprintf("%d:%d", len(dst), offset))
	copy(dst, r.data)
	return r.count, r.err
}

var recordErrors = []error{nil, io.EOF, io.ErrUnexpectedEOF, errors.New("directory read fixture")}

func directoryErrorCode(err error) int {
	for i, candidate := range recordErrors {
		if err == candidate {
			return i
		}
	}
	panic(fmt.Sprintf("unexpected error identity: %v", err))
}

func observeDirectoryRecord(r *recordRead, offset int64, present bool) (result string) {
	initial := directoryEnd{
		diskNbr: 1, dirDiskNbr: 2, dirRecordsThisDisk: 3, directoryRecords: 4,
		directorySize: 5, directoryOffset: 6, commentLen: 19, comment: "original",
	}
	d := initial
	var target *directoryEnd
	if present {
		target = &d
	}
	defer func() {
		if p := recover(); p != nil {
			if err, ok := p.(runtime.Error); ok && strings.Contains(err.Error(), "nil pointer") {
				result = "nil"
			} else {
				panic(p)
			}
		}
	}()
	err := readDirectory64End(r, offset, target)
	if err != nil && d != initial {
		panic("directory state changed after a failed read")
	}
	switch err {
	case nil:
		return fmt.Sprintf("%d:%d:%d:%d:%d:%d:%d:%s", d.diskNbr, d.dirDiskNbr,
			d.dirRecordsThisDisk, d.directoryRecords, d.directorySize, d.directoryOffset, d.commentLen, d.comment)
	case ErrFormat:
		return "format"
	default:
		return fmt.Sprintf("error:%d", directoryErrorCode(err))
	}
}

func TestGoLeanDirectoryRecords(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_ZIP_DIRECTORY_RECORDS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	for i := 0; ; i++ {
		var c struct {
			Mode, Err, Present, Count int
			Offset                    int64
			Data                      []byte
			Want                      string
		}
		if err := dec.Decode(&c); err == io.EOF {
			t.Logf("%d direct cases", i)
			break
		} else if err != nil {
			t.Fatal(err)
		}
		var got string
		r := &recordRead{data: c.Data, err: recordErrors[c.Err], count: c.Count}
		switch c.Mode {
		case 0:
			snapshot := bytes.Clone(c.Data)
			got = fmt.Sprint(findSignatureInBlock(c.Data))
			if !bytes.Equal(snapshot, c.Data) {
				t.Fatalf("case %d: input buffer changed", i)
			}
		case 1:
			result, err := findDirectory64End(r, c.Offset)
			calls := strings.Join(r.calls, ",")
			if calls == "" {
				calls = "skip"
			}
			got = fmt.Sprintf("%s|%d|%d", calls, result, directoryErrorCode(err))
		case 2:
			result := observeDirectoryRecord(r, c.Offset, c.Present != 0)
			got = strings.Join(r.calls, ",") + "|" + result
		}
		if got != c.Want {
			t.Fatalf("case %d %+v: got %s, want %s", i, c, got, c.Want)
		}
	}
}
