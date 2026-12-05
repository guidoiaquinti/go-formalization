package gif

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanGIFBlockReader(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_GIF_BLOCK_READER_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		Data []byte
		Ops  []int
		Want string
	}
	if err := json.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	label := func(err error) string {
		switch err {
		case nil:
			return "ok"
		case io.EOF:
			return "EOF"
		case io.ErrUnexpectedEOF:
			return "short"
		case errTooMuch:
			return "extra"
		default:
			return err.Error()
		}
	}
	render := func(data []byte) string {
		parts := make([]string, len(data))
		for j, b := range data {
			parts[j] = strconv.Itoa(int(b))
		}
		return strings.Join(parts, ",")
	}
	for i, tc := range cases {
		source := bytes.NewReader(tc.Data)
		full := make([]byte, 3)
		fullErr := readFull(source, full)
		fullOffset := source.Len()
		full = full[:len(tc.Data)-fullOffset]
		source.Reset(tc.Data)
		first, byteErr := readByte(source)
		rows := []string{fmt.Sprintf("%s:%s:%d|%d:%s:%d", render(full), label(fullErr), fullOffset, first, label(byteErr), source.Len())}
		source.Reset(tc.Data)
		br := blockReader{d: &decoder{r: source}}
		for _, op := range tc.Ops {
			var value string
			var err error
			switch op {
			case -1:
				var b byte
				b, err = br.ReadByte()
				value = strconv.Itoa(int(b))
			case -2:
				br.fill()
				err = br.err
			case -3:
				err = br.close()
			default:
				buf := bytes.Repeat([]byte{165}, op+1)
				n, readErr := br.Read(buf[:op])
				err = readErr
				if n < 0 || n > op || !bytes.Equal(buf[n:], bytes.Repeat([]byte{165}, op+1-n)) {
					t.Fatalf("case %d: Read wrote outside returned prefix", i)
				}
				value = render(buf[:n])
			}
			rows = append(rows, fmt.Sprintf("%s:%s:%d:%d:%d", value, label(err), br.i, br.j, source.Len()))
		}
		if got := strings.Join(rows, "|"); got != tc.Want {
			t.Fatalf("case %d data %x operations %v: got %q, want %q", i, tc.Data, tc.Ops, got, tc.Want)
		}
	}
}
