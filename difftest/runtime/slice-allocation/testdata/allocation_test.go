package runtime_test

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanSliceAllocation(t *testing.T) {
	if strconv.IntSize != 64 || runtime.GOOS == "ios" {
		t.Fatal("slice allocation fixture requires a 64-bit runtime with a 48-bit heap")
	}
	f, err := os.Open(os.Getenv("GOLEAN_RUNTIME_SLICE_ALLOCATION"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	count := 180266
	if override := os.Getenv("GOLEAN_RUNTIME_SLICE_ALLOCATION_COUNT"); override != "" {
		count, err = strconv.Atoi(override)
		if err != nil || count <= 0 {
			t.Fatalf("invalid replay count %q", override)
		}
	}
	dec := gob.NewDecoder(bufio.NewReader(f))
	for row := 0; ; row++ {
		var c struct {
			Mode, Kind, Width int
			Length, Capacity  int64
			From, To          int
			Want              string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && row == count {
				t.Logf("%d direct native rows", row)
				return
			}
			t.Fatalf("row %d: %v", row, err)
		}
		var got, want string
		width := int64(c.Width)
		outOfRange := func(n int64) bool { return n < 0 || (width != 0 && n > (1<<48)/width) }
		switch c.Mode {
		case 0:
			expected := fmt.Sprintf("ok:%d", width*c.Capacity)
			if outOfRange(c.Length) {
				expected = "len"
			} else if outOfRange(c.Capacity) || c.Length > c.Capacity {
				expected = "cap"
			}
			observe := func(widened bool) string {
				return sliceAllocationOutcome(func() string {
					size, zeros := runtime.GoLeanSliceAllocations(c.Kind, c.Length, c.Capacity, widened)
					if !zeros {
						t.Fatalf("row %d: allocation was nil or uninitialized", row)
					}
					return fmt.Sprintf("ok:%d", size)
				})
			}
			got = observe(false) + "|" + observe(true)
			want = expected + "|" + expected
		case 1:
			got = sliceAllocationOutcome(func() string {
				values, fresh := runtime.GoLeanMakeSliceCopy(c.Kind, int(c.Length), int(c.Capacity))
				if !fresh {
					t.Fatalf("row %d: copy lost element identity or reused its source allocation", row)
				}
				return sliceAllocWords(values)
			})
			if outOfRange(c.Length) {
				want = "len"
			} else if c.Width != 0 {
				values := make([]uint64, c.Length)
				for i := range min(c.Length, c.Capacity) {
					values[i] = uint64(i) + 1
				}
				want = sliceAllocWords(values)
			}
		case 2:
			n, storage := runtime.GoLeanSliceCopy(c.Width, int(c.Length), int(c.Capacity), c.From, c.To)
			expectedN := min(c.Length, c.Capacity)
			var expected [32]byte
			for i := range expected {
				expected[i] = byte(i)
			}
			width := c.Width * int(expectedN)
			before := expected
			for i := range width {
				expected[c.To+i] = before[c.From+i]
			}
			got = fmt.Sprintf("%d:%s", n, sliceAllocBytes(storage))
			want = fmt.Sprintf("%d:%s", expectedN, sliceAllocBytes(expected))
		case 3:
			got = sliceAllocationOutcome(func() string { runtime.GoLeanPanicMakeSliceLength(); return "ok" })
			want = "len"
		case 4:
			got = sliceAllocationOutcome(func() string { runtime.GoLeanPanicMakeSliceCapacity(); return "ok" })
			want = "cap"
		}
		if got != want || c.Want != want {
			t.Fatalf("row %d %+v: native %q, Lean %q, want %q", row, c, got, c.Want, want)
		}
	}
}

func sliceAllocationOutcome(f func() string) (out string) {
	defer func() {
		switch v := recover(); v {
		case nil:
		default:
			if e, ok := v.(runtime.Error); ok && fmt.Sprintf("%T", v) == "runtime.errorString" {
				switch e.Error() {
				case "runtime error: makeslice: len out of range":
					out = "len"
					return
				case "runtime error: makeslice: cap out of range":
					out = "cap"
					return
				}
			}
			panic(v)
		}
	}()
	return f()
}

func sliceAllocBytes(data [32]byte) string {
	values := make([]uint64, len(data))
	for i, x := range data {
		values[i] = uint64(x)
	}
	return sliceAllocWords(values)
}

func sliceAllocWords(data []uint64) string {
	fields := make([]string, len(data))
	for i, x := range data {
		fields[i] = strconv.FormatUint(x, 10)
	}
	return strings.Join(fields, ",")
}
