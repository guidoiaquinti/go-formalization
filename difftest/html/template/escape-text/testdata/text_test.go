package template

import (
	"testing"
	"text/template/parse"
)

func TestGoLeanEscapeText(t *testing.T) {
	for _, tc := range []struct {
		start, end  state
		input, edit string
		queued      bool
	}{
		{stateText, stateText, "a < b", "a &lt; b", true},
		{stateText, stateText, "<!DOCTYPE html>", "", false},
		{stateText, stateText, "A<!--hidden-->B", "AB", true},
		{stateCSSBlockCmt, stateCSS, "x*/", " ", true},
		{stateJSBlockCmt, stateJS, "x\n*/", "\n", true},
		{stateCSSBlockCmt, stateCSSBlockCmt, "unfinished", " ", true},
	} {
		e := makeEscaper(nil)
		node := &parse.TextNode{Text: []byte(tc.input)}
		got := e.escapeText(context{state: tc.start}, node)
		edit, queued := e.textNodeEdits[node]
		if got.state != tc.end || got.err != nil || queued != tc.queued ||
			string(edit) != tc.edit || string(node.Text) != tc.input {
			t.Fatalf("%q: context %v, queued %t, edit %q, node %q", tc.input, got, queued, edit, node.Text)
		}
	}
}
