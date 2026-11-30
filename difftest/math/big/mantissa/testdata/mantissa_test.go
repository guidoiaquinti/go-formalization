package big

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestGoLeanMantissa(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_MANTISSA"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := gob.NewDecoder(f)
	for i := 0; ; i++ {
		var c struct {
			X, Want string
			Above   bool
		}
		if err := d.Decode(&c); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned mantissa rows", i)
				return
			}
			t.Fatal(err)
		}
		x, ok := new(Int).SetString(c.X, 10)
		if !ok {
			t.Fatal(c.X)
		}
		words := make(nat, len(x.abs)+2)
		words[0], words[len(words)-1] = 71, 83
		body := words[1 : len(words)-1]
		copy(body, x.abs)
		shift := int64(0)
		if len(body) > 0 {
			shift = fnorm(body)
		}
		got := fmt.Sprintf("%s:%d:%d:%d:%d", (&Int{abs: body}).String(), shift, msb32(body), msb64(body), makeAcc(c.Above))
		if got != c.Want || words[0] != 71 || words[len(words)-1] != 83 {
			t.Fatalf("row %d %+v: Go %q or changed a guard", i, c, got)
		}
	}
}
