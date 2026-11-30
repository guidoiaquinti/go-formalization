package syntax

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanSyntaxTokenHelpers(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_COMPILER_SYNTAX_TOKEN_HELPERS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	for row := 0; ; row++ {
		var c struct {
			Tok, Op    int
			Mask       uint64
			Rune       int32
			Identifier string
			Want       string
		}
		err := dec.Decode(&c)
		if err == io.EOF && row > 0 {
			t.Logf("%d pinned lexical rows", row)
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		tok, op := token(c.Tok), Operator(c.Op)
		fast := "-"
		if tok >= _EOF && tok <= tokenCount {
			fast = tokStrFast(tok)
		}
		got := strings.Join([]string{tok.String(), op.String(), fast, strconv.FormatBool(contains(c.Mask, tok)), fmt.Sprint(lower(c.Rune)),
			strconv.FormatBool(isLetter(c.Rune)), strconv.FormatBool(isDecimal(c.Rune)), strconv.FormatBool(isHex(c.Rune)),
			fmt.Sprint(hash([]byte(c.Identifier)))}, "|")
		if got != c.Want {
			t.Fatalf("row %d %+v: native %q oracle %q", row, c, got, c.Want)
		}
	}
}
