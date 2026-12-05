package encodemeta

import (
	"bytes"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"testing"
)

var errEmitFirst = errors.New("first sink error")
var errEmitSecond = errors.New("second sink error")

type emitSink struct {
	plans []int
	calls [][]byte
}

func (s *emitSink) Write(data []byte) (int, error) {
	s.calls = append(s.calls, bytes.Clone(data))
	plan := s.plans[0]
	s.plans = s.plans[1:]
	switch plan {
	case 1:
		return len(data) / 2, nil
	case 2:
		return len(data) / 2, errEmitFirst
	case 3:
		return len(data), errEmitSecond
	default:
		return len(data), nil
	}
}
func (*emitSink) Seek(int64, int) (int64, error) { panic("component should not seek") }

func TestGoLeanEncodeMetaEmitParts(t *testing.T) {
	var rows bytes.Buffer
	codes := []error{nil, errEmitFirst, errEmitSecond}
	code := func(err error, shortMessage string) int {
		t.Helper()
		for i, known := range codes {
			if err == known {
				return i
			}
		}
		if err.Error() == shortMessage {
			return 3
		}
		t.Fatalf("unexpected error: %v", err)
		return -1
	}
	wire := func(bytes []byte) string {
		parts := make([]string, len(bytes))
		for i, value := range bytes {
			parts[i] = strconv.Itoa(int(value))
		}
		return ":" + strings.Join(parts, ",")
	}
	observe := func(word uint32, size int, offset int64, prior, plan, second int) {
		t.Helper()
		b, err := NewCoverageMetaDataBuilder("p", "", "")
		if err != nil {
			t.Fatal(err)
		}
		b.werr = codes[prior]
		_, reported := (&emitSink{plans: []int{second}}).Write(make([]byte, 4))
		b.reportWriteError(reported)
		stickyReport := code(b.werr, "short write")
		b.werr = codes[prior]
		sink := &emitSink{plans: []int{plan}}
		b.wrUint32(sink, word)
		if len(sink.calls) != 1 || !bytes.Equal(b.tmp, sink.calls[0]) {
			t.Fatal("unexpected uint32 write")
		}
		wordStatus := code(b.werr, "short write")
		wordError := b.werr
		wordBytes := sink.calls[0]
		payload := make([]byte, size)
		for i := range payload {
			payload[i] = byte(128 + i)
		}
		sink = &emitSink{plans: []int{plan}}
		next, err := b.emitFunc(sink, offset, funcDesc{encoded: payload})
		if len(sink.calls) != 1 || b.werr != wordError {
			t.Fatal("unexpected emitFunc state")
		}
		funcStatus := code(err, "short write emitting coverage meta-data")
		b.werr = codes[prior]
		b.funcs = []funcDesc{{encoded: payload}, {}}
		offsetSink := &emitSink{plans: []int{plan, second}}
		end := b.emitFuncOffsets(offsetSink, offset)
		if len(offsetSink.calls) != 2 {
			t.Fatal("offset writes stopped early")
		}
		fmt.Fprintf(&rows, "%d %d %d %d %d %d|%d %d%s %d,%d%s %d,%d%s%s\n",
			word, size, offset, prior, plan, second, stickyReport, wordStatus, wire(wordBytes),
			next, funcStatus, wire(sink.calls[0]), end, code(b.werr, "short write"), wire(offsetSink.calls[0]), wire(offsetSink.calls[1]))
	}
	for prior := range 3 {
		for plan := range 4 {
			for second := range 4 {
				observe(^uint32(0), 0, -1, prior, plan, second)
			}
		}
	}
	for _, seed := range []int64{17, 103, 2027} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			observe(random.Uint32(), random.Intn(32), int64(int32(random.Uint32())),
				random.Intn(3), random.Intn(4), random.Intn(4))
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_ENCODEMETA_EMITPARTS_ROWS"), rows.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
}
