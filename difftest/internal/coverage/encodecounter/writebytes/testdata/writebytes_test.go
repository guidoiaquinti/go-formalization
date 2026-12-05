package encodecounter

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"testing"
)

type scriptedCounterSink struct {
	plans []int
	calls [][]byte
	err   error
}

func (s *scriptedCounterSink) Write(data []byte) (int, error) {
	s.calls = append(s.calls, bytes.Clone(data))
	if len(s.plans) == 0 {
		return len(data), nil
	}
	plan := s.plans[0]
	s.plans = s.plans[1:]
	switch plan {
	case 1:
		return max(1, len(data)/2), nil
	case 2:
		return len(data) / 2, s.err
	case 3:
		return len(data), s.err
	case 4:
		return 0, s.err
	default:
		return len(data), nil
	}
}

func TestGoLeanEncodeCounterWriteBytes(t *testing.T) {
	var rows bytes.Buffer
	sentinel := errors.New("scripted sink error")
	calls := func(sink *scriptedCounterSink) string {
		var out strings.Builder
		out.WriteByte(':')
		for _, data := range sink.calls {
			fields := make([]string, len(data))
			for i, b := range data {
				fields[i] = strconv.Itoa(int(b))
			}
			fmt.Fprintf(&out, "[%s]", strings.Join(fields, ","))
		}
		return out.String()
	}
	status := func(err error, prefix string) int {
		t.Helper()
		if err == nil {
			return 0
		}
		switch err.Error() {
		case prefix + sentinel.Error():
			return 1
		case prefix + io.ErrShortWrite.Error():
			return 2
		default:
			t.Fatalf("unexpected error: %v", err)
			return -1
		}
	}
	observe := func(size, buffered, sticky, length int, plans []int) {
		t.Helper()
		sink := &scriptedCounterSink{err: sentinel}
		writer := &CoverageDataWriter{w: bufio.NewWriterSize(sink, size)}
		initial := make([]byte, buffered)
		for i := range initial {
			initial[i] = byte(i)
		}
		if _, err := writer.w.Write(initial); err != nil {
			t.Fatal(err)
		}
		if sticky != 0 {
			if sticky == 1 {
				sink.plans = []int{4}
			} else {
				sink.plans = []int{1}
			}
			if got := status(writer.w.Flush(), ""); got != sticky {
				t.Fatalf("initial sticky error=%d, want %d", got, sticky)
			}
		}
		buffered = writer.w.Buffered()
		sink.plans, sink.calls = plans, nil
		input := make([]byte, length)
		for i := range input {
			input[i] = byte(128 + i)
		}
		fmt.Fprintf(&rows, "%d %d %d %d", size, buffered, sticky, length)
		for _, plan := range plans {
			fmt.Fprintf(&rows, " %d", plan)
		}
		err := writer.writeBytes(input)
		if len(input) == 0 && (err != nil || len(sink.calls) != 0 || writer.w.Buffered() != buffered) {
			t.Fatal("empty write should be a no-op")
		}
		fmt.Fprintf(&rows, "|%d,%d%s", status(err, "error writing counter data: "), writer.w.Buffered(), calls(sink))
		err = writer.w.Flush()
		fmt.Fprintf(&rows, " %d,%d%s\n", status(err, ""), writer.w.Buffered(), calls(sink))
	}
	for _, size := range []int{2, 8, 16} {
		for _, length := range []int{0, size - 1, size, size + 1} {
			for plan := range 5 {
				observe(size, size/2, 0, length, []int{plan})
			}
		}
	}
	for _, seed := range []int64{17, 103, 2027} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			size := 2 + random.Intn(31)
			buffered, sticky := random.Intn(size+1), random.Intn(3)
			if sticky != 0 {
				buffered = max(2, buffered)
			}
			plans := make([]int, 4)
			for i := range plans {
				plans[i] = random.Intn(5)
			}
			observe(size, buffered, sticky, random.Intn(65), plans)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_ENCODECOUNTER_WRITEBYTES_ROWS"), rows.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
}
