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

func TestGoLeanJPEGHuffmanBits(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_JPEG_HUFFMAN_CASES"))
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
		code, value := observeHuffmanBits(t, &d, mode, request)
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

func observeHuffmanBits(t *testing.T, d *decoder, mode, request int) (int, int) {
	t.Helper()
	var value int
	var err error
	switch mode {
	case 0:
		err = d.ensureNBits(int32(request))
	case 1:
		var bit bool
		bit, err = d.decodeBit()
		if bit {
			value = 1
		}
	case 2:
		var word uint32
		word, err = d.decodeBits(int32(request))
		value = int(word)
	case 3:
		var signed int32
		signed, err = d.receiveExtend(uint8(request))
		value = int(signed)
	}
	switch err {
	case nil:
		return 0, value
	case errShortHuffmanData:
		return 1, value
	case errMissingFF00:
		return 2, value
	default:
		t.Fatalf("unexpected JPEG error: %v", err)
		return 0, 0
	}
}
