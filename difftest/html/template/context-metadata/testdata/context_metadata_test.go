package template

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"slices"
	"testing"
	"text/template/parse"
)

type contextMetadataFixture struct {
	Codes    [6]byte
	Depth    []int
	Present  bool
	Error    byte
	Mutation byte
	Name     string
	Want     string
}

func contextVariant(c context, mutation byte) context {
	switch mutation {
	case 1:
		c.state++
	case 2:
		c.delim++
	case 3:
		c.urlPart++
	case 4:
		c.jsCtx++
	case 5:
		c.attr++
	case 6:
		c.element++
	case 7:
		c.jsBraceDepth = append(append([]int(nil), c.jsBraceDepth...), 17)
	case 8:
		if c.err == nil {
			c.err = &Error{Description: "fixture<&"}
		} else {
			c.err = nil
		}
	case 9:
		if len(c.jsBraceDepth) == 0 {
			if c.jsBraceDepth == nil {
				c.jsBraceDepth = make([]int, 0)
			} else {
				c.jsBraceDepth = nil
			}
		}
	case 10:
		c.n = &parse.BreakNode{NodeType: parse.NodeBreak}
	case 11:
		if c.err != nil {
			copied := *c.err
			c.err = &copied
		}
	}
	return c
}

func TestGoLeanContextMetadata(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_HTML_CONTEXT_METADATA"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for {
		var c contextMetadataFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				return
			}
			t.Fatal(err)
		}
		original := context{state: state(c.Codes[0]), delim: delim(c.Codes[1]), urlPart: urlPart(c.Codes[2]),
			jsCtx: jsCtx(c.Codes[3]), attr: attr(c.Codes[4]), element: element(c.Codes[5])}
		if c.Present {
			original.jsBraceDepth = append(make([]int, 0, len(c.Depth)), c.Depth...)
		}
		if c.Error != 0 {
			original.err = &Error{Description: "fixture<&"}
		}
		if c.Codes[0]%2 == 0 {
			original.n = &parse.BreakNode{NodeType: parse.NodeBreak}
		}
		changed := contextVariant(original, c.Mutation)
		clone := original.clone()
		fieldsPreserved := clone.state == original.state && clone.delim == original.delim &&
			clone.urlPart == original.urlPart && clone.jsCtx == original.jsCtx &&
			clone.attr == original.attr && clone.element == original.element &&
			clone.n == original.n && clone.err == original.err &&
			slices.Equal(original.jsBraceDepth, clone.jsBraceDepth)
		independent := false
		if len(clone.jsBraceDepth) != 0 && len(original.jsBraceDepth) != 0 {
			independent = &clone.jsBraceDepth[0] != &original.jsBraceDepth[0]
		}
		result := fmt.Sprintf("%s %s %s %s %s x%x %t x%x %t %t %t %t %t %t",
			original.state.String(), original.delim.String(), original.urlPart.String(),
			original.attr.String(), original.element.String(), original.String(), original.eq(changed),
			original.mangle(c.Name), fieldsPreserved, clone.jsBraceDepth != nil, independent,
			isComment(original.state), isInTag(original.state), isInScriptLiteral(original.state))
		if result != c.Want {
			t.Fatalf("case %+v: Go got %q", c, result)
		}
	}
}
