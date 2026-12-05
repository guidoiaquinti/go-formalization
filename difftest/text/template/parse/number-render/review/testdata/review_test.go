package parse

import (
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanNumberRenderReview(t *testing.T) {
	const prefix = "prefix\x00"
	node := &NumberNode{Text: "+0007", IsInt: true, Int64: 7}
	checkString := func(call func(*NumberNode) string) bool {
		return call(node) == "+0007"
	}
	if !checkString((*NumberNode).String) || checkString(func(node *NumberNode) string {
		return strconv.FormatInt(node.Int64, 10)
	}) {
		t.Error("String control failed to preserve original numeric spelling")
	}
	checkWrite := func(call func(*NumberNode, *strings.Builder)) bool {
		var out strings.Builder
		out.WriteString(prefix)
		call(node, &out)
		return out.String() == prefix+"+0007"
	}
	if !checkWrite((*NumberNode).writeTo) || checkWrite(func(node *NumberNode, out *strings.Builder) {
		out.Reset()
		out.WriteString(node.Text)
	}) {
		t.Error("writeTo control failed to preserve builder prefix")
	}
}
