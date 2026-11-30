package big

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"testing"
)

type simulateFixture struct {
	A, B, Want string
}

func TestGoLeanLehmerSimulate(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_BIG_LEHMER_SIMULATE"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	parse := func(text string) *Int {
		n, ok := new(Int).SetString(text, 10)
		if !ok {
			t.Fatalf("invalid decimal operand %q", text)
		}
		return n
	}
	decoder := gob.NewDecoder(file)
	count := 0
	for {
		var row simulateFixture
		if err := decoder.Decode(&row); err != nil {
			if err == io.EOF {
				break
			}
			t.Fatal(err)
		}
		count++
		a, b := parse(row.A), parse(row.B)
		if a.Cmp(b) < 0 || len(b.abs) < 2 || b.Sign() < 0 {
			t.Fatalf("invalid caller operands %+v", row)
		}
		u0, u1, v0, v1, even := lehmerSimulate(a, b)
		got := fmt.Sprintf("%d|%d|%d|%d|%t", u0, u1, v0, v1, even)
		if got != row.Want || a.String() != row.A || b.String() != row.B {
			t.Fatalf("row %+v: Go %s, operands %s %s", row, got, a, b)
		}
	}
	if count == 0 {
		t.Fatal("no Lehmer simulation fixtures")
	}
	t.Logf("compared %d Lehmer simulation fixtures", count)
}
