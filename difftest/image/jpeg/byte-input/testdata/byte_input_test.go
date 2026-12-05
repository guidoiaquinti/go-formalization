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

func TestGoLeanJPEGByteInput(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_JPEG_BYTE_CASES"))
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
		mode := numbers[0]
		d.bytes.i, d.bytes.nUnreadable, d.bytes.j = numbers[1], numbers[2], numbers[3]
		copy(d.bytes.buf[:], data[:d.bytes.j])
		reader := bytes.NewReader(data[d.bytes.j:])
		d.r = reader
		code, value := observeByteInput(t, &d, mode)
		var got strings.Builder
		fmt.Fprintf(&got, "%d %d %d %d %d %d", code, value, d.bytes.i, d.bytes.nUnreadable, d.bytes.j, reader.Len())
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

func observeByteInput(t *testing.T, d *decoder, mode int) (code int, value byte) {
	t.Helper()
	defer func() {
		if recovered := recover(); recovered != nil {
			if recovered != "jpeg: fill called when unread bytes exist" {
				panic(recovered)
			}
			code = 3
		}
	}()
	var err error
	switch mode {
	case 0:
		err = d.fill()
	case 1:
		value, err = d.readByte()
	case 2:
		value, err = d.readByteStuffedByte()
	}
	switch err {
	case nil:
		return 0, value
	case io.ErrUnexpectedEOF:
		return 1, value
	case errMissingFF00:
		return 2, value
	default:
		t.Fatalf("unexpected JPEG error: %v", err)
		return 0, 0
	}
}
