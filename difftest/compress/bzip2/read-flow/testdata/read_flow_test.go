package bzip2

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func TestGoLeanReadFlow(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_BZIP2_READ_FLOW_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		Data           []byte
		Mode, Capacity int
		Want           string
	}
	if err := json.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	table := make([]uint32, 900000)
	for i, tc := range cases {
		source := bytes.NewReader(tc.Data)
		br := reader{br: newBitReader(source), setupDone: tc.Mode == 1, eof: tc.Mode == 2, tt: table, lastByte: -1}
		if tc.Mode == 3 {
			br.preRLE = []uint32{'A'}
		}
		if tc.Mode == 4 {
			br.wantBlockCRC = 1
		}
		out := make([]byte, tc.Capacity)
		read := br.Read
		if tc.Mode == 1 || tc.Mode == 3 || tc.Mode == 4 {
			read = br.read
		}
		n, err := read(out)
		detail := "ok"
		if structural, ok := err.(StructuralError); ok {
			detail = string(structural)
		} else if err != nil {
			detail = err.Error()
		}
		got := fmt.Sprintf("%d|%s|%t|%t|%d|%d", n, detail, br.setupDone, br.eof, source.Len(), br.blockCRC)
		if got != tc.Want {
			t.Fatalf("case %d mode %d data %x: got %q, want %q", i, tc.Mode, tc.Data, got, tc.Want)
		}
		if n > 0 && out[0] != 'A' {
			t.Fatalf("case %d: unexpected output %x", i, out[:n])
		}
	}
}
