package parse

import (
	"strings"
	"testing"
)

type chainReviewChild struct {
	Node
	render func(*strings.Builder)
}

func (c chainReviewChild) writeTo(sb *strings.Builder) { c.render(sb) }

func chainReviewPanic(run func()) (value any) {
	defer func() { value = recover() }()
	run()
	return nil
}

func TestGoLeanChainRenderReview(t *testing.T) {
	pipe := func(child Node) *PipeNode {
		return &PipeNode{Cmds: []*CommandNode{{Args: []Node{child}}}}
	}
	ordinary := &IdentifierNode{Ident: "source"}
	fields := []string{"", "A.B", "\x00\xff"}
	profiles := []struct {
		node *ChainNode
		want string
	}{
		{&ChainNode{Node: ordinary, Field: fields}, "source..A.B.\x00\xff"},
		{&ChainNode{Node: pipe(ordinary), Field: fields}, "(source)..A.B.\x00\xff"},
		{&ChainNode{Node: pipe(ordinary)}, "(source)"},
	}

	stringFailures := func(render func(*ChainNode) string) int {
		count := 0
		for _, p := range profiles {
			if render(p.node) != p.want {
				count++
			}
		}
		return count
	}
	if got := stringFailures((*ChainNode).String); got != 0 {
		t.Errorf("String mismatches = %d, want zero", got)
	}
	seedBuilder := func(c *ChainNode) string {
		var sb strings.Builder
		sb.WriteByte('!')
		c.writeTo(&sb)
		return sb.String()
	}
	if got := stringFailures(seedBuilder); got != len(profiles) {
		t.Errorf("seeded builder mutant mismatches = %d, want %d", got, len(profiles))
	}

	writeFailures := func(write func(*ChainNode, *strings.Builder)) int {
		count := 0
		for _, p := range profiles {
			var sb strings.Builder
			sb.WriteString("prior\xff")
			write(p.node, &sb)
			if sb.String() != "prior\xff"+p.want {
				count++
			}
		}
		return count
	}
	if got := writeFailures((*ChainNode).writeTo); got != 0 {
		t.Errorf("writeTo mismatches = %d, want zero", got)
	}
	dropParens := func(c *ChainNode, sb *strings.Builder) {
		c.Node.writeTo(sb)
		for _, field := range c.Field {
			sb.WriteByte('.')
			sb.WriteString(field)
		}
	}
	if got := writeFailures(dropParens); got != 2 {
		t.Errorf("missing parens mutant mismatches = %d, want 2", got)
	}

	sentinel := new(int)
	checkPartial := func(write func(*ChainNode, *strings.Builder)) bool {
		seen := ""
		calls := 0
		child := chainReviewChild{render: func(sb *strings.Builder) {
			calls++
			seen = sb.String()
			sb.WriteString("partial")
			panic(sentinel)
		}}
		node := &ChainNode{Node: pipe(child), Field: []string{"later"}}
		var sb strings.Builder
		sb.WriteString("prior")
		recovered := chainReviewPanic(func() { write(node, &sb) })
		return recovered == sentinel && calls == 1 && seen == "prior(" && sb.String() == "prior(partial"
	}
	if !checkPartial((*ChainNode).writeTo) {
		t.Error("writeTo failed partial-write and call-order check")
	}
	deferClose := func(c *ChainNode, sb *strings.Builder) {
		sb.WriteByte('(')
		defer sb.WriteByte(')')
		c.Node.writeTo(sb)
	}
	if checkPartial(deferClose) {
		t.Error("partial-write check accepted deferred close mutant")
	}

	calls := 0
	child := chainReviewChild{render: func(sb *strings.Builder) {
		calls++
		panic(sentinel)
	}}
	node := &ChainNode{Node: pipe(child)}
	if got := chainReviewPanic(func() { node.writeTo(nil) }); got == nil || got == sentinel || calls != 0 {
		t.Errorf("nil builder wrote before panic: value %v, delegate calls %d", got, calls)
	}
	if got := chainReviewPanic(func() { _ = node.String() }); got != sentinel || calls != 1 {
		t.Errorf("String delegate panic = %v, calls %d", got, calls)
	}

	var sb strings.Builder
	sb.WriteString("prior")
	if got := chainReviewPanic(func() { (*ChainNode)(nil).writeTo(&sb) }); got == nil || sb.String() != "prior" {
		t.Errorf("nil receiver panic = %v, builder %q", got, sb.String())
	}
	node = &ChainNode{Node: (*PipeNode)(nil)}
	if got := chainReviewPanic(func() { node.writeTo(&sb) }); got == nil || sb.String() != "prior(" {
		t.Errorf("typed-nil pipeline panic = %v, builder %q", got, sb.String())
	}
}
