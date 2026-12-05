package decodemeta

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"internal/coverage"
	"io"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"testing"
)

type testMetaReadError struct{ err error }

func (r testMetaReadError) Read([]byte) (int, error) { return 0, r.err }

func TestGoLeanDecodeMetaFileParts(t *testing.T) {
	var rows bytes.Buffer
	sentinel := errors.New("source error")
	observe := func(entries uint64, mode, gran byte, hash [16]byte, plan int, data []byte) {
		t.Helper()
		var source io.Reader = bytes.NewReader(data)
		if plan == 2 {
			source = testMetaReadError{sentinel}
		}
		if plan == 0 && len(data) == 0 {
			plan = 1
		}
		r := CoverageMetaFileReader{
			hdr: coverage.MetaFileHeader{Entries: entries, CMode: coverage.CounterMode(mode),
				CGranularity: coverage.CounterGranularity(gran), MetaFileHash: hash},
			fileRdr: bufio.NewReader(source),
		}
		if r.NumPackages() != entries || byte(r.CounterMode()) != mode ||
			byte(r.CounterGranularity()) != gran || r.FileHash() != hash {
			t.Fatal("header accessors changed a field")
		}
		got, err := r.rdUint64()
		want, code := uint64(0), 0
		switch {
		case plan == 1:
			code = 1
			if err != io.EOF {
				t.Fatalf("expected EOF, got %v", err)
			}
		case plan == 2:
			code = 2
			if err != sentinel {
				t.Fatalf("expected source error, got %v", err)
			}
		case len(data) < 8:
			code = 3
			if err == nil || err.Error() != "premature end of file on read" {
				t.Fatalf("expected short read, got %v", err)
			}
		default:
			want = binary.LittleEndian.Uint64(data)
			if err != nil {
				t.Fatal(err)
			}
		}
		if got != want || len(r.tmp) != 8 {
			t.Fatalf("read value=%d scratch=%d, wanted value=%d scratch=8", got, len(r.tmp), want)
		}
		fmt.Fprintf(&rows, "%d %d %d %d", entries, mode, gran, plan)
		for _, b := range hash {
			fmt.Fprintf(&rows, " %d", b)
		}
		for _, b := range data[:min(8, len(data))] {
			fmt.Fprintf(&rows, " %d", b)
		}
		hashValue := r.FileHash()
		hashBytes := make([]string, len(hashValue))
		for i, b := range hashValue {
			hashBytes[i] = strconv.Itoa(int(b))
		}
		fmt.Fprintf(&rows, "|%d,%d,%d :%s ", r.NumPackages(), r.CounterMode(), r.CounterGranularity(), strings.Join(hashBytes, ","))
		if code != 0 {
			fmt.Fprintf(&rows, "error:%d\n", code)
		} else {
			fmt.Fprintf(&rows, "ok:%d\n", got)
		}
	}
	for i := range 10 {
		observe(^uint64(0), byte(i), 255, [16]byte{255}, 0, bytes.Repeat([]byte{255}, i))
	}
	for _, seed := range []int64{17, 103, 2027} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			var hash [16]byte
			random.Read(hash[:])
			data := make([]byte, random.Intn(15))
			random.Read(data)
			plan := 0
			if i%4 == 0 {
				plan = 2
			}
			observe(random.Uint64(), byte(random.Uint32()), byte(random.Uint32()), hash, plan, data)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_DECODEMETA_FILEPARTS_ROWS"), rows.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
}
