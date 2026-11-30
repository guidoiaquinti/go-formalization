package template

import (
	"slices"
	"strings"
	"testing"
	"text/template/parse"
)

func TestGoLeanEscapeDispatch(t *testing.T) {
	for _, fixture := range []string{"action", "break", "comment", "continue", "if", "list", "range", "template", "text", "with", "panic"} {
		t.Run(fixture, func(t *testing.T) {
			e := makeEscaper(new(nameSpace))
			rc := new(rangeContext)
			e.rangeContext = rc
			start := context{}
			text := &parse.TextNode{Text: []byte("<script>")}
			var node parse.Node
			switch fixture {
			case "action":
				node = Must(New("root").Parse(`{{.}}`)).Tree.Root.Nodes[0]
			case "break":
				node = new(parse.BreakNode)
			case "continue":
				node = new(parse.ContinueNode)
			case "comment":
				node = new(parse.CommentNode)
			case "if", "with":
				node = Must(New("root").Parse("{{" + fixture + " .}}<script>{{end}}")).Tree.Root.Nodes[0]
			case "range":
				node = Must(New("root").Parse(`{{range .}}plain{{end}}`)).Tree.Root.Nodes[0]
			case "list":
				node = &parse.ListNode{Nodes: []parse.Node{text}}
			case "text":
				node = text
			case "template":
				node = &parse.TemplateNode{Name: "callee"}
				e.output["callee"] = context{state: stateJS}
			case "panic":
				node = &parse.BoolNode{True: true}
			}
			var got context
			panicValue := func() (value any) {
				defer func() { value = recover() }()
				got = e.escape(start, node)
				return nil
			}()
			if fixture == "panic" {
				if panicValue != "escaping true is unimplemented" {
					t.Fatalf("got panic %v", panicValue)
				}
				return
			}
			if panicValue != nil {
				t.Fatalf("unexpected panic %v", panicValue)
			}
			want := stateText
			switch fixture {
			case "action":
				if !slices.Equal(e.actionNodeEdits[node.(*parse.ActionNode)], []string{"_html_template_htmlescaper"}) {
					t.Fatal("action edit missing")
				}
			case "break", "continue":
				want = stateDead
				jumps, other := rc.breaks, rc.continues
				if fixture == "continue" {
					jumps, other = other, jumps
				}
				if len(jumps) != 1 || len(other) != 0 || jumps[0].n != node || !jumps[0].eq(start) {
					t.Fatalf("wrong jump records: %v, %v", jumps, other)
				}
			case "if", "with":
				want = stateError
				if got.err == nil || got.err.ErrorCode != ErrBranchEnd ||
					!strings.HasPrefix(got.err.Description, "{{"+fixture+"}}") {
					t.Fatalf("wrong branch diagnostic %v", got.err)
				}
			case "template":
				want = stateJS
				if !e.called["callee"] {
					t.Fatal("call marker missing")
				}
			case "list", "text":
				want = stateJS
			case "range":
				if e.rangeContext != rc {
					t.Fatal("range context was not restored")
				}
			}
			if got.state != want {
				t.Fatalf("got %v, want state %v", got, want)
			}
		})
	}
}
