package parse

import (
	"math"
	"testing"
)

func TestGoLeanTreeCopyBackupReview(t *testing.T) {
	tree := &Tree{Name: "source", ParseName: "input", Mode: ParseComments, text: "\xff",
		leftDelim: "<%", rightDelim: "%>", peekCount: math.MaxInt}
	tree.Root = &ListNode{tr: tree, Nodes: []Node{&TextNode{Text: []byte("child")}}}
	checkCopy := func(call func(*Tree) *Tree) bool {
		got := call(tree)
		return got != nil && got != tree && got.Name == tree.Name && got.ParseName == tree.ParseName &&
			got.text == tree.text && got.leftDelim == "<%" && got.rightDelim == "%>" &&
			got.Mode == 0 && got.peekCount == 0 && got.Root != nil && got.Root != tree.Root &&
			got.Root.tr == tree && len(got.Root.Nodes) == 1 && got.Root.Nodes[0] != tree.Root.Nodes[0]
	}
	if !checkCopy((*Tree).Copy) || checkCopy(func(old *Tree) *Tree {
		copied := old.Copy()
		copied.Mode = old.Mode
		return copied
	}) {
		t.Fatal("Copy control failed to distinguish retaining Mode")
	}

	checkBackup := func(call func(*Tree)) bool {
		copy := *tree
		tokenBefore := item{pos: 42, val: "keep"}
		copy.token[1] = tokenBefore
		call(&copy)
		return copy.peekCount == math.MinInt && copy.token[1] == tokenBefore && copy.Mode == tree.Mode
	}
	if !checkBackup((*Tree).backup) || checkBackup(func(tree *Tree) {
		tree.peekCount++
		tree.token[1] = item{}
	}) {
		t.Fatal("backup control failed wraparound or accepted clearing a lookahead token")
	}
}
