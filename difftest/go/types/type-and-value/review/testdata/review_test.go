package types

import (
	"encoding/gob"
	"go/constant"
	"io"
	"os"
	"testing"
)

func TestGoLeanReviewTypeAndValue(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_REVIEW_TYPE_AND_VALUE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := gob.NewDecoder(f)
	copyOfUntypedNil := *Typ[UntypedNil]
	choices := []Type{nil, &copyOfUntypedNil, Typ[UntypedNil]}
	for i := 0; ; i++ {
		var c struct{ Mode, TypeCase, Want int }
		if err := d.Decode(&c); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned TypeAndValue review rows", i)
				return
			}
			t.Fatal(err)
		}
		tv := TypeAndValue{mode: operandMode(c.Mode), Type: choices[c.TypeCase], Value: constant.MakeInt64(3)}
		var got int
		for bit, result := range []bool{tv.IsVoid(), tv.IsType(), tv.IsBuiltin(), tv.IsValue(), tv.IsNil(), tv.Addressable(), tv.Assignable(), tv.HasOk()} {
			if result {
				got |= 1 << bit
			}
		}
		if got != c.Want {
			t.Fatalf("row %d got %d, want %d", i, got, c.Want)
		}
	}
}
