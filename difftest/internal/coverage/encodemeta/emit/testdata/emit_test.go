package encodemeta

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"internal/coverage"
	"internal/coverage/slicewriter"
	"io"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"testing"
)

var errTestMetaSeek = errors.New("scripted seek failure")

type emissionSink struct {
	slicewriter.WriteSeeker
	fail  bool
	seeks int
}

func (s *emissionSink) Seek(offset int64, whence int) (int64, error) {
	s.seeks++
	if s.fail {
		return 0, errTestMetaSeek
	}
	return s.WriteSeeker.Seek(offset, whence)
}

func TestGoLeanEncodeMetaEmit(t *testing.T) {
	type descriptor struct {
		name, file, literal int
		line, statements    uint32
	}
	symbol := func(code int) string {
		if code == 0 {
			return ""
		}
		return string(rune(65 + code))
	}
	wire := func(bytes []byte) string {
		parts := make([]string, len(bytes))
		for i, value := range bytes {
			parts[i] = strconv.Itoa(int(value))
		}
		return ":" + strings.Join(parts, ",")
	}
	var rows bytes.Buffer
	observe := func(fail bool, functions []descriptor) {
		t.Helper()
		builder, err := NewCoverageMetaDataBuilder("p", "q", "m")
		if err != nil {
			t.Fatal(err)
		}
		if fail {
			rows.WriteByte('1')
		} else {
			rows.WriteByte('0')
		}
		for _, d := range functions {
			builder.AddFunc(coverage.FuncDesc{Funcname: symbol(d.name), Srcfile: symbol(d.file), Lit: d.literal != 0,
				Units: []coverage.CoverableUnit{{StLine: d.line, StCol: 1, EnLine: d.line + 1, EnCol: 2, NxStmts: d.statements}}})
			fmt.Fprintf(&rows, " %d %d %d %d %d", d.name, d.file, d.literal, d.line, d.statements)
		}
		sink := &emissionSink{fail: fail}
		checksum, err := builder.Emit(sink)
		if fail && err != errTestMetaSeek || !fail && err != nil || sink.seeks != 1 {
			t.Fatalf("unexpected Emit outcome: %v, %d seeks", err, sink.seeks)
		}
		data := sink.BytesWritten()
		if len(data) < coverage.CovMetaHeaderSize || !bytes.Equal(data[16:32], checksum[:]) {
			t.Fatal("header digest differs from returned digest")
		}
		length := uint32(len(data))
		if fail {
			length = 0
		}
		if binary.LittleEndian.Uint32(data) != length {
			t.Fatal("incorrect header length")
		}
		pos, err := sink.WriteSeeker.Seek(0, io.SeekCurrent)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&rows, "|%t,%d%s %s\n", fail, pos, wire(checksum[:]), wire(data))
	}
	for i := range 8 {
		values := []descriptor{{0, 0, 0, 127, 128}, {1, 1, 1, 16383, 16384}, {2, 2, 0, 0, 0}}
		observe(i%2 != 0, values[:i/2])
	}
	for _, seed := range []int64{17, 103, 2027} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			list := make([]descriptor, random.Intn(7))
			for i := range list {
				list[i] = descriptor{random.Intn(4), random.Intn(4), random.Intn(2), random.Uint32() >> 1, random.Uint32()}
			}
			observe(random.Intn(2) == 0, list)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_ENCODEMETA_EMIT_ROWS"), rows.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
}
