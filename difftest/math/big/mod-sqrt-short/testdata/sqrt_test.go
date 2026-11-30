package big

import (
	"encoding/gob"
	"io"
	"os"
	"testing"
)

type shortSqrtFixture struct {
	Branch     int
	X, P, Want string
	Square     bool
}

func TestGoLeanModSqrtShort(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_BIG_MOD_SQRT_SHORT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	parse := func(text string) *Int {
		n, ok := new(Int).SetString(text, 10)
		if !ok {
			t.Fatalf("invalid integer %q", text)
		}
		return n
	}
	decoder := gob.NewDecoder(file)
	count := 0
	for {
		var row shortSqrtFixture
		if err := decoder.Decode(&row); err != nil {
			if err == io.EOF {
				break
			}
			t.Fatal(err)
		}
		count++
		run := func(z, x, p *Int) {
			t.Helper()
			var got *Int
			switch row.Branch {
			case 0:
				got = z.modSqrt3Mod4Prime(x, p)
			case 1:
				got = z.modSqrt5Mod8Prime(x, p)
			default:
				t.Fatalf("unknown branch %d", row.Branch)
			}
			if got != z || got.String() != row.Want {
				t.Fatalf("row %+v: Go %v", row, got)
			}
			if x != z && x.String() != row.X || p != z && p.String() != row.P {
				t.Fatalf("row %+v changed disjoint operands to %v and %v", row, x, p)
			}
			if row.Square {
				originalP := parse(row.P)
				squared := new(Int).Mul(got, got)
				squared.Mod(squared, originalP)
				if expected := new(Int).Mod(parse(row.X), originalP); squared.Cmp(expected) != 0 {
					t.Fatalf("row %+v: square %v differs from %v", row, squared, expected)
				}
			}
		}
		x, p := parse(row.X), parse(row.P)
		run(NewInt(-17), x, p)
		x = parse(row.X)
		run(x, x, p)
		p = parse(row.P)
		run(p, parse(row.X), p)
	}
	if count == 0 {
		t.Fatal("no modular square root fixtures")
	}
	t.Logf("compared %d short modular square root fixtures", count)
}
