package bzip2

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanBitReader(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_BZIP2_BIT_READER_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		Data   []byte
		Ops    []int
		Direct bool
		Want   string
	}
	if err := json.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	for i, tc := range cases {
		source := bytes.NewReader(tc.Data)
		var reader io.Reader = source
		if !tc.Direct {
			reader = struct{ io.Reader }{source}
		}
		br := newBitReader(reader)
		_, buffered := br.r.(*bufio.Reader)
		if br.n != 0 || br.bits != 0 || br.Err() != nil ||
			(tc.Direct && br.r != source) || (!tc.Direct && !buffered) {
			t.Fatalf("case %d: unexpected initial reader state", i)
		}
		rows := []string{fmt.Sprintf("0:%t", br.r == source)}
		for _, op := range tc.Ops {
			var value string
			switch {
			case op == -1:
				value = "0"
				if br.ReadBit() {
					value = "1"
				}
			case op < -1:
				value = strconv.Itoa(br.ReadBits(uint(-op - 2)))
			default:
				value = strconv.FormatUint(br.ReadBits64(uint(op)), 10)
			}
			switch br.Err() {
			case nil:
				value += ":ok"
			case io.ErrUnexpectedEOF:
				value += ":eof"
			default:
				t.Fatalf("case %d: unexpected error %v", i, br.Err())
			}
			rows = append(rows, value)
		}
		if got := strings.Join(rows, "|"); got != tc.Want {
			t.Fatalf("case %d: got %q, want %q", i, got, tc.Want)
		}
	}
}
