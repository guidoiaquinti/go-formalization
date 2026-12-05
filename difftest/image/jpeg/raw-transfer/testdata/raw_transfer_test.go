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

func TestGoLeanJPEGRawTransfer(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_JPEG_RAW_CASES"))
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
		data := make([]byte, len(numbers)-8)
		for j, n := range numbers[8:] {
			data[j] = byte(n)
		}
		var d decoder
		mode, request := numbers[0], numbers[1]
		d.bits.a, d.bits.n, d.bits.m = uint32(numbers[2]), int32(numbers[3]), uint32(numbers[4])
		d.bytes.i, d.bytes.nUnreadable, d.bytes.j = numbers[5], numbers[6], numbers[7]
		copy(d.bytes.buf[:], data[:d.bytes.j])
		reader := bytes.NewReader(data[d.bytes.j:])
		d.r = reader
		var output []byte
		if mode == 0 {
			output = bytes.Repeat([]byte{165}, request)
			err = d.readFull(output)
		} else {
			err = d.ignore(request)
		}
		code := 0
		if err == io.ErrUnexpectedEOF {
			code = 1
		} else if err != nil {
			t.Fatalf("case %d: unexpected error: %v", i, err)
		}
		var got strings.Builder
		fmt.Fprintf(&got, "%d %d %d %d %d %d %d %d", code, d.bits.a, d.bits.n, d.bits.m, d.bytes.i, d.bytes.nUnreadable, d.bytes.j, reader.Len())
		for _, b := range d.bytes.buf[:d.bytes.j] {
			fmt.Fprintf(&got, " %d", b)
		}
		for _, b := range output {
			fmt.Fprintf(&got, " %d", b)
		}
		if got.String() != want {
			t.Fatalf("case %d (%s): Go %s, Lean %s", i, input, got.String(), want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
