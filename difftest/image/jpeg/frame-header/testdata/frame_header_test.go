package jpeg

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanJPEGFrameHeader(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_JPEG_FRAME_HEADER_CASES"))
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
		numbers := make([]int, len(fields))
		for j, field := range fields {
			numbers[j], err = strconv.Atoi(field)
			if err != nil {
				t.Fatal(err)
			}
		}
		data := make([]byte, len(numbers)-2)
		for j, v := range numbers[2:] {
			data[j] = byte(v)
		}
		reader := bytes.NewReader(data)
		d := decoder{r: reader, nComp: numbers[1], width: 11, height: 13}
		for j := range 18 {
			d.tmp[j] = 165
		}
		var code int
		switch err := d.processSOF(numbers[0]); err {
		case nil:
		case FormatError("multiple SOF markers"):
			code = 1
		case UnsupportedError("number of components"):
			code = 2
		case io.ErrUnexpectedEOF:
			code = 3
		case UnsupportedError("precision"):
			code = 4
		case FormatError("SOF has wrong length"):
			code = 5
		case FormatError("repeated component identifier"):
			code = 6
		case FormatError("bad Tq value"):
			code = 7
		case FormatError("luma/chroma subsampling ratio"):
			code = 8
		case errUnsupportedSubsamplingRatio:
			code = 9
		default:
			t.Fatalf("case %d: unexpected error: %v", i, err)
		}
		var got strings.Builder
		fmt.Fprintf(&got, "%d %d %d %d %d %d %d %d %d", code, d.nComp, d.width, d.height, d.maxH, d.maxV, d.bytes.i, d.bytes.j, reader.Len())
		for _, b := range d.tmp[:18] {
			fmt.Fprintf(&got, " %d", b)
		}
		for _, c := range d.comp {
			fmt.Fprintf(&got, " %d %d %d %d %d %d", c.c, c.tq, c.h, c.v, c.expandH, c.expandV)
		}
		if got.String() != want {
			t.Fatalf("case %d (%s): Go %s, Lean %s", i, input, got.String(), want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
