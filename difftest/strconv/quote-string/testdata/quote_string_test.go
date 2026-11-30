package strconv_test

import (
	"encoding/gob"
	"io"
	"os"
	"strconv"
	"testing"
)

type quoteStringFixture struct {
	Input          string
	Quote          byte
	ASCII, Graphic bool
	Prefix         []byte
	Want           [2]string
}

func TestGoLeanQuoteString(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_STRCONV_QUOTE_STRING"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for {
		var c quoteStringFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				return
			}
			t.Fatal(err)
		}
		if got := strconv.GoLeanQuoteStringPrivates(c.Prefix, c.Input, c.Quote, c.ASCII, c.Graphic); got != c.Want {
			t.Fatalf("case %+v: Go got %q, want %q", c, got, c.Want)
		}
	}
}
