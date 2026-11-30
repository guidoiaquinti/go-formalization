package flate

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

type goLeanMatchFixture struct {
	N                 uint16
	Filled            int
	Length, Offset    uint32
	Long              int32
	LI, EI, OI        int
	LC, EC, OC, Prior uint16
	Input             []uint32
	Indices           []uint16
	Want              string
}

func goLeanSparseHist(in []uint16) string {
	var fields []string
	for i, v := range in {
		if v != 0 {
			fields = append(fields, fmt.Sprintf("%d=%d", i, v))
		}
	}
	return strings.Join(fields, ",")
}

func goLeanTokenState(s *tokens, indices []uint16) string {
	values := make([]string, len(indices))
	for i, p := range indices {
		values[i] = strconv.FormatUint(uint64(s.tokens[p]), 10)
	}
	return fmt.Sprintf("%d,%d;%s;%s;%s;%s", s.n, s.nFilled, goLeanSparseHist(s.litHist[:]), goLeanSparseHist(s.extraHist[:]),
		goLeanSparseHist(s.offHist[:]), strings.Join(values, ","))
}

func goLeanWriterIndexed(s *tokens, prior uint16) (received string) {
	var w huffmanBitWriter
	for i := range w.literalFreq {
		w.literalFreq[i] = 65535
	}
	for i := range w.offsetFreq {
		w.offsetFreq[i] = 65535
	}
	w.literalFreq[len(w.literalFreq)-1] = prior
	l, o := 0, 0
	defer func() {
		p := recover()
		if p != nil {
			err, ok := p.(runtime.Error)
			if !ok || !strings.Contains(err.Error(), "index out of range") {
				panic(p)
			}
		}
		received = fmt.Sprintf("%t,%d,%d;%s;%s", p != nil, l, o, goLeanSparseHist(w.literalFreq[:]), goLeanSparseHist(w.offsetFreq[:]))
	}()
	l, o = w.indexTokens(s)
	return ""
}

func TestGoLeanMatchTokens(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_FLATE_MATCH_TOKENS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	start, single, long, indexed := new(tokens), new(tokens), new(tokens), new(tokens)
	for n := 0; ; n++ {
		var r goLeanMatchFixture
		if err := dec.Decode(&r); err != nil {
			if err != io.EOF || n == 0 {
				t.Fatalf("row %d: %v", n, err)
			}
			break
		}
		*start = tokens{}
		start.n, start.nFilled = r.N, r.Filled
		start.litHist[r.LI], start.extraHist[r.EI], start.offHist[r.OI] = r.LC, r.EC, r.OC
		for _, i := range r.Indices {
			start.tokens[i] = token(0xabcd0000 + uint32(i))
		}
		*single, *long, *indexed = *start, *start, *start
		single.AddMatch(r.Length, r.Offset)
		long.AddMatchLong(r.Long, r.Offset)
		input := make([]token, len(r.Input))
		for i, w := range r.Input {
			input[i] = token(w)
		}
		indexed.indexTokens(input)
		fresh := indexTokens(input)
		got := strings.Join([]string{goLeanTokenState(single, r.Indices), goLeanTokenState(long, r.Indices),
			goLeanTokenState(indexed, r.Indices), goLeanTokenState(&fresh, r.Indices), goLeanWriterIndexed(start, r.Prior), goLeanWriterIndexed(indexed, r.Prior)}, "|")
		if got != r.Want {
			t.Fatalf("row %d %+v: Go %q", n, r, got)
		}
	}
}
