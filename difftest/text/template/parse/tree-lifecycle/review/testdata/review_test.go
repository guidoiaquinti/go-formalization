package parse

import "testing"

func TestGoLeanTreeLifecycleReview(t *testing.T) {
	checkStart := func(call func(*Tree, []map[string]any, *lexer, map[string]*Tree)) bool {
		tree := &Tree{Root: &ListNode{}, Mode: ParseComments, stackDepth: 17}
		l := &lexer{}
		var typedNil func()
		funcs := []map[string]any{{"break": typedNil, "continue": nil}}
		call(tree, funcs, l, map[string]*Tree{"self": tree})
		return tree.Root == nil && tree.stackDepth == 0 && tree.lex == l &&
			len(tree.vars) == 1 && tree.vars[0] == "$" && tree.treeSet["self"] == tree &&
			l.options.emitComment && !l.options.breakOK && l.options.continueOK
	}
	if !checkStart((*Tree).startParse) || checkStart(func(tree *Tree, funcs []map[string]any, l *lexer, set map[string]*Tree) {
		tree.startParse(funcs, l, set)
		l.options.breakOK = true
	}) {
		t.Fatal("startParse control failed to distinguish a typed-nil break binding")
	}
	checkStop := func(call func(*Tree)) bool {
		root := &ListNode{}
		l := &lexer{options: lexOptions{emitComment: true}}
		tree := &Tree{Root: root, Mode: ParseComments, lex: l, vars: []string{"$"},
			funcs: []map[string]any{{}}, treeSet: map[string]*Tree{}}
		call(tree)
		return tree.Root == root && tree.Mode == ParseComments && l.options.emitComment &&
			tree.lex == nil && tree.vars == nil && tree.funcs == nil && tree.treeSet == nil
	}
	if !checkStop((*Tree).stopParse) || checkStop(func(tree *Tree) {
		l := tree.lex
		tree.stopParse()
		l.options = lexOptions{}
	}) {
		t.Fatal("stopParse control failed to distinguish mutating the detached lexer")
	}
}
