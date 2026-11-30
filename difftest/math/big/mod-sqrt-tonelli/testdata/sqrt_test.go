package big

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"testing"
)

type tonelliFixture struct {
	Operation  int
	X, P, Want string
}

func TestGoLeanModSqrtTonelli(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_BIG_MOD_SQRT_TONELLI"))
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
		var row tonelliFixture
		if err := decoder.Decode(&row); err != nil {
			if err == io.EOF {
				break
			}
			t.Fatal(err)
		}
		count++
		run := func(z, x, p *Int) {
			t.Helper()
			originalZ := z.String()
			var got *Int
			observed := func() (text string) {
				defer func() {
					if failure := recover(); failure != nil {
						text = fmt.Sprint("panic: ", failure)
					}
				}()
				switch row.Operation {
				case 0:
					got = z.ModSqrt(x, p)
				case 1:
					got = z.modSqrtTonelliShanks(x, p)
				default:
					t.Fatalf("unknown operation %d", row.Operation)
				}
				if got == nil {
					if z.String() != originalZ {
						t.Fatalf("unsuccessful call changed receiver from %s to %s", originalZ, z)
					}
					return "no root"
				}
				if got != z {
					t.Fatal("returned a different receiver")
				}
				return got.String()
			}()
			if observed != row.Want {
				t.Fatalf("row %+v: Go %q", row, observed)
			}
			if x != z && x.String() != row.X || p != z && p.String() != row.P {
				t.Fatalf("row %+v changed disjoint operands to %v and %v", row, x, p)
			}
			if got != nil {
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
	t.Logf("compared %d modular square root fixtures", count)
}
