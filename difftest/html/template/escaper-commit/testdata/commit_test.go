package template

import (
	"io"
	"strings"
	"testing"
	text "text/template"
	"text/template/parse"
)

func TestGoLeanEscaperCommit(t *testing.T) {
	for funcs := range 2 {
		for derived := range 2 {
			for edits := range 2 {
				root := Must(New("root").Parse(`{{.}}{{template "before"}}body`))
				e := makeEscaper(root.nameSpace)
				action := root.Tree.Root.Nodes[0].(*parse.ActionNode)
				call := root.Tree.Root.Nodes[1].(*parse.TemplateNode)
				literal := root.Tree.Root.Nodes[2].(*parse.TextNode)
				if funcs != 0 {
					e.output["root"] = context{state: stateJS}
				}
				if derived != 0 {
					e.derived["derived"] = text.Must(text.New("derived").Parse("derived output"))
				}
				e.called["root"] = true
				if edits != 0 {
					e.actionNodeEdits[action] = []string{"_html_template_htmlescaper"}
					e.templateNodeEdits[call] = "after"
					e.textNodeEdits[literal] = []byte("changed")
				}
				e.commit()
				if got := root.text.Lookup("derived"); (got != nil) != (derived != 0) ||
					(got != nil && got.Tree != e.derived["derived"].Tree) {
					t.Fatal("wrong derived template registration")
				}
				if (len(e.output) != 0) != (funcs != 0) ||
					(funcs != 0 && e.output["root"].state != stateJS) ||
					(len(e.derived) != 0) != (derived != 0) || len(e.called) != 0 ||
					len(e.actionNodeEdits)+len(e.templateNodeEdits)+len(e.textNodeEdits) != 0 {
					t.Fatal("commit did not preserve persistent maps and clear transient maps")
				}
				wantPipeline, wantCall, wantText := ".", "before", "body"
				if edits != 0 {
					wantPipeline, wantCall, wantText = ". | _html_template_htmlescaper", "after", "changed"
				}
				if action.Pipe.String() != wantPipeline || call.Name != wantCall || string(literal.Text) != wantText {
					t.Fatalf("wrong edits: %s, %s, %s", action.Pipe, call.Name, literal.Text)
				}
				probe, err := root.text.New("probe").Parse(`{{_html_template_htmlescaper .}}`)
				if (err == nil) != (funcs != 0) {
					t.Fatalf("functions flag %d: parse error %v", funcs, err)
				}
				if err == nil {
					var out strings.Builder
					if err := probe.Execute(&out, "<"); err != nil || out.String() != "&lt;" {
						t.Fatalf("function output %q, error %v", out.String(), err)
					}
				}
				if derived != 0 {
					if err := root.text.ExecuteTemplate(io.Discard, "derived", nil); err != nil {
						t.Fatal(err)
					}
				}
			}
		}
	}
	e := makeEscaper(new(nameSpace))
	node := new(parse.TextNode)
	e.textNodeEdits[node] = []byte("pending")
	e.called["pending"] = true
	got := func() (value any) {
		defer func() { value = recover() }()
		e.commit()
		return nil
	}()
	if got != "no templates in name space" || !e.called["pending"] ||
		string(e.textNodeEdits[node]) != "pending" || len(node.Text) != 0 {
		t.Fatalf("empty namespace panic %v or edits changed", got)
	}
}
