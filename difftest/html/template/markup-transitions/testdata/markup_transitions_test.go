package template

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"text/template/parse"
)

type goLeanMarkupContext struct {
	State, Delim, URL, JS, Attr, Element, Err, Node, Depth int
}
type goLeanMarkupFixture struct {
	Context     goLeanMarkupContext
	Input, Want string
}

func goLeanObserveTransition(t *testing.T, transition func(context, []byte) (context, int), initial context, s []byte) (out string) {
	t.Helper()
	defer func() {
		if p := recover(); p != nil {
			switch reason := p.(type) {
			case runtime.Error:
				if !strings.Contains(reason.Error(), "index out of range") {
					panic(p)
				}
				out = "panic:bounds"
			case string:
				out = "panic:" + reason
			default:
				panic(p)
			}
		}
	}()
	c, n := transition(initial, s)
	fields := make([]string, 0, len(c.jsBraceDepth))
	for _, v := range c.jsBraceDepth {
		fields = append(fields, strconv.Itoa(v))
	}
	depth := "-"
	if c.jsBraceDepth != nil {
		depth = "x" + strings.Join(fields, ",")
	}
	failure, diagnostic := 0, ""
	if c.err != nil {
		if c.err == initial.err {
			failure = 1
		} else {
			if c.err.ErrorCode != ErrBadHTML || c.err.Name != "" || c.err.Line != 0 || c.err.Node != nil {
				t.Fatalf("unexpected transition error %+v", c.err)
			}
			failure = 2
			codes := make([]string, len(c.err.Description))
			for i := range len(c.err.Description) {
				codes[i] = strconv.Itoa(int(c.err.Description[i]))
			}
			diagnostic = strings.Join(codes, ",")
		}
	}
	node := 0
	if c.n != nil {
		if c.n != initial.n {
			t.Fatal("unexpected replacement node identity")
		}
		node = 1
	}
	if len(c.jsBraceDepth) > 0 && (len(initial.jsBraceDepth) == 0 || &c.jsBraceDepth[0] != &initial.jsBraceDepth[0]) {
		t.Fatal("unexpected replacement depth storage")
	}
	return fmt.Sprintf("%d,%d,%d,%d,%d,%d,%d,%d,%d:%s:%s", c.state, c.delim, c.urlPart, c.jsCtx, c.attr, c.element,
		failure, node, n, depth, diagnostic)
}

func TestGoLeanMarkupTransitions(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_HTML_MARKUP_TRANSITIONS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for n := 0; ; n++ {
		var row goLeanMarkupFixture
		if err := decoder.Decode(&row); err != nil {
			if err != io.EOF || n == 0 {
				t.Fatalf("row %d: %v", n, err)
			}
			break
		}
		src := row.Context
		c := context{state: state(src.State), delim: delim(src.Delim), urlPart: urlPart(src.URL), jsCtx: jsCtx(src.JS),
			attr: attr(src.Attr), element: element(src.Element)}
		switch {
		case src.Depth == 0:
			c.jsBraceDepth = []int{}
		case src.Depth > 0:
			c.jsBraceDepth = []int{src.Depth, -src.Depth}
		}
		if src.Err != 0 {
			c.err = &Error{Description: "prior"}
		}
		if src.Node != 0 {
			c.n = &parse.TextNode{Text: []byte("existing")}
		}
		var outputs []string
		for _, transition := range []func(context, []byte) (context, int){
			tText, tTag, tAttrName, tAfterName, tBeforeValue, tHTMLCmt, tSpecialTagEnd, tAttr, tURL,
			tBlockCmt, tLineCmt, tError, tMetaContent, tMetaContentURL,
		} {
			outputs = append(outputs, goLeanObserveTransition(t, transition, c, []byte(row.Input)))
		}
		if got := strings.Join(outputs, "|"); got != row.Want {
			t.Fatalf("row %d %+v: Go %q", n, row, got)
		}
	}
}
