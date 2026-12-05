package bzip2

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func TestGoLeanReadBlock(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_BZIP2_READ_BLOCK_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		Data    []byte
		Initial uint32
		Want    string
	}
	if err := json.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	for i, tc := range cases {
		br := reader{br: newBitReader(bytes.NewReader(tc.Data)), fileCRC: tc.Initial, blockCRC: 123, wantBlockCRC: 456}
		err := br.readBlock()
		detail, ok := err.(StructuralError)
		if !ok || br.br.Err() != nil {
			t.Fatalf("case %d: unexpected errors %v, %v", i, err, br.br.Err())
		}
		got := fmt.Sprintf("%d|%d|%d|%s", br.wantBlockCRC, br.blockCRC, br.fileCRC, string(detail))
		if got != tc.Want {
			t.Fatalf("case %d: got %q, want %q", i, got, tc.Want)
		}
	}
}
