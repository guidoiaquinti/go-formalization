package flate

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanFastLevelOne(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_FAST_LEVEL_ONE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Level, Mode   int
		First, Second []byte
		Want          string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	selected, err := strconv.Atoi(os.Getenv("GOLEAN_FAST_LEVEL_SELECTION"))
	if err != nil || selected < 0 || selected > 6 {
		t.Fatalf("invalid level selection %d: %v", selected, err)
	}
	wantRows := 6 * 60066
	if selected != 0 {
		wantRows = 60066
	}
	if len(rows) != wantRows {
		t.Fatalf("got %d rows", len(rows))
	}
	l1 := newFastEnc(1).(*fastEncL1)
	l2 := newFastEnc(2).(*fastEncL2)
	l3 := newFastEnc(3).(*fastEncL3)
	l4 := newFastEnc(4).(*fastEncL4)
	l5 := newFastEnc(5).(*fastEncL5)
	l6 := newFastEnc(6).(*fastEncL6)
	var dst tokens
	for i, r := range rows {
		if selected != 0 && r.Level != selected {
			t.Fatalf("row %d: unexpected level %d", i, r.Level)
		}
		e, gen, table := fastEnc(l1), &l1.fastGen, l1.table[:]
		switch r.Level {
		case 2:
			e, gen, table = l2, &l2.fastGen, l2.table[:]
		case 3:
			e, gen, table = l3, &l3.fastGen, nil
			clear(l3.table[:])
		case 4:
			e, gen, table = l4, &l4.fastGen, l4.table[:]
			clear(l4.bTable[:])
		case 5:
			e, gen, table = l5, &l5.fastGen, l5.table[:]
			clear(l5.bTable[:])
		case 6:
			e, gen, table = l6, &l6.fastGen, l6.table[:]
			clear(l6.bTable[:])
		}
		gen.hist, gen.cur = gen.hist[:0], maxStoreBlockSize
		clear(table)
		first := compareFastBlock(t, i, e, gen, &dst, r.First)
		switch r.Mode {
		case 1:
			e.reset()
		case 2:
			for j, entry := range table {
				if entry.offset != 0 {
					table[j].offset = entry.offset - gen.cur + bufferReset
				}
			}
			var paired []tableEntryPrev
			switch r.Level {
			case 3:
				paired = l3.table[:]
			case 5:
				paired = l5.bTable[:]
			case 6:
				paired = l6.bTable[:]
			}
			for j, entry := range paired {
				if entry.cur.offset != 0 {
					paired[j].cur.offset = entry.cur.offset - gen.cur + bufferReset
				}
				if entry.prev.offset != 0 {
					paired[j].prev.offset = entry.prev.offset - gen.cur + bufferReset
				}
			}
			if r.Level == 4 {
				for j, entry := range l4.bTable {
					if entry.offset != 0 {
						l4.bTable[j].offset = entry.offset - gen.cur + bufferReset
					}
				}
			}
			gen.cur = bufferReset
		}
		second := compareFastBlock(t, i, e, gen, &dst, r.Second)
		got := fmt.Sprintf("%d %d|%s|%s", gen.cur, len(gen.hist), first, second)
		if got != r.Want {
			t.Fatalf("row %d level %d mode %d first %x second %x: Go %s, Lean %s", i, r.Level, r.Mode, r.First, r.Second, got, r.Want)
		}
	}
}

func compareFastBlock(t *testing.T, row int, e fastEnc, gen *fastGen, dst *tokens, input []byte) string {
	t.Helper()
	dst.Reset()
	before := len(gen.hist)
	e.encode(dst, input)
	if len(gen.hist) != before+len(input) || !bytes.Equal(gen.hist[before:], input) {
		t.Fatalf("row %d: history did not retain the block", row)
	}
	if len(input) < 13 {
		if int(dst.n) != len(input) || dst.litHist != ([256]uint16{}) ||
			dst.extraHist != ([32]uint16{}) || dst.offHist != ([32]uint16{}) {
			t.Fatalf("row %d: short block populated token histograms", row)
		}
		return strconv.Itoa(int(dst.n)) + ":"
	}
	words := make([]string, int(dst.n))
	if dst.n > 0 {
		replayed := append(make([]byte, 0, before+len(input)), gen.hist[:before]...)
		for j, tok := range dst.tokens[:dst.n] {
			words[j] = strconv.FormatUint(uint64(tok), 10)
			if tok < matchType {
				replayed = append(replayed, tok.literal())
			} else {
				distance := int(tok.offset()&matchOffsetOnlyMask) + 1
				if distance > len(replayed) {
					t.Fatalf("row %d: match distance %d exceeds history %d", row, distance, len(replayed))
				}
				for range int(tok.length()) + 3 {
					replayed = append(replayed, replayed[len(replayed)-distance])
				}
			}
			if len(replayed) > len(gen.hist) {
				t.Fatalf("row %d: token sequence exceeds history length", row)
			}
		}
		if !bytes.Equal(replayed, gen.hist) {
			t.Fatalf("row %d: token sequence did not reconstruct the input", row)
		}
	}
	return strconv.Itoa(int(dst.n)) + ":" + strings.Join(words, ",")
}
