package json

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"reflect"
	"testing"
)

func TestGoLeanKinds(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_JSONV2_KINDS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	for n := 0; ; n++ {
		var r struct {
			Kind                 uint
			AllowInvalid, Quoted bool
			Want                 string
		}
		if err := dec.Decode(&r); err == io.EOF && n == 60256 {
			return
		} else if err != nil {
			t.Fatalf("row %d: %v", n, err)
		}
		unique := 0
		if mapKeyWithUniqueRepresentation(reflect.Kind(r.Kind), r.AllowInvalid) {
			unique = 1
		}
		got := fmt.Sprintf("%d|%d", unique, stringOrNumberKind(r.Quoted))
		if got != r.Want {
			t.Fatalf("row %d: Go %q, Lean %q", n, got, r.Want)
		}
	}
}
