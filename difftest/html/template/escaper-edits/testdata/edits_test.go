package template

import (
	"fmt"
	"math/rand"
	"strconv"
	"testing"
	"text/template/parse"
)

func editPanic(call func()) (result any) {
	defer func() { result = recover() }()
	call()
	return nil
}

func TestGoLeanEscaperEdits(t *testing.T) {
	tree := Must(New("edit").Parse("before{{.}}{{template \"callee\"}}")).Tree
	text := tree.Root.Nodes[0].(*parse.TextNode)
	action := tree.Root.Nodes[1].(*parse.ActionNode)
	callee := tree.Root.Nodes[2].(*parse.TemplateNode)
	textTwin := text.Copy().(*parse.TextNode)
	actionTwin := action.Copy().(*parse.ActionNode)
	calleeTwin := callee.Copy().(*parse.TemplateNode)
	values := []int64{0, 1, -1}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 20_000 {
			values = append(values, int64(rng.Uint64()))
		}
	}
	for i, v := range values {
		value := strconv.FormatInt(v, 10)
		e := makeEscaper(nil)
		if i%3 == 1 {
			// Presence includes entries holding nil or the empty string.
			e.textNodeEdits[text] = nil
			e.actionNodeEdits[action] = nil
			e.templateNodeEdits[callee] = ""
		}
		if i%3 == 2 {
			e = escaper{}
		}
		if i%3 == 0 {
			// Identical text with a different pointer must not trigger sharing.
			e.textNodeEdits[textTwin] = []byte("other")
			e.actionNodeEdits[actionTwin] = []string{"other"}
			e.templateNodeEdits[calleeTwin] = "other"
		}
		calls := []struct {
			node parse.Node
			run  func()
		}{
			{text, func() { e.editTextNode(text, []byte(value)) }},
			{action, func() { e.editActionNode(action, []string{value}) }},
			{callee, func() { e.editTemplateNode(callee, value) }},
		}
		for _, c := range calls {
			got := editPanic(c.run)
			switch i % 3 {
			case 0:
				if got != nil {
					t.Fatalf("row %d unexpected panic %v", i, got)
				}
			case 1:
				if got != fmt.Sprintf("node %s shared between templates", c.node) {
					t.Fatalf("row %d duplicate panic %v", i, got)
				}
			case 2:
				if fmt.Sprint(got) != "assignment to entry in nil map" {
					t.Fatalf("row %d nil map panic %v", i, got)
				}
			}
		}
		switch i % 3 {
		case 0:
			if string(e.textNodeEdits[text]) != value || len(e.actionNodeEdits[action]) != 1 || e.actionNodeEdits[action][0] != value || e.templateNodeEdits[callee] != value ||
				string(e.textNodeEdits[textTwin]) != "other" || e.actionNodeEdits[actionTwin][0] != "other" || e.templateNodeEdits[calleeTwin] != "other" {
				t.Fatalf("row %d edits were not recorded by identity", i)
			}
		case 1:
			if e.textNodeEdits[text] != nil || e.actionNodeEdits[action] != nil || e.templateNodeEdits[callee] != "" {
				t.Fatalf("row %d duplicate replaced the existing edit", i)
			}
		}
	}
	t.Logf("%d cases per editor passed", len(values))
}
