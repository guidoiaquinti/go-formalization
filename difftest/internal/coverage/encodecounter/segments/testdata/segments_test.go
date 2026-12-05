package encodecounter

import (
	"bytes"
	"errors"
	"fmt"
	"internal/coverage"
	"internal/coverage/decodecounter"
	"internal/coverage/slicewriter"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"testing"
)

type segmentVisitor func(CounterVisitorFn) error

func (v segmentVisitor) VisitFuncs(f CounterVisitorFn) error { return v(f) }

func TestGoLeanEncodeCounterSegments(t *testing.T) {
	// Keep the observed discrepancy reproducible without asking the decoder
	// to interpret footer bytes as a third function payload.
	for _, flavor := range []coverage.CounterFlavor{coverage.CtrRaw, coverage.CtrULeb128} {
		var output bytes.Buffer
		writer := NewCoverageDataWriter(&output, flavor)
		one := segmentVisitor(func(emit CounterVisitorFn) error { return emit(0, 0, []uint32{1}) })
		if err := writer.Write([16]byte{}, nil, one); err != nil {
			t.Fatal(err)
		}
		if err := writer.AppendSegment(nil, one); err != nil {
			t.Fatal(err)
		}
		reader, err := decodecounter.NewCounterDataReader("two segments", bytes.NewReader(output.Bytes()))
		if err != nil {
			t.Fatal(err)
		}
		var payload decodecounter.FuncPayload
		if ok, err := reader.NextFunc(&payload); !ok || err != nil {
			t.Fatalf("first payload: %t, %v", ok, err)
		}
		if ok, err := reader.BeginNextSegment(); !ok || err != nil {
			t.Fatalf("second segment: %t, %v", ok, err)
		}
		if got := reader.NumFunctionsInSegment(); got != 2 {
			t.Fatalf("pinned cumulative-count observation changed: second segment reports %d", got)
		}
		t.Logf("flavor %d: second segment reports 2 functions after its visitor emitted exactly 1", flavor)
	}
	var rows bytes.Buffer
	sentinel := errors.New("visitor failed")
	wire := func(bytes []byte) string {
		fields := make([]string, len(bytes))
		for i, b := range bytes {
			fields[i] = strconv.Itoa(int(b))
		}
		return ":" + strings.Join(fields, ",")
	}
	bit := func(value bool) int {
		if value {
			return 1
		}
		return 0
	}
	observe := func(flavor coverage.CounterFlavor, hash [16]byte, present bool, value []byte,
		count int, counters []uint32, fail bool) {
		t.Helper()
		var args map[string]string
		preambleWriter := NewCoverageDataWriter(&bytes.Buffer{}, flavor)
		if present {
			args = map[string]string{"k": string(value)}
			preambleWriter.stab.Lookup("k")
			preambleWriter.stab.Lookup(string(value))
		}
		preamble := &slicewriter.WriteSeeker{}
		if err := preambleWriter.writeSegmentPreamble(args, preamble); err != nil {
			t.Fatal(err)
		}
		var output bytes.Buffer
		writer := NewCoverageDataWriter(&output, flavor)
		first := segmentVisitor(func(emit CounterVisitorFn) error {
			for i := range count {
				if err := emit(1, uint32(i), counters); err != nil {
					return err
				}
			}
			return nil
		})
		if err := writer.Write(hash, args, first); err != nil {
			t.Fatal(err)
		}
		initial := fmt.Sprintf("%d,%d%s", writer.csh.FcnEntries, writer.segs, wire(output.Bytes()))
		if writer.stab != nil {
			t.Fatal("expected Write to release the string table")
		}
		second := segmentVisitor(func(emit CounterVisitorFn) error {
			if err := emit(2, 0, counters); err != nil {
				return err
			}
			if fail {
				return sentinel
			}
			return nil
		})
		err := writer.AppendSegment(nil, second)
		if fail && err != sentinel || !fail && err != nil || (writer.stab != nil) != fail {
			t.Fatalf("append result: err=%v, string table retained=%t", err, writer.stab != nil)
		}
		fmt.Fprintf(&rows, "%d %d %d %d %d", flavor, bit(present), len(value), bit(fail), count)
		for _, data := range [][]byte{hash[:], value} {
			for _, b := range data {
				fmt.Fprintf(&rows, " %d", b)
			}
		}
		for _, counter := range counters {
			fmt.Fprintf(&rows, " %d", counter)
		}
		fmt.Fprintf(&rows, "|%d,%d%s %s %d,%d,%t%s\n", preambleWriter.csh.StrTabLen, preambleWriter.csh.ArgsLen,
			wire(preamble.BytesWritten()), initial, writer.csh.FcnEntries, writer.segs, fail, wire(output.Bytes()))
	}
	for i := range 8 {
		values := [][]byte{nil, {}, []byte("k"), bytes.Repeat([]byte{255}, 128)}
		observe(coverage.CounterFlavor(1+i%2), [16]byte{}, i%3 != 0, values[i%4], i%4, []uint32{0, 127, 128, ^uint32(0)}, i%2 != 0)
	}
	for _, seed := range []int64{17, 103, 2027} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			var hash [16]byte
			random.Read(hash[:])
			value := make([]byte, random.Intn(12))
			random.Read(value)
			counters := make([]uint32, random.Intn(5))
			for j := range counters {
				counters[j] = random.Uint32()
			}
			observe(coverage.CounterFlavor(1+i%2), hash, i%3 != 0, value, random.Intn(4), counters, i%7 == 0)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_ENCODECOUNTER_SEGMENTS_ROWS"), rows.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
}
