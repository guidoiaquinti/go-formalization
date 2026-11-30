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

func TestGoLeanRawAllocation(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_RUNTIME_RAW_ALLOCATION"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	expected := 60122
	if value := os.Getenv("GOLEAN_RUNTIME_RAW_ALLOCATION_COUNT"); value != "" {
		expected, err = strconv.Atoi(value)
		if err != nil || expected <= 0 {
			t.Fatalf("invalid fixture count %q", value)
		}
	}
	for i := 0; ; i++ {
		var c struct {
			Size             int
			Scratch, Header  bool
			ByteCap, RuneCap int
			Want             string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && i == expected {
				t.Logf("%d direct native rows", i)
				return
			}
			t.Fatalf("row %d: %v", i, err)
		}
		format := func(v runtime.GoLeanRawStringViews) string {
			if !v.Initialized || !v.Preserved {
				t.Fatalf("row %d size %d: string contents or scratch overwrite mismatch: %+v", i, c.Size, v)
			}
			return fmt.Sprintf("%d:%d:%d:%t:%t", v.StringLength, v.SliceLength, v.Capacity, v.Shared, v.Scratch)
		}
		raw := format(runtime.GoLeanRawString(c.Size))
		tmp := format(runtime.GoLeanRawStringTmp(c.Size, c.Scratch))
		bl, bc, bz, rl, rc, rz := runtime.GoLeanRawSlices(c.Size)
		meta := "nil"
		var ptr *string
		if c.Header {
			str := strings.Repeat("a", c.Size)
			ptr = &str
		}
		same, data, size := runtime.GoLeanStringStruct(ptr)
		if !same || !data {
			t.Fatalf("row %d size %d: string header changed identity or data pointer", i, c.Size)
		}
		if c.Header {
			meta = fmt.Sprintf("1:%d", size)
		}
		got := fmt.Sprintf("%s|%s|%d:%d:%d|%d:%d:%d|%s", raw, tmp, bl, bc, bz, rl, rc, rz*4, meta)
		scratch := c.Scratch && c.Size <= 32
		tmpCap := c.Size
		if scratch {
			tmpCap = 32
		}
		meta = "nil"
		if c.Header {
			meta = fmt.Sprintf("1:%d", c.Size)
		}
		want := fmt.Sprintf("%d:%d:%d:%t:false|%d:%d:%d:%t:%t|%d:%d:%d|%d:%d:%d|%s",
			c.Size, c.Size, c.Size, c.Size > 0, c.Size, c.Size, tmpCap, c.Size > 0, scratch,
			c.Size, c.ByteCap, c.ByteCap-c.Size, c.Size, c.RuneCap, 4*(c.RuneCap-c.Size), meta)
		if got != want || c.Want != want {
			t.Fatalf("row %d size %d scratch %t header %t: Go %q, Lean %q, want %q", i, c.Size, c.Scratch, c.Header, got, c.Want, want)
		}
	}
}
