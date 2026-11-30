package template

import (
	"encoding/gob"
	"fmt"
	"os"
	"strings"
	"testing"
	"text/template/parse"
)

type pipelineFixture struct {
	Arguments []int
	Want      string
}

var pipeNames = [...]string{
	"html", "urlquery", "_html_template_attrescaper", "_html_template_htmlescaper",
	"_html_template_rcdataescaper", "_html_template_urlescaper", "_html_template_urlnormalizer",
	"_html_template_commentescaper", "_html_template_cssescaper", "_html_template_jsregexpescaper",
	"_html_template_jsstrescaper", "_html_template_jstmpllitescaper", "_html_template_cssvaluefilter",
	"_eval_args_", "quote", "日本語", "", "a / b",
}

func pipelineName(i int) string {
	if i >= 0 && i < len(pipeNames) {
		return pipeNames[i]
	}
	return fmt.Sprintf("user_%d", i)
}

func pipelineNodes(words []int) []*parse.CommandNode {
	out := make([]*parse.CommandNode, 0, len(words))
	for i, w := range words {
		identifier := w >= 0
		if w < 0 {
			w = -w
		}
		pos := parse.Pos(3*i + 2)
		var primary parse.Node = &parse.StringNode{NodeType: parse.NodeString, Pos: pos, Text: pipelineName(w)}
		if identifier {
			primary = parse.NewIdentifier(pipelineName(w)).SetPos(pos)
		}
		cmd := &parse.CommandNode{NodeType: parse.NodeCommand, Pos: parse.Pos(7*i + 1), Args: []parse.Node{primary}}
		if w%3 == 0 {
			cmd.Args = append(cmd.Args, &parse.StringNode{NodeType: parse.NodeString, Pos: pos + 1, Text: "arg"})
		}
		out = append(out, cmd)
	}
	return out
}

func describePipeline(t *testing.T, list []*parse.CommandNode) string {
	t.Helper()
	all := make([]string, 0, len(list))
	for _, cmd := range list {
		if cmd.Type() != parse.NodeCommand {
			t.Fatalf("unexpected command tag %v", cmd.Type())
		}
		args := make([]string, 0, len(cmd.Args))
		for _, arg := range cmd.Args {
			switch a := arg.(type) {
			case *parse.IdentifierNode:
				if a.Type() != parse.NodeIdentifier {
					t.Fatalf("unexpected identifier tag %v", a.Type())
				}
				args = append(args, fmt.Sprintf("1:%d:%s", a.Position(), a.Ident))
			case *parse.StringNode:
				args = append(args, fmt.Sprintf("0:%d:%s", a.Position(), a.Text))
			default:
				t.Fatalf("unexpected parse node %T", a)
			}
		}
		all = append(all, fmt.Sprintf("%d/%s", cmd.Position(), strings.Join(args, ",")))
	}
	return strings.Join(all, ";")
}

func pipelineNudge(row []int) (result string) {
	defer func() {
		if recover() != nil {
			result = "panic"
		}
	}()
	step, a, d, u, j, e := row[0], row[1], row[2], row[3], row[4], row[5]
	diagnostic := &Error{Description: "sentinel"}
	node := &parse.BreakNode{}
	depth := []int{row[8]}
	c := nudge(context{state: state(step), attr: attr(a), delim: delim(d), urlPart: urlPart(u),
		jsCtx: jsCtx(j), element: element(e), err: diagnostic, n: node, jsBraceDepth: depth})
	var errID, nodeID int
	if c.err == diagnostic && c.err.Description == "sentinel" {
		errID = row[6]
	}
	if c.n == node {
		nodeID = row[7]
	}
	if len(c.jsBraceDepth) != 1 || &c.jsBraceDepth[0] != &depth[0] {
		return "changed depth backing"
	}
	return fmt.Sprintf("%d,%d,%d,%d,%d,%d|%v|%d|%d", c.state, c.delim, c.urlPart, c.jsCtx, c.attr, c.element,
		c.jsBraceDepth, errID, nodeID)
}

func pipelineRow(t *testing.T, row []int) string {
	t.Helper()
	switch row[0] {
	case 0:
		a, b := pipelineName(row[1]), pipelineName(row[2])
		return fmt.Sprintf("%s|%s|%t", normalizeEscFn(a), normalizeEscFn(b), escFnsEq(a, b))
	case 1:
		return describePipeline(t, []*parse.CommandNode{newIdentCmd(pipelineName(row[1]), parse.Pos(row[2]))})
	case 2:
		return describePipeline(t, appendCmd(pipelineNodes(row[2:]), pipelineNodes(row[1:2])[0]))
	case 3:
		k := 3 + row[2]
		pipe := &parse.PipeNode{Pos: parse.Pos(row[1]), Cmds: pipelineNodes(row[3:k])}
		names := make([]string, 0, len(row)-k)
		for _, name := range row[k:] {
			names = append(names, pipelineName(name))
		}
		ensurePipelineContains(pipe, names)
		return describePipeline(t, pipe.Cmds) + "|" + strings.Join(names, ",")
	default:
		return pipelineNudge(row[1:])
	}
}

func TestGoLeanPipeline(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_HTML_PIPELINE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var cases []pipelineFixture
	if err := gob.NewDecoder(f).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	for i, c := range cases {
		if got := pipelineRow(t, c.Arguments); got != c.Want {
			t.Fatalf("row %d input %v: Go %q, Lean %q", i, c.Arguments, got, c.Want)
		}
	}
	t.Logf("%d pipeline observations agree", len(cases))
}
