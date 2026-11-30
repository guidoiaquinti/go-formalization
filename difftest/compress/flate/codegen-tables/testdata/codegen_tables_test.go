package flate

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

type goLeanCodegenSymbol struct {
	Group, Index int
	Count        uint16
	Word         uint32
}

type goLeanCodegenFixture struct {
	Lit, Off []byte
	Symbols  []goLeanCodegenSymbol
	Want     string
}

func goLeanCodegenWire[T ~uint8 | ~uint16](data []T) string {
	parts := make([]string, len(data))
	for i, n := range data {
		parts[i] = strconv.Itoa(int(n))
	}
	return strings.Join(parts, ",")
}

func TestGoLeanCodegenTables(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FLATE_CODEGEN_TABLES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for n := 0; ; n++ {
		var row goLeanCodegenFixture
		if err := decoder.Decode(&row); err != nil {
			if err != io.EOF || n == 0 {
				t.Fatalf("row %d: %v", n, err)
			}
			break
		}
		w := huffmanBitWriter{
			literalEncoding: &huffmanEncoder{codes: make([]hcode, literalCount+2)},
			offsetEncoding:  &huffmanEncoder{codes: make([]hcode, offsetCodeCount+2)},
		}
		var counts tokens
		for _, s := range row.Symbols {
			switch s.Group {
			case 0:
				counts.litHist[s.Index] = s.Count
				w.literalEncoding.codes[s.Index] = hcode(s.Word)
			case 1:
				counts.extraHist[s.Index] = s.Count
				w.literalEncoding.codes[256+s.Index] = hcode(s.Word)
			case 2:
				counts.offHist[s.Index] = s.Count
				w.offsetEncoding.codes[s.Index] = hcode(s.Word)
			}
		}
		reused := w.canReuse(&counts)
		lit := huffmanEncoder{codes: make([]hcode, len(row.Lit))}
		off := huffmanEncoder{codes: make([]hcode, len(row.Off))}
		for i, b := range row.Lit {
			lit.codes[i] = newhcode(uint16(17*i+3), b)
		}
		for i, b := range row.Off {
			off.codes[i] = newhcode(uint16(71*i+2), b)
		}
		for i := range w.codegen {
			w.codegen[i] = 197
		}
		for i := range w.codegenFreq {
			w.codegenFreq[i] = 65535
		}
		w.generateCodegen(len(row.Lit), len(row.Off), &lit, &off)
		cut := len(row.Lit) + len(row.Off) + 1
		suffix := true
		for _, b := range w.codegen[cut:] {
			suffix = suffix && b == 197
		}
		got := fmt.Sprintf("%t|%s|%s|%t", reused, goLeanCodegenWire(w.codegen[:cut]), goLeanCodegenWire(w.codegenFreq[:]), suffix)
		if got != row.Want {
			t.Fatalf("row %d %+v: Go %q", n, row, got)
		}
	}
}
