package encodecounter

import (
	"bytes"
	"errors"
	"fmt"
	"internal/coverage"
	"internal/coverage/slicewriter"
	"io"
	"math"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"testing"
)

type goLeanVisitor func(CounterVisitorFn) error

func (v goLeanVisitor) VisitFuncs(f CounterVisitorFn) error { return v(f) }

func TestGoLeanEncodeCounterParts(t *testing.T) {
	var rows bytes.Buffer
	sentinel := errors.New("visitor failed")
	wire := func(data []byte) string {
		fields := make([]string, len(data))
		for i, b := range data {
			fields[i] = strconv.Itoa(int(b))
		}
		return ":" + strings.Join(fields, ",")
	}
	bit := func(v bool) int {
		if v {
			return 1
		}
		return 0
	}
	newSeeker := func(data []byte, offset int) *slicewriter.WriteSeeker {
		t.Helper()
		w := &slicewriter.WriteSeeker{}
		if n, err := w.Write(data); err != nil || n != len(data) {
			t.Fatalf("initialize seeker: %d %v", n, err)
		}
		if _, err := w.Seek(int64(offset), io.SeekStart); err != nil {
			t.Fatal(err)
		}
		return w
	}
	cursor := func(w *slicewriter.WriteSeeker) int64 {
		t.Helper()
		pos, err := w.Seek(0, io.SeekCurrent)
		if err != nil {
			t.Fatal(err)
		}
		return pos
	}
	observe := func(flavor coverage.CounterFlavor, segments uint32, entries uint64, stringsLen, argsLen uint32,
		hash [16]byte, initial []byte, offset int, include, fail bool, pkg, fn uint32, counters []uint32) {
		t.Helper()
		var output bytes.Buffer
		writer := NewCoverageDataWriter(&output, flavor)
		if writer.cflavor != flavor || len(writer.tmp) != 64 || !bytes.Equal(writer.tmp, make([]byte, 64)) ||
			writer.segs != 0 || writer.csh != (coverage.CounterSegmentHeader{}) || writer.debug ||
			writer.stab == nil || writer.stab.Lookup("") != 0 {
			t.Fatal("unexpected constructor state")
		}
		var table bytes.Buffer
		if err := writer.stab.Write(&table); err != nil || !bytes.Equal(table.Bytes(), []byte{1, 0}) {
			t.Fatalf("unexpected constructor string table: %v, %v", table.Bytes(), err)
		}
		fmt.Fprintf(&rows, "%d %d %d %d %d %d %d %d %d %d %d", flavor, segments, len(initial), offset, entries,
			stringsLen, argsLen, bit(fail), bit(include), pkg, fn)
		for _, data := range [][]byte{hash[:], initial} {
			for _, b := range data {
				fmt.Fprintf(&rows, " %d", b)
			}
		}
		for _, value := range counters {
			fmt.Fprintf(&rows, " %d", value)
		}
		fmt.Fprintf(&rows, "|%d,%d,%d,%d", writer.cflavor, len(writer.tmp), table.Bytes()[0], writer.segs)
		if err := writer.writeHeader(hash); err != nil {
			t.Fatal(err)
		}
		if err := writer.w.Flush(); err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&rows, " %s", wire(output.Bytes()))
		output.Reset()
		writer.segs = segments
		if err := writer.writeFooter(); err != nil {
			t.Fatal(err)
		}
		if err := writer.w.Flush(); err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&rows, " %d%s", writer.segs, wire(output.Bytes()))
		padding := newSeeker(initial, offset)
		if err := padToFourByteBoundary(padding); err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&rows, " %d%s", cursor(padding), wire(padding.BytesWritten()))
		patch := newSeeker(initial, offset)
		writer.csh = coverage.CounterSegmentHeader{FcnEntries: entries, StrTabLen: stringsLen, ArgsLen: argsLen}
		if err := writer.patchSegmentHeader(patch); err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&rows, " %d%s", cursor(patch), wire(patch.BytesWritten()))
		payload := &slicewriter.WriteSeeker{}
		err := writer.writeCounters(goLeanVisitor(func(emit CounterVisitorFn) error {
			if include {
				if err := emit(pkg, fn, counters); err != nil {
					return err
				}
			}
			if fail {
				return sentinel
			}
			return nil
		}), payload)
		if fail && err != sentinel || !fail && err != nil {
			t.Fatalf("unexpected visitor result: %v", err)
		}
		fmt.Fprintf(&rows, " %d,%t%s\n", writer.csh.FcnEntries, err != nil, wire(payload.BytesWritten()))
	}
	for i := range 8 {
		observe(coverage.CounterFlavor(1+i%2), math.MaxUint32, math.MaxUint64, 0, 1, [16]byte{}, make([]byte, i), i/2,
			i%3 != 0, i%2 == 0, 127, 128, []uint32{0, 127, 128, 16383, 16384, math.MaxUint32})
	}
	for _, seed := range []int64{17, 103, 2027} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			var hash [16]byte
			random.Read(hash[:])
			initial := make([]byte, random.Intn(32))
			random.Read(initial)
			counters := make([]uint32, random.Intn(8))
			for j := range counters {
				counters[j] = random.Uint32()
			}
			observe(coverage.CounterFlavor(1+i%2), random.Uint32(), random.Uint64(), random.Uint32(), random.Uint32(),
				hash, initial, random.Intn(len(initial)+1), i%4 != 0, i%3 == 0, random.Uint32(), random.Uint32(), counters)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_ENCODECOUNTER_PARTS_ROWS"), rows.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
}
