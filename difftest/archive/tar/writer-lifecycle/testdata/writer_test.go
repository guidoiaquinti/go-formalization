package tar

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

var goLeanSinkError = errors.New("scripted tar sink")

type goLeanWriterSink struct {
	calls   int
	failAt  int
	partial int
	events  []string
	capture bool
}

func (s *goLeanWriterSink) Write(data []byte) (int, error) {
	if !s.capture {
		return len(data), nil
	}
	s.calls++
	size := len(data)
	var err error
	if s.calls == s.failAt {
		size = min(size, s.partial)
		err = goLeanSinkError
	}
	var b byte
	if len(data) != 0 {
		b = data[0]
		for _, x := range data {
			if x != b {
				panic("nonuniform body or padding")
			}
		}
	}
	s.events = append(s.events, fmt.Sprintf("%d:%d:%d", len(data), size, b))
	return size, err
}

func goLeanStatus(err error) string {
	switch err {
	case nil:
		return "ok"
	case ErrWriteTooLong:
		return "long"
	case ErrWriteAfterClose:
		return "closed"
	case goLeanSinkError:
		return "sink"
	default:
		var n int
		if _, scan := fmt.Sscanf(err.Error(), "archive/tar: missed writing %d bytes", &n); scan == nil {
			return fmt.Sprintf("missed%d", n)
		}
		panic(err)
	}
}

func TestGoLeanTarWriterLifecycle(t *testing.T) {
	out, err := os.Create(os.Getenv("GOLEAN_TAR_WRITER_LIFECYCLE"))
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	writer := bufio.NewWriter(out)
	type operation struct{ opcode, size int }
	add := func(size, hasHeader, failAt, partial int, ops []operation) {
		sink := &goLeanWriterSink{failAt: failAt, partial: partial}
		tw := NewWriter(sink)
		if current, ok := tw.curr.(*regFileWriter); tw.w != sink || !ok || current.w != sink ||
			tw.hdr.Name != "" || tw.blk != (block{}) {
			t.Fatal("NewWriter returned unexpected initial state")
		}
		state := func() string {
			return fmt.Sprintf("%d:%d:%s:%d", tw.curr.logicalRemaining(), tw.pad, goLeanStatus(tw.err), sink.calls)
		}
		trace := []string{state()}
		if hasHeader != 0 {
			if err := tw.WriteHeader(&Header{Name: "regular", Mode: 0600, Typeflag: TypeReg,
				Size: int64(size), Format: FormatUSTAR}); err != nil {
				t.Fatal(err)
			}
		}
		sink.capture = true
		fmt.Fprintf(writer, "%d %d %d %d", size, hasHeader, failAt, partial)
		for _, op := range ops {
			var n int
			var err error
			sink.events = sink.events[:0]
			switch op.opcode {
			case 0:
				n, err = tw.Write(bytes.Repeat([]byte{byte(op.size%251 + 1)}, op.size))
			case 1:
				err = tw.Flush()
			case 2:
				err = tw.Close()
			}
			trace = append(trace, fmt.Sprintf("%d:%s:%s[%s]", n, goLeanStatus(err), state(), strings.Join(sink.events, ",")))
			fmt.Fprintf(writer, " %d %d", op.opcode, op.size)
		}
		fmt.Fprintf(writer, "\t%s\n", strings.Join(trace, " | "))
	}
	for _, size := range []int{0, 1, 2, 511, 512, 513} {
		for hasHeader := range 2 {
			for failAt := range 6 {
				for _, partial := range []int{0, 1, 512} {
					for _, ops := range [][]operation{
						{{0, 0}, {0, size + 1}, {1, 0}, {2, 0}, {2, 0}, {0, 0}},
						{{1, 0}, {0, size / 2}, {2, 0}, {2, 0}, {1, 0}},
						{{0, size}, {2, 0}, {0, 1}, {2, 0}},
					} {
						add(size, hasHeader, failAt, partial, ops)
					}
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 512))
		for i := range 16800 {
			size := random.IntN(701)
			ops := []operation{{1, 0}, {0, size / 2}, {0, size - size/2}, {1, 0}, {2, 0}, {2, 0}}
			if i%2 == 0 {
				for j := range ops {
					ops[j] = operation{random.IntN(3), random.IntN(725)}
				}
				ops[4], ops[5] = operation{2, 0}, operation{0, 1}
			}
			add(size, i%3%2, random.IntN(9), random.IntN(725), ops)
		}
	}
	if err := writer.Flush(); err != nil {
		t.Fatal(err)
	}
}
