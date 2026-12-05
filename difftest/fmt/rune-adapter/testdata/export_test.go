package fmt

import (
	"errors"
	"io"
	"strconv"
	"strings"
)

var goLeanAdapterError = errors.New("terminal reader error")

type goLeanAdapterReader struct {
	input []byte
	err   error
}

func (r *goLeanAdapterReader) Read(dst []byte) (int, error) {
	if len(r.input) == 0 {
		return 0, r.err
	}
	n := copy(dst, r.input)
	r.input = r.input[n:]
	return n, nil
}

func GoLeanFmtRuneAdapter(input []byte, ops, ending int) string {
	tag := func(err error) int {
		switch err {
		case nil:
			return 0
		case io.EOF:
			return 1
		case goLeanAdapterError:
			return 2
		default:
			panic(err)
		}
	}
	reader := &goLeanAdapterReader{input: input, err: io.EOF}
	if ending == 2 {
		reader.err = goLeanAdapterError
	}
	adapter := readRune{reader: reader, peekRune: -1}
	var rows []string
	for range 8 {
		var row string
		switch ops % 3 {
		case 0:
			r, size, err := adapter.ReadRune()
			row = Sprintf("%d,%d,%d", r, size, tag(err))
		case 1:
			err := adapter.UnreadRune()
			if err != nil && err.Error() != "fmt: scanning called UnreadRune with no rune available" {
				panic(err)
			}
			row = strconv.FormatBool(err == nil)
		case 2:
			b, err := adapter.readByte()
			row = Sprintf("%d,%d", b, tag(err))
		}
		ops /= 3
		row += Sprintf(",%d,%d,%d", adapter.peekRune, len(reader.input), adapter.pending)
		for _, b := range adapter.pendBuf[:adapter.pending] {
			row += "," + strconv.Itoa(int(b))
		}
		rows = append(rows, row)
	}
	return strings.Join(rows, "|")
}
