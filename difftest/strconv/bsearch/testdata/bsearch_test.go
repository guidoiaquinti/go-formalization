package strconv_test

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"testing"
)

type searchFixture struct {
	Width  int
	Target uint32
	Values []uint32
	Want   string
}

func compareSearch[E ~uint16 | ~uint32](t *testing.T, c searchFixture) {
	t.Helper()
	type namedSlice []E
	values := make(namedSlice, len(c.Values))
	for i, value := range c.Values {
		values[i] = E(value)
	}
	position, found := strconv.GoLeanBsearch(values, E(c.Target))
	if got := fmt.Sprintf("%d %t", position, found); got != c.Want {
		t.Fatalf("case %+v: Go got %q", c, got)
	}
}

func TestGoLeanBsearch(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_STRCONV_BSEARCH_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	type u16 uint16
	type u32 uint32
	for {
		var c searchFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				return
			}
			t.Fatal(err)
		}
		if c.Width == 16 {
			compareSearch[uint16](t, c)
			compareSearch[u16](t, c)
		} else {
			compareSearch[uint32](t, c)
			compareSearch[u32](t, c)
		}
	}
}
