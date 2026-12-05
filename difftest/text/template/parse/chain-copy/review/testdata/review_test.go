package parse

import (
	"slices"
	"testing"
)

func TestGoLeanChainCopyReview(t *testing.T) {
	first := &Tree{Name: "equal contents"}
	second := &Tree{Name: "equal contents"}
	child := &BoolNode{True: true}
	type sample struct {
		tree   *Tree
		child  Node
		fields []string
	}
	samples := []sample{
		{first, child, []string{"", "\x00\xff", ""}},
		{second, (*BoolNode)(nil), nil},
		{nil, nil, []string{}},
	}
	copyFailures := func(copyNode func(*ChainNode) Node) int {
		var failures int
		for i, s := range samples {
			old := &ChainNode{
				NodeType: NodeDot,
				Pos:      Pos(-i - 1),
				tr:       s.tree,
				Node:     s.child,
				Field:    slices.Clone(s.fields),
			}
			result, ok := copyNode(old).(*ChainNode)
			if !ok || result == nil || result == old || result.NodeType != NodeChain ||
				result.Pos != old.Pos || result.tr != s.tree || result.Node != s.child ||
				result.Field == nil || !slices.Equal(result.Field, s.fields) {
				failures++
				continue
			}
			if len(result.Field) != 0 {
				result.Field[0] = "copy mutation"
				changedOld := !slices.Equal(old.Field, s.fields)
				old.Field[1] = "original mutation"
				if changedOld || result.Field[1] != s.fields[1] {
					failures++
				}
			}
		}
		return failures
	}
	treeFailures := func(tree func(*ChainNode) *Tree) int {
		var failures int
		for _, s := range samples {
			if tree(&ChainNode{tr: s.tree}) != s.tree {
				failures++
			}
		}
		return failures
	}

	if got := copyFailures((*ChainNode).Copy); got != 0 {
		t.Errorf("Copy: %d mismatches, want zero", got)
	}
	if got := treeFailures((*ChainNode).tree); got != 0 {
		t.Errorf("tree: %d mismatches, want zero", got)
	}

	aliasFields := func(c *ChainNode) Node {
		fields := c.Field
		if fields == nil {
			fields = []string{}
		}
		return &ChainNode{NodeType: NodeChain, Pos: c.Pos, tr: c.tr, Node: c.Node, Field: fields}
	}
	reuseTag := func(c *ChainNode) Node {
		return &ChainNode{NodeType: c.NodeType, Pos: c.Pos, tr: c.tr, Node: c.Node, Field: append([]string{}, c.Field...)}
	}
	cloneTree := func(c *ChainNode) *Tree {
		if c.tr == nil {
			return nil
		}
		return &Tree{Name: c.tr.Name}
	}
	if got := copyFailures(aliasFields); got != 1 {
		t.Errorf("aliased fields mutant: %d mismatches, want 1", got)
	}
	if got := copyFailures(reuseTag); got != 3 {
		t.Errorf("reuse tag mutant: %d mismatches, want 3", got)
	}
	if got := treeFailures(cloneTree); got != 2 {
		t.Errorf("clone tree mutant: %d mismatches, want 2", got)
	}

	t.Run("nil receiver Copy", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Error("Copy returned on nil receiver")
			}
		}()
		(*ChainNode)(nil).Copy()
	})
	t.Run("nil receiver tree", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Error("tree returned on nil receiver")
			}
		}()
		(*ChainNode)(nil).tree()
	})
}
