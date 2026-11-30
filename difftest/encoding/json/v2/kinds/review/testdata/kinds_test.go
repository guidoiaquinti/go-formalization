package json

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"reflect"
	"testing"
)

func TestGoLeanKindsIndependent(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_JSONV2_KINDS_REVIEW"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	for i := 0; ; i++ {
		var r struct {
			Kind                 uint
			AllowInvalid, Quoted bool
			Want                 string
		}
		if err := dec.Decode(&r); err != nil {
			if err == io.EOF && i == 10 {
				return
			}
			t.Fatalf("row %d: %v", i, err)
		}
		index := 0
		if mapKeyWithUniqueRepresentation(reflect.Kind(r.Kind), r.AllowInvalid) {
			index = 1
		}
		if got := fmt.Sprintf("%d|%d", index, stringOrNumberKind(r.Quoted)); got != r.Want {
			t.Fatalf("row %d: Go %q, want %q", i, got, r.Want)
		}
	}
}
