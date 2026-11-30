package flate

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"testing"
)

type codegenHeaderFixture struct {
	Frequencies [19]uint16
	Codes       [19]uint32
	Want        string
}

func TestGoLeanCodegenHeader(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FLATE_CODEGEN_HEADER"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	writer := huffmanBitWriter{codegenEncoding: newHuffmanEncoder(codegenCodeCount)}
	for {
		var c codegenHeaderFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				return
			}
			t.Fatal(err)
		}
		writer.codegenFreq = c.Frequencies
		for i, code := range c.Codes {
			writer.codegenEncoding.codes[i] = hcode(code)
		}
		size, count := writer.headerSize()
		if got := fmt.Sprintf("%d %d %d", writer.codegens(), size, count); got != c.Want {
			t.Fatalf("Go got %q, want %q for %+v", got, c.Want, c)
		}
	}
}
