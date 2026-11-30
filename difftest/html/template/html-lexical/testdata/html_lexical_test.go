package template

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

type goLeanHTMLLexicalFixture struct {
	Byte             byte
	Offset           int
	Input, Tag, Want string
}

func goLeanHTMLLexicalWire(input []byte) string {
	components := make([]string, len(input))
	for i, c := range input {
		components[i] = strconv.Itoa(int(c))
	}
	return strings.Join(components, ",")
}

func TestGoLeanHTMLLexical(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_HTML_LEXICAL"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for n := 0; ; n++ {
		var r goLeanHTMLLexicalFixture
		if err := decoder.Decode(&r); err != nil {
			if err != io.EOF || n == 0 {
				t.Fatalf("row %d: %v", n, err)
			}
			break
		}
		input, b := []byte(r.Input), r.Byte
		tagEnd, element := eatTagName(input, r.Offset)
		attrEnd, diag := eatAttrName(input, r.Offset)
		var message string
		if diag != nil {
			if diag.ErrorCode != ErrBadHTML || diag.Node != nil || diag.Line != 0 || diag.Name != "" {
				t.Fatalf("row %d: unexpected error fields %+v", n, diag)
			}
			message = diag.Description
		}
		got := fmt.Sprintf("%t|%t|%t|%t|%d|%d:%d|%d:%s|%d|%t|%s|%d",
			asciiAlpha(b), asciiAlphaNum(b), isHTMLSpace(b), isHTMLSpaceOrASCIIAlnum(b), eatWhiteSpace(input, r.Offset),
			tagEnd, element, attrEnd, goLeanHTMLLexicalWire([]byte(message)), indexTagEnd(input, []byte(r.Tag)),
			containsSpecialScriptTag(input), goLeanHTMLLexicalWire(escapeSpecialScriptTags(input)), attrType(r.Input))
		if got != r.Want {
			t.Fatalf("row %d %+v: Go %q", n, r, got)
		}
	}
}
