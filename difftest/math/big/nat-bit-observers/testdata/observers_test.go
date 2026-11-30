package big

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestGoLeanNatBitObservers(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_NAT_BIT_OBSERVERS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := gob.NewDecoder(f)
	for row := 0; ; row++ {
		var c struct {
			Words [4]uint64
			N, I  int
			Want  string
		}
		if err := d.Decode(&c); err != nil {
			if err == io.EOF && row > 0 {
				t.Logf("%d pinned natural bit queries", row)
				return
			}
			t.Fatal(err)
		}
		var storage [4]Word
		for i, word := range c.Words {
			storage[i] = Word(word)
		}
		before := storage
		x := nat(storage[:c.N])
		exp, power := uint(0), 0
		if len(x) > 0 {
			var isPower bool
			exp, isPower = x.isPow2()
			if isPower {
				power = 1
			}
		}
		got := fmt.Sprintf("%d:%d:%d:%d:%d:%d:%d", nlz(storage[0]), x.bitLen(),
			x.trailingZeroBits(), exp, power, x.bit(uint(c.I)), x.sticky(uint(c.I)))
		if got != c.Want || storage != before {
			t.Fatalf("row %d %+v got %q or changed backing", row, c, got)
		}
	}
}
