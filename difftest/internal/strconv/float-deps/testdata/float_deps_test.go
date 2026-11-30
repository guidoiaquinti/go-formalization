package strconv_test

import (
	"bufio"
	"fmt"
	conv "internal/strconv"
	"io"
	"math"
	"os"
	"testing"
)

func TestGoLeanFloatDeps(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_STRCONV_FLOAT_DEPS_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	input := bufio.NewReader(f)
	for row := 0; ; row++ {
		var word, fw, bw, inf, nan uint64
		var narrow, fn, bn uint32
		var sign int
		var isNaN bool
		n, err := fmt.Fscan(input, &word, &narrow, &sign, &fw, &fn, &bw, &bn, &isNaN, &inf, &nan)
		if n == 0 && err == io.EOF && row > 0 {
			t.Logf("%d pinned floating observations", row)
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		w := math.Float64frombits(word)
		wn := math.Float32frombits(narrow)
		if math.Float64bits(conv.GoLeanFloat64FromBits(word)) != fw ||
			math.Float32bits(conv.GoLeanFloat32FromBits(narrow)) != fn ||
			conv.GoLeanFloat64Bits(w) != bw || conv.GoLeanFloat32Bits(wn) != bn ||
			conv.GoLeanFloatIsNaN(w) != isNaN || math.Float64bits(conv.GoLeanFloatInf(sign)) != inf ||
			math.Float64bits(conv.GoLeanFloatNaN()) != nan {
			t.Fatalf("row %d: native floating helpers differ for word %#x narrow %#x sign %d", row, word, narrow, sign)
		}
	}
}
