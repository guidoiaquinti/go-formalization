package jpeg

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanJPEGRefine(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_JPEG_REFINE_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for i := 1; scanner.Scan(); i++ {
		input, want, found := strings.Cut(scanner.Text(), "|")
		if !found {
			t.Fatalf("case %d: missing expected state", i)
		}
		fields := strings.Fields(input)
		numbers := make([]int64, len(fields))
		for j, field := range fields {
			numbers[j], err = strconv.ParseInt(field, 10, 64)
			if err != nil {
				t.Fatal(err)
			}
		}
		data := make([]byte, len(numbers)-10)
		for j, n := range numbers[10:] {
			data[j] = byte(n)
		}
		mode, zig, stop, nz, delta := numbers[0], int32(numbers[1]), int32(numbers[2]), int32(numbers[3]), int32(numbers[4])
		var d decoder
		var b block
		for j := range b {
			if (numbers[7]+int64(j))%3 != 0 {
				b[j] = int32((numbers[7]+17*int64(j))%255 - 127)
			}
		}
		d.eobRun = uint16(numbers[5])
		d.bits.a, d.bits.n = uint32(numbers[8]), int32(numbers[9])
		if d.bits.n != 0 {
			d.bits.m = 1 << (d.bits.n - 1)
		}
		reader := bytes.NewReader(data)
		d.r = reader
		var code int
		var pos int32
		if mode == 0 {
			pos, err = d.refineNonZeroes(&b, zig, stop, nz, delta)
		} else {
			h := huffman{nCodes: 1}
			h.vals[0] = byte(numbers[6])
			for j := range h.minCodes {
				h.minCodes[j], h.maxCodes[j], h.valsIndices[j] = -1, -1, -1
			}
			h.minCodes[0], h.maxCodes[0], h.valsIndices[0] = 0, 0, 0
			for j := range 128 {
				h.lut[j] = uint16(h.vals[0])<<8 | 2
			}
			err, code = invokeRefine(&d, &b, &h, zig, stop, delta)
		}
		switch err {
		case nil:
		case errShortHuffmanData:
			code = 1
		case errMissingFF00:
			code = 2
		case FormatError("uninitialized Huffman table"):
			code = 4
		case FormatError("bad Huffman code"):
			code = 5
		case FormatError("unexpected Huffman code"):
			code = 6
		case FormatError("too many coefficients"):
			code = 7
		default:
			t.Fatalf("case %d: unexpected error: %v", i, err)
		}
		var got strings.Builder
		fmt.Fprintf(&got, "%d %d %d %d %d %d %d %d %d %d", code, pos, d.eobRun,
			d.bits.a, d.bits.n, d.bits.m, d.bytes.i, d.bytes.nUnreadable, d.bytes.j, reader.Len())
		for _, v := range b {
			fmt.Fprintf(&got, " %d", v)
		}
		if got.String() != want {
			t.Fatalf("case %d (%s): Go %s, Lean %s", i, input, got.String(), want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}

func invokeRefine(d *decoder, b *block, h *huffman, zig, stop, delta int32) (err error, code int) {
	defer func() {
		if r := recover(); r != nil {
			if r != "unreachable" {
				panic(r)
			}
			code = 8
		}
	}()
	return d.refine(b, h, zig, stop, delta), 0
}
