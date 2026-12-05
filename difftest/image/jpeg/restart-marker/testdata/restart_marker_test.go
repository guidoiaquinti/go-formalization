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

func TestGoLeanJPEGRestartMarker(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_JPEG_RESTART_MARKER_CASES"))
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
		data := make([]byte, len(numbers)-4)
		for j, n := range numbers[4:] {
			data[j] = byte(n)
		}
		var d decoder
		expected := byte(numbers[0])
		d.tmp[0], d.tmp[1] = byte(numbers[1]), byte(numbers[2])
		d.bytes.j = numbers[3]
		copy(d.bytes.buf[:], data[:d.bytes.j])
		reader := bytes.NewReader(data[d.bytes.j:])
		d.r = reader
		var code int
		switch err := d.findRST(expected); err {
		case nil:
		case FormatError("bad RST marker"):
			code = 1
		case io.ErrUnexpectedEOF:
			code = 2
		default:
			t.Fatalf("case %d: unexpected error: %v", i, err)
		}
		var got strings.Builder
		fmt.Fprintf(&got, "%d %d %d %d %d %d", code, d.tmp[0], d.tmp[1], d.bytes.i, d.bytes.j, reader.Len())
		for _, b := range d.bytes.buf[:d.bytes.j] {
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
