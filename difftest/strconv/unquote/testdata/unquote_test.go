package strconv_test

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"testing"
)

type unquoteFixture struct {
	Input string
	Quote byte
	Want  [2]string
}

func TestGoLeanUnquote(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_STRCONV_UNQUOTE"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for {
		var c unquoteFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				return
			}
			t.Fatal(err)
		}
		for i, decode := range []bool{false, true} {
			out, rem, err := strconv.GoLeanUnquotePrefix(c.Input, decode)
			var got string
			switch {
			case err == nil:
				got = fmt.Sprintf("x%x x%x", out, rem)
			case err == strconv.ErrSyntax && out == "":
				got = fmt.Sprintf("syntax x%x", rem)
			default:
				t.Fatalf("input %q: unexpected output %q %q %v", c.Input, out, rem, err)
			}
			if got != c.Want[i] {
				t.Fatalf("input %q unescape %t: got %q, want %q", c.Input, decode, got, c.Want[i])
			}
		}
	}
}
