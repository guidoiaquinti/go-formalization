package encodemeta

import (
	"bytes"
	"errors"
	"fmt"
	"internal/coverage"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"testing"
)

type scriptedFileSink struct {
	bytes.Buffer
	plan, capacity, calls int
}

func (s *scriptedFileSink) Write(data []byte) (int, error) {
	s.calls++
	if s.plan == 0 {
		return s.Buffer.Write(data)
	}
	n := min(s.capacity, len(data))
	s.Buffer.Write(data[:n])
	if s.plan == 1 {
		return n, errors.New("scripted error")
	}
	return n, nil
}

func TestGoLeanEncodeMetaFile(t *testing.T) {
	var rows bytes.Buffer
	observe := func(id, mode, gran, plan, capacity int, hash [16]byte, blobs [][]byte) {
		t.Helper()
		sink := &scriptedFileSink{plan: plan, capacity: capacity}
		name := fmt.Sprintf("meta%d", id)
		writer := NewCoverageMetaFileWriter(name, sink)
		if writer.mfname != name || writer.w.Buffered() != 0 || writer.debug ||
			!bytes.Equal(writer.tmp, make([]byte, 64)) || writer.stab.Lookup("") != 0 || writer.stab.Size() != 2 {
			t.Fatal("unexpected constructor state")
		}
		if err := writer.Write(hash, blobs, coverage.CounterMode(mode), coverage.CounterGranularity(gran)); err != nil {
			if plan == 0 {
				t.Fatal(err)
			}
			fmt.Fprintf(&rows, "%d %d %d %d %d %d", id, mode, gran, plan, capacity, len(blobs))
			appendFileFixtureBytes(&rows, hash, blobs)
			fmt.Fprintf(&rows, "|64,1 :%s %s\n", fileWire(sink.Bytes()), err)
		} else {
			fmt.Fprintf(&rows, "%d %d %d %d %d %d", id, mode, gran, plan, capacity, len(blobs))
			appendFileFixtureBytes(&rows, hash, blobs)
			fmt.Fprintf(&rows, "|64,1 :%s -\n", fileWire(sink.Bytes()))
		}
		if sink.calls != 1 {
			t.Fatalf("expected one buffered flush, got %d calls", sink.calls)
		}
	}
	for plan := range 3 {
		observe(0, 0, 0, plan, 0, [16]byte{}, nil)
		observe(1, 1, 1, plan, 56, [16]byte{1, 2}, [][]byte{{}, {0, 255}})
		observe(2, 3, 2, plan, 400, [16]byte{255}, [][]byte{{1, 2}, {}, {3}})
	}
	for _, seed := range []int64{17, 103, 2027} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			var hash [16]byte
			random.Read(hash[:])
			blobs := make([][]byte, random.Intn(7))
			for i := range blobs {
				blobs[i] = make([]byte, random.Intn(23))
				random.Read(blobs[i])
			}
			observe(random.Intn(10), random.Intn(256), random.Intn(256), random.Intn(3), random.Intn(220), hash, blobs)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_ENCODEMETA_FILE_ROWS"), rows.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
}

func appendFileFixtureBytes(rows *bytes.Buffer, hash [16]byte, blobs [][]byte) {
	for _, b := range hash {
		fmt.Fprintf(rows, " %d", b)
	}
	for _, blob := range blobs {
		fmt.Fprintf(rows, " %d", len(blob))
		for _, b := range blob {
			fmt.Fprintf(rows, " %d", b)
		}
	}
}

func fileWire(data []byte) string {
	fields := make([]string, len(data))
	for i, b := range data {
		fields[i] = strconv.Itoa(int(b))
	}
	return strings.Join(fields, ",")
}
