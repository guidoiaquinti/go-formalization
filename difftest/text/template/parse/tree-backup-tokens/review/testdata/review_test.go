package parse

import "testing"

func TestGoLeanTreeBackupTokensReview(t *testing.T) {
	zero := item{pos: 10, val: "original"}
	one := item{pos: 20, val: "first argument for slot one"}
	two := item{pos: 30, val: "first argument for slot two"}
	initial := Tree{token: [3]item{zero, {}, two}, peekCount: -7, Name: "preserve"}

	checkTwo := func(call func(*Tree, item)) bool {
		tree := initial
		call(&tree, one)
		return tree.Name == initial.Name && tree.token == [3]item{zero, one, two} &&
			tree.peekCount == 2 && tree.next() == one && tree.next() == zero
	}
	if !checkTwo((*Tree).backup2) || checkTwo(func(tree *Tree, tok item) {
		tree.token[1] = tok
		tree.peekCount += 2
	}) {
		t.Fatal("backup2 control failed exact slot/count or accepted incrementing the old count")
	}

	checkThree := func(call func(*Tree, item, item)) bool {
		tree := initial
		tree.token[2] = item{}
		call(&tree, two, one)
		return tree.Name == initial.Name && tree.token == [3]item{zero, one, two} &&
			tree.peekCount == 3 && tree.next() == two && tree.next() == one && tree.next() == zero
	}
	if !checkThree((*Tree).backup3) || checkThree(func(tree *Tree, first, second item) {
		tree.token[1], tree.token[2] = first, second
		tree.peekCount = 3
	}) {
		t.Fatal("backup3 control failed token replay or accepted reversed slots")
	}
}
