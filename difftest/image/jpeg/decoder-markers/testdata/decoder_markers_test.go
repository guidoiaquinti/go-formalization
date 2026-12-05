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

func TestGoLeanJPEGDecoderMarkers(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_JPEG_DECODER_MARKER_CASES"))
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
		data := make([]byte, len(numbers)-3)
		for j, n := range numbers[3:] {
			data[j] = byte(n)
		}
		mode, request, flags := numbers[0], numbers[1], numbers[2]
		d := decoder{ri: 42, jfif: flags&1 != 0, adobeTransformValid: flags&2 != 0, adobeTransform: 7}
		copy(d.tmp[:12], bytes.Repeat([]byte{165}, 12))
		reader := bytes.NewReader(data)
		d.r = reader
		switch mode {
		case 0:
			err = d.processDRI(request)
		case 1:
			err = d.processApp0Marker(request)
		case 2:
			err = d.processApp14Marker(request)
		}
		var code int
		switch err {
		case nil:
		case io.ErrUnexpectedEOF:
			code = 1
		case FormatError("DRI has wrong length"):
			code = 2
		default:
			t.Fatalf("case %d: unexpected error: %v", i, err)
		}
		var jfif, valid int
		if d.jfif {
			jfif = 1
		}
		if d.adobeTransformValid {
			valid = 1
		}
		var got strings.Builder
		fmt.Fprintf(&got, "%d %d %d %d %d %d %d %d", code, d.ri, jfif, valid, d.adobeTransform,
			d.bytes.i, d.bytes.j, reader.Len())
		for _, b := range d.tmp[:12] {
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
