package runtime_test

import (
	"bufio"
	"encoding/binary"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanInterfaceBoxing(t *testing.T) {
	if binary.NativeEndian.Uint16([]byte{1, 0}) != 1 {
		t.Fatal("interface boxing replay requires little endian")
	}
	f, err := os.Open(os.Getenv("GOLEAN_RUNTIME_INTERFACE_BOXING"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	count := 60128
	if override := os.Getenv("GOLEAN_RUNTIME_INTERFACE_BOXING_COUNT"); override != "" {
		count, err = strconv.Atoi(override)
		if err != nil || count <= 0 {
			t.Fatalf("invalid replay count %q", override)
		}
	}
	dec := gob.NewDecoder(bufio.NewReader(f))
	format := func(xs []byte) string {
		parts := make([]string, len(xs))
		for i, x := range xs {
			parts[i] = strconv.Itoa(int(x))
		}
		return strings.Join(parts, ",")
	}
	for i := 0; ; i++ {
		var c struct {
			Value, Other                 uint64
			PointerPresent, SlicePresent bool
			Capacity                     int
			Bytes                        []byte
			Want                         string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && i == count {
				t.Logf("%d direct native rows", i)
				return
			}
			t.Fatalf("row %d: %v", i, err)
		}
		var got, want []string
		inputs := [3]uint64{c.Value & 0xffff, c.Value & 0xffffffff, c.Value}
		for j, v := range runtime.GoLeanIntegerBoxes(c.Value) {
			entry := "allocated"
			if v.Static {
				entry = fmt.Sprintf("%d:%d", v.Value, v.Offset)
			}
			if v.Fresh == v.Static {
				t.Fatalf("row %d numeric width index %d: inconsistent storage reuse %+v", i, j, v)
			}
			got = append(got, fmt.Sprintf("%s:%d", entry, v.Value))
			n := inputs[j]
			expected := "allocated"
			if n <= 255 {
				expected = fmt.Sprintf("%d:0", n)
			}
			want = append(want, fmt.Sprintf("%s:%d", expected, n))
		}
		typed, raw := runtime.GoLeanBoxTyped(c.Value, c.Other, c.PointerPresent)
		if !typed.Copied || !raw.Copied {
			t.Fatalf("row %d: generic box copied incorrect pointer identity", i)
		}
		pointed, expectedPointed := "nil", "nil"
		if typed.Pointee != nil {
			pointed = strconv.FormatUint(*typed.Pointee, 10)
		}
		if c.PointerPresent {
			expectedPointed = strconv.FormatUint(c.Other, 10)
		}
		got = append(got, fmt.Sprintf("allocated:%d:%s", typed.Number, pointed), fmt.Sprintf("allocated:%d:%d", raw.Number, raw.Other))
		want = append(want, fmt.Sprintf("allocated:%d:%s", c.Value, expectedPointed), fmt.Sprintf("allocated:%d:%d", c.Value, c.Other))
		var buf []byte
		if c.SlicePresent {
			buf = make([]byte, len(c.Bytes), c.Capacity)
			copy(buf, c.Bytes)
		}
		str := string(c.Bytes)
		sz, ss, bz, bs, valid, boxedString, boxedSlice := runtime.GoLeanBoxHeaders(str, buf)
		if !valid {
			t.Fatalf("row %d: header reuse does not match its zero or fresh storage", i)
		}
		if len(buf) > 0 {
			buf[0] ^= 255
			if boxedSlice[0] != buf[0] || boxedString[0] != c.Bytes[0] {
				t.Fatalf("row %d: boxed slice no longer aliases its input or modified the string", i)
			}
			buf[0] ^= 255
		}
		got = append(got, fmt.Sprintf("%s:%t:%s", region(sz), ss, format([]byte(boxedString))), fmt.Sprintf("%s:%t:%s", region(bz), bs, formatSlice(boxedSlice, format)))
		expectedSlice := "nil"
		if c.SlicePresent {
			expectedSlice = fmt.Sprintf("%d:%s", c.Capacity, format(c.Bytes))
		}
		want = append(want, fmt.Sprintf("%s:%t:%s", region(len(c.Bytes) == 0), len(c.Bytes) != 0, format(c.Bytes)), fmt.Sprintf("%s:%t:%s", region(!c.SlicePresent), c.SlicePresent, expectedSlice))
		a, b := strings.Join(got, "|"), strings.Join(want, "|")
		if a != b || c.Want != b {
			t.Fatalf("row %d: native %q, Lean %q, want %q", i, a, c.Want, b)
		}
	}
}

func formatSlice(b []byte, format func([]byte) string) string {
	if b == nil {
		return "nil"
	}
	return fmt.Sprintf("%d:%s", cap(b), format(b))
}

func region(zero bool) string {
	if zero {
		return "zero"
	}
	return "allocated"
}
