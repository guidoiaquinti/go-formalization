package des

import (
	"encoding/gob"
	"os"
	"testing"
)

func TestGoLeanDESPermuteBlock(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_DES_PERMUTE_BLOCK"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Source      uint64
		Permutation []byte
		Expected    uint64
		Initial     uint64
		Final       uint64
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 51589 {
		t.Fatalf("got %d profiles, want 51589", len(rows))
	}
	for i, row := range rows {
		actual := permuteInitialBlock(row.Source)
		if actual != row.Initial {
			t.Fatalf("row %d, permuteInitialBlock(%#x): got %#x, want %#x", i, row.Source, actual, row.Initial)
		}
		if table := permuteBlock(row.Source, initialPermutation[:]); table != row.Initial {
			t.Fatalf("row %d, initial permutation table for %#x: got %#x, want %#x", i, row.Source, table, row.Initial)
		}
		if row.Source == 0x0123456789abcdef && actual != 0xcc00ccfff0aaf0aa {
			t.Fatal("initial permutation did not match the reference word")
		}
		final := permuteFinalBlock(row.Source)
		if final != row.Final {
			t.Fatalf("row %d, permuteFinalBlock(%#x): got %#x, want %#x", i, row.Source, final, row.Final)
		}
		if table := permuteBlock(row.Source, finalPermutation[:]); table != row.Final {
			t.Fatalf("row %d, final permutation table for %#x: got %#x, want %#x", i, row.Source, table, row.Final)
		}
		if row.Source == 0xcc00ccfff0aaf0aa && final != 0x0123456789abcdef {
			t.Fatal("final permutation did not match the reference word")
		}
		if got := permuteBlock(row.Source, row.Permutation); got != row.Expected {
			t.Fatalf("row %d, permuteBlock(%#x, %v): got %#x, want %#x", i, row.Source, row.Permutation, got, row.Expected)
		}
	}
}
