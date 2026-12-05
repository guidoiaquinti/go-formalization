package bzip2

import (
	"bytes"
	"encoding/json"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanReadFromBlock(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_BZIP2_READ_FROM_BLOCK_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		Data  []byte
		Sizes []int
		Want  string
	}
	if err := json.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	for i, tc := range cases {
		br := reader{preRLE: make([]uint32, len(tc.Data)), lastByte: -1}
		if len(tc.Data) > 0 {
			br.tPos = uint32(len(tc.Data) - 1)
		}
		for j, b := range tc.Data {
			index := len(tc.Data) - 1 - j
			br.preRLE[index] = uint32(max(index-1, 0))<<8 | uint32(b)
		}
		chunks := make([]string, len(tc.Sizes))
		for j, size := range tc.Sizes {
			buf := bytes.Repeat([]byte{0xa5}, size+1)
			n := br.readFromBlock(buf[:size])
			if n < 0 || n > size {
				t.Fatalf("case %d call %d: invalid count %d", i, j, n)
			}
			for _, b := range buf[n:] {
				if b != 0xa5 {
					t.Fatalf("case %d call %d: wrote outside reported prefix", i, j)
				}
			}
			fields := make([]string, n)
			for k, b := range buf[:n] {
				fields[k] = strconv.Itoa(int(b))
			}
			chunks[j] = strings.Join(fields, ",")
		}
		if got := strings.Join(chunks, "|"); got != tc.Want {
			t.Fatalf("case %d: got %q, want %q", i, got, tc.Want)
		}
	}
}
