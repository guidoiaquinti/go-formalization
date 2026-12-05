package bzip2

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

func TestGoLeanHeader(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_BZIP2_HEADER_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		Data  []byte
		Magic bool
		Table int
		Want  string
	}
	if err := json.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	preallocated := make([]uint32, 900000)
	preallocated[0] = 123
	for i, tc := range cases {
		source := bytes.NewReader(tc.Data)
		bz, ok := NewReader(source).(*reader)
		if !ok || bz.br.r != source || bz.br.bits != 0 || bz.br.n != 0 || bz.br.Err() != nil ||
			bz.setupDone || bz.eof || bz.blockSize != 0 || bz.tt != nil {
			t.Fatalf("case %d: unexpected initial reader state", i)
		}
		prefix := fmt.Sprintf("%d|%d|%d", source.Len(), bz.fileCRC, len(bz.tt))
		bz.fileCRC, bz.blockSize = 42, 7
		if tc.Table != 0 {
			bz.tt = preallocated
		}
		detail := "ok"
		if err := bz.setup(tc.Magic); err != nil {
			structural, ok := err.(StructuralError)
			if !ok {
				t.Fatalf("case %d: unexpected setup error %v", i, err)
			}
			detail = string(structural)
		}
		if tc.Table != 0 && (&bz.tt[0] != &preallocated[0] || bz.tt[0] != 123) {
			t.Fatalf("case %d: setup replaced or modified reusable table", i)
		}
		if tc.Table == 0 && len(bz.tt) > 0 && (bz.tt[0] != 0 || bz.tt[len(bz.tt)-1] != 0) {
			t.Fatalf("case %d: allocation was not zeroed", i)
		}
		if err := bz.br.Err(); err != nil && err != io.ErrUnexpectedEOF {
			t.Fatalf("case %d: unexpected bit reader error %v", i, err)
		}
		message := StructuralError(tc.Data).Error()
		fields := make([]string, len(message))
		for j, b := range []byte(message) {
			fields[j] = strconv.Itoa(int(b))
		}
		got := fmt.Sprintf("%s|%s|%d|%d|%d|%d|%t|%s", prefix, detail, bz.fileCRC, bz.blockSize, len(bz.tt),
			source.Len(), bz.br.Err() == io.ErrUnexpectedEOF, strings.Join(fields, ","))
		if got != tc.Want {
			t.Fatalf("case %d: got %q, want %q", i, got, tc.Want)
		}
	}
}
