package template

import (
	"slices"
	"testing"
	text "text/template"
	"text/template/parse"
)

func TestGoLeanEscapeListConditionally(t *testing.T) {
	for mode := range 3 {
		for jumps := range 2 {
			e := makeEscaper(new(nameSpace))
			e.rangeContext = new(rangeContext)
			e.output["seed"] = context{state: stateJS}
			e.called["outer"] = true
			action, call, node := new(parse.ActionNode), new(parse.TemplateNode), new(parse.TextNode)
			derived := text.New("derived")
			jump := new(parse.BreakNode)
			var list *parse.ListNode
			if jumps != 0 {
				list = &parse.ListNode{Nodes: []parse.Node{jump}}
			}
			wantState := stateText
			if jumps != 0 {
				wantState = stateDead
			}
			var filter func(*escaper, context) bool
			calls := 0
			if mode != 0 {
				filter = func(trial *escaper, got context) bool {
					calls++
					if got.state != wantState || trial.ns != e.ns || trial.rangeContext != e.rangeContext ||
						trial.output["seed"].state != stateJS || trial.called["outer"] ||
						len(trial.rangeContext.breaks) != jumps {
						t.Fatalf("filter received wrong trial state: %v, %v, %v", got, trial.output, trial.called)
					}
					trial.output["seed"] = context{state: stateURL}
					trial.derived["derived"] = derived
					trial.called["inner"] = true
					trial.actionNodeEdits[action] = []string{"action"}
					trial.templateNodeEdits[call] = "renamed"
					trial.textNodeEdits[node] = []byte("text")
					return mode == 2
				}
			}
			got, accepted := e.escapeListConditionally(context{}, list, filter)
			wantCalls := 0
			if mode != 0 {
				wantCalls = 1
			}
			if got.state != wantState || accepted != (mode == 2) || calls != wantCalls ||
				!e.called["outer"] || len(e.rangeContext.breaks) != jumps ||
				(jumps != 0 && e.rangeContext.breaks[0].n != jump) {
				t.Fatalf("mode %d, jumps %d: context %v, accepted %t, filter calls %d, breaks %v",
					mode, jumps, got, accepted, calls, e.rangeContext.breaks)
			}
			if mode == 2 {
				if e.output["seed"].state != stateURL || e.derived["derived"] != derived ||
					!e.called["inner"] || !slices.Equal(e.actionNodeEdits[action], []string{"action"}) ||
					e.templateNodeEdits[call] != "renamed" || string(e.textNodeEdits[node]) != "text" {
					t.Fatal("accepted trial changes were not merged")
				}
			} else if e.output["seed"].state != stateJS || len(e.derived) != 0 ||
				e.called["inner"] || len(e.actionNodeEdits)+len(e.templateNodeEdits)+len(e.textNodeEdits) != 0 {
				t.Fatal("rejected trial changes leaked")
			}
		}
	}
}
