package parse

import "testing"

func TestGoLeanTreeFunctionsTemplateReview(t *testing.T) {
	const name = "raw\xff"
	var typedNil func()
	tree := &Tree{funcs: []map[string]any{nil, {name: nil}, {name: typedNil, "unused": nil}}}
	checkLookup := func(call func(*Tree, string) bool) bool {
		return call(tree, name) && !call(tree, "raw") && !call(tree, "unused")
	}
	if !checkLookup((*Tree).hasFunction) || checkLookup(func(tree *Tree, name string) bool {
		for _, bindings := range tree.funcs {
			if _, found := bindings[name]; found {
				return true
			}
		}
		return false
	}) {
		t.Fatal("lookup control failed to distinguish key presence from nonnil interface values")
	}

	pipe := &PipeNode{}
	checkConstructor := func(call func(*Tree, Pos, int, string, *PipeNode) *TemplateNode) bool {
		first, second := call(tree, -9, 31, name, pipe), call(tree, -9, 31, name, pipe)
		empty := call(nil, 0, 0, "", nil)
		return first != nil && second != nil && first != second && first.NodeType == NodeTemplate &&
			first.tr == tree && first.Pipe == pipe && first.Name == name && first.Pos == -9 &&
			first.Line == 31 && empty != nil && empty.tr == nil && empty.Pipe == nil
	}
	if !checkConstructor((*Tree).newTemplate) || checkConstructor(func(tree *Tree, pos Pos, line int, name string, p *PipeNode) *TemplateNode {
		return tree.newTemplate(pos, line, name, p.CopyPipe())
	}) {
		t.Fatal("constructor control failed to distinguish copying the supplied pipeline")
	}
}
