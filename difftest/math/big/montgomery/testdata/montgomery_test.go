package big

import (
	"encoding/gob"
	"io"
	"os"
	"slices"
	"testing"
)

type montgomeryFixture struct {
	Words         int
	X, Y, M, Want string
	K             uint64
}

func TestGoLeanMontgomery(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_BIG_MONTGOMERY"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	parse := func(text string, words int) nat {
		value, ok := new(Int).SetString(text, 10)
		if !ok || value.Sign() < 0 || len(value.abs) > words {
			t.Fatalf("%s does not fit %d words", text, words)
		}
		result := make(nat, words)
		copy(result, value.abs)
		return result
	}
	decoder := gob.NewDecoder(file)
	total := 0
	for {
		var row montgomeryFixture
		if err := decoder.Decode(&row); err != nil {
			if err == io.EOF {
				break
			}
			t.Fatal(err)
		}
		total++
		x, y, m := parse(row.X, row.Words), parse(row.Y, row.Words), parse(row.M, row.Words)
		for _, destination := range []nat{nil, make(nat, row.Words*2)} {
			for i := range destination {
				destination[i] = ^Word(0)
			}
			savedX, savedY, savedM := slices.Clone(x), slices.Clone(y), slices.Clone(m)
			got := destination.montgomery(x, y, m, Word(row.K), row.Words)
			if !slices.Equal(x, savedX) || !slices.Equal(y, savedY) || !slices.Equal(m, savedM) {
				t.Fatalf("operands changed in row %+v", row)
			}
			if len(got) != row.Words {
				t.Fatalf("got %d words, want %d", len(got), row.Words)
			}
			if value := (&Int{abs: got.norm()}).String(); value != row.Want {
				t.Fatalf("row %+v: Go %s; Lean %s", row, value, row.Want)
			}
		}
	}
	if total == 0 {
		t.Fatal("no Montgomery multiplication fixtures")
	}
	t.Logf("compared %d Montgomery multiplication fixtures", total)
}
