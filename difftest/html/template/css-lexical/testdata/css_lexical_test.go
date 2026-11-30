package template

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"testing"
	"unsafe"
)

type cssLexicalFixture struct {
	Input, Keyword, Hex string
	Rune                rune
	Byte                byte
	Want                string
}

func decodeHexObserved(input []byte) (out string) {
	defer func() {
		if issue := recover(); issue != nil {
			if issue != fmt.Sprintf("Bad hex digit in %q", input) {
				panic(issue)
			}
			out = "panic"
		}
	}()
	return strconv.FormatInt(int64(hexDecode(input)), 10)
}

func TestGoLeanCSSLexical(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_HTML_CSS_LEXICAL"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for {
		var c cssLexicalFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				return
			}
			t.Fatal(err)
		}
		input := []byte(c.Input)
		output := decodeCSS(input)
		reused := unsafe.SliceData(input) == unsafe.SliceData(output)
		got := fmt.Sprintf("%t %t x%x %t %t %s x%x %t",
			endsWithCSSKeyword(input, c.Keyword), isCSSNmchar(c.Rune), output, reused,
			isHex(c.Byte), decodeHexObserved([]byte(c.Hex)), skipCSSSpace(input), isCSSSpace(c.Byte))
		if got != c.Want {
			t.Fatalf("case %+v: Go got %q", c, got)
		}
	}
}
