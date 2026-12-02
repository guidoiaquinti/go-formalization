package aes

import (
	"encoding/gob"
	"os"
	"runtime"
	"testing"
)

func invokeNewCTR(constructor func(*Block, []byte) *CTR, block *Block, iv []byte) (state *CTR, panicValue any) {
	defer func() { panicValue = recover() }()
	return constructor(block, iv), nil
}

func TestGoLeanFIPSAESNewCTR(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_FIPS_AES_NEW_CTR"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Key, IV   []byte
		Low, High uint64
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 51066 {
		t.Fatalf("got %d rows, want 51066", len(rows))
	}
	for i, row := range rows {
		var block *Block
		var before Block
		if len(row.Key) > 0 {
			block, err = New(row.Key)
			if err != nil {
				t.Fatal(err)
			}
			before = *block
		}
		direct, directPanic := invokeNewCTR(func(b *Block, iv []byte) *CTR {
			state := newCTR(b, iv)
			return &state
		}, block, row.IV)
		exported, exportedPanic := invokeNewCTR(NewCTR, block, row.IV)
		if block != nil && *block != before {
			t.Fatalf("row %d: constructor modified its input block", i)
		}
		switch {
		case len(row.IV) != 16:
			if directPanic != "bad IV length" || exportedPanic != "bad IV length" {
				t.Fatalf("row %d: expected bad IV length panics, got %v and %v", i, directPanic, exportedPanic)
			}
		case block == nil:
			for _, panicValue := range []any{directPanic, exportedPanic} {
				if _, ok := panicValue.(runtime.Error); !ok {
					t.Fatalf("row %d: expected nil block panic, got %v", i, panicValue)
				}
			}
		default:
			second, secondPanic := invokeNewCTR(NewCTR, block, row.IV)
			if secondPanic != nil || exported == second {
				t.Fatalf("row %d: repeated NewCTR did not return a distinct pointer, panic %v", i, secondPanic)
			}
			*block = Block{}
			row.IV[0] ^= 0xff
			if directPanic != nil || exportedPanic != nil {
				t.Fatalf("row %d: unexpected panics %v and %v", i, directPanic, exportedPanic)
			}
			for _, state := range []*CTR{direct, exported, second} {
				if state == nil || state.b != before || state.ivlo != row.Low ||
					state.ivhi != row.High || state.offset != 0 {
					t.Fatalf("row %d: constructor returned incorrect state", i)
				}
			}
			exported.offset = 1
			if second.offset != 0 {
				t.Fatalf("row %d: repeated calls share offset storage", i)
			}
		}
	}
}
