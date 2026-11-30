package template

import (
	"fmt"
	"testing"
)

func TestGoLeanContextAfterText(t *testing.T) {
	for i, tc := range []struct {
		start context
		input string
		want  string
	}{
		{context{state: stateURL, delim: delimDoubleQuote}, "abc?", "8 0 2 4"},
		{context{state: stateURL, delim: delimDoubleQuote}, "abc&#63;", "8 0 2 8"},
		{context{state: stateURL, delim: delimDoubleQuote}, "abc?\"", "1 0 0 5"},
		{context{state: stateAttr, delim: delimSingleQuote, element: elementScript, attr: attrScriptType}, "text/plain'", "1 0 0 11"},
		{context{state: stateAttr, delim: delimSingleQuote, element: elementScript, attr: attrScriptType}, "text/javascript'", "1 1 0 16"},
		{context{state: stateAttr, delim: delimSpaceOrTagEnd}, "abc>", "1 0 0 3"},
		{context{state: stateAttr, delim: delimSpaceOrTagEnd}, "a=b>", "bad HTML"},
		{context{state: stateJS, element: elementScript}, "</script>", "0 0 0 0"},
	} {
		got, n := contextAfterText(tc.start, []byte(tc.input))
		result := fmt.Sprintf("%d %d %d %d", got.state, got.element, got.urlPart, n)
		if got.state == stateError && got.err != nil && got.err.ErrorCode == ErrBadHTML && n == len(tc.input) {
			result = "bad HTML"
		}
		if result != tc.want {
			t.Fatalf("fixture %d: Go %q, want %q", i, result, tc.want)
		}
	}
}
