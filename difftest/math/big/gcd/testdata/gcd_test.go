package big

import (
	"encoding/gob"
	"io"
	"os"
	"strings"
	"testing"
)

type gcdFixture struct {
	Operation  int
	A, B, Want string
}

func TestGoLeanGCD(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_BIG_GCD"))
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
		var row gcdFixture
		if err := decoder.Decode(&row); err != nil {
			if err == io.EOF {
				break
			}
			t.Fatal(err)
		}
		count++
		fields := strings.Split(row.Want, "|")
		if len(fields) != 3 {
			t.Fatalf("invalid Lean result %q", row.Want)
		}
		for mask := range 4 {
			a, b := parse(row.A), parse(row.B)
			z := NewInt(-17)
			var x, y *Int
			if mask&1 != 0 {
				x = NewInt(-31)
			}
			if mask&2 != 0 {
				y = NewInt(41)
			}
			var got *Int
			switch row.Operation {
			case 0:
				got = z.GCD(x, y, a, b)
			case 1:
				got = z.lehmerGCD(x, y, a, b)
			default:
				t.Fatalf("unknown operation %d", row.Operation)
			}
			if got != z || z.String() != fields[0] || x != nil && x.String() != fields[1] || y != nil && y.String() != fields[2] {
				t.Fatalf("row %+v, mask %d: got %v|%v|%v", row, mask, got, x, y)
			}
			if a.String() != row.A || b.String() != row.B {
				t.Fatalf("row %+v modified disjoint input: %s, %s", row, a, b)
			}
			if x != nil && y != nil {
				lhs := new(Int).Mul(a, x)
				lhs.Add(lhs, new(Int).Mul(b, y))
				if lhs.Cmp(z) != 0 {
					t.Fatalf("row %+v: coefficient identity gave %s", row, lhs)
				}
			}
		}
	}
	if count == 0 {
		t.Fatal("no GCD fixtures")
	}
	t.Logf("compared %d GCD fixtures with all four coefficient selections", count)
}
