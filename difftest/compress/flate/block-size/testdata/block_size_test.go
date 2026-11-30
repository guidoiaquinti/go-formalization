package flate

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"testing"
)

type blockSizeEntry struct {
	Symbol int
	Count  uint16
	Code   uint32
}

type blockSizeFixture struct {
	Extra   int
	Entries []blockSizeEntry
	Want    string
}

func TestGoLeanBlockSize(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FLATE_BLOCK_SIZE"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for {
		var c blockSizeFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				return
			}
			t.Fatal(err)
		}

		writer := newHuffmanBitWriter(io.Discard)
		for _, e := range c.Entries {
			switch {
			case e.Symbol < literalCount:
				writer.literalFreq[e.Symbol] = e.Count
				writer.literalEncoding.codes[e.Symbol] = hcode(e.Code)
			case e.Symbol < literalCount+offsetCodeCount:
				i := e.Symbol - literalCount
				writer.offsetFreq[i] = e.Count
				writer.offsetEncoding.codes[i] = hcode(e.Code)
			default:
				i := e.Symbol - literalCount - offsetCodeCount
				writer.codegenFreq[i] = e.Count
				writer.codegenEncoding.codes[i] = hcode(e.Code)
			}
		}
		lit, off := writer.literalEncoding, writer.offsetEncoding
		dynamic, codegens := writer.dynamicSize(lit, off, c.Extra)
		got := fmt.Sprintf("%d %d %d %d %d", writer.dynamicReuseSize(lit, off),
			dynamic, codegens, writer.extraBitSize(), writer.fixedSize(c.Extra))
		if got != c.Want {
			t.Fatalf("case %+v: Go got %q", c, got)
		}
	}
}
