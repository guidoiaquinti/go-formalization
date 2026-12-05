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

func TestGoLeanJPEGDecodeHuffman(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_JPEG_DECODE_HUFFMAN_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	var tables [4]huffman
	for shape := 1; shape < len(tables); shape++ {
		data := make([]byte, 17)
		switch shape {
		case 1:
			data[1] = 1
		case 2:
			data[2], data[9] = 1, 1
		case 3:
			data[16] = 1
		}
		data = append(data, 42)
		if shape == 2 {
			data = append(data, 217)
		}
		d := decoder{r: bytes.NewReader(data)}
		if err := d.processDHT(len(data)); err != nil {
			t.Fatal(err)
		}
		tables[shape] = d.huff[0][0]
	}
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
		shape := numbers[0]
		d.bits.a, d.bits.n = uint32(numbers[1]), int32(numbers[2])
		if d.bits.n != 0 {
			d.bits.m = 1 << (d.bits.n - 1)
		}
		d.bytes.j = numbers[3]
		copy(d.bytes.buf[:], data[:d.bytes.j])
		reader := bytes.NewReader(data[d.bytes.j:])
		d.r = reader
		value, err := d.decodeHuffman(&tables[shape])
		var code int
		switch err {
		case nil:
		case FormatError("uninitialized Huffman table"):
			code = 1
		case FormatError("bad Huffman code"):
			code = 2
		case errShortHuffmanData:
			code = 3
		case errMissingFF00:
			code = 4
		default:
			t.Fatalf("case %d: unexpected error: %v", i, err)
		}
		var got strings.Builder
		fmt.Fprintf(&got, "%d %d %d %d %d %d %d %d %d", code, value, d.bits.a, d.bits.n, d.bits.m, d.bytes.i, d.bytes.nUnreadable, d.bytes.j, reader.Len())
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
