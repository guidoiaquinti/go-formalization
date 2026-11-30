package strconv_test

import (
	"encoding/gob"
	"io"
	"os"
	"strconv"
	"testing"
)

type quoteRuneFixture struct {
	Rune           rune
	Quote          byte
	ASCII, Graphic bool
	Prefix         []byte
	Want           [3]string
}

func TestGoLeanQuoteRune(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_STRCONV_QUOTE_RUNE"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for {
		var c quoteRuneFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				return
			}
			t.Fatal(err)
		}
		if got := strconv.GoLeanQuoteRunePrivates(c.Prefix, c.Rune, c.Quote, c.ASCII, c.Graphic); got != c.Want {
			t.Fatalf("case %+v: Go got %q, want %q", c, got, c.Want)
		}
	}
}
