package parse

import (
	"bufio"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"
)

type pipeTestArg struct {
	Node
	tag int
}

func (a *pipeTestArg) writeTo(sb *strings.Builder) {
	if a.tag == 5 {
		return
	}
	sb.WriteString(string([]byte{byte(a.tag + 64), 255}))
	if a.tag == 3 {
		panic("command write sentinel")
	}
}

func (a *pipeTestArg) Copy() Node {
	if a.tag == 4 {
		panic("command copy sentinel")
	}
	return &pipeTestArg{tag: a.tag + 8}
}

func makePipeTestCommand(tag int) *CommandNode {
	switch tag {
	case 0:
		return nil
	case 1:
		return &CommandNode{}
	default:
		return &CommandNode{Args: []Node{&pipeTestArg{tag: tag}}}
	}
}

func makePipeTestDecl(tag int) *VariableNode {
	switch tag {
	case 0:
		return nil
	case 1:
		return &VariableNode{}
	case 2:
		return &VariableNode{Ident: []string{"$x", "f"}}
	default:
		return &VariableNode{Ident: []string{"$y"}}
	}
}

func pipeNodeObserve[T any](call func() T) (value T, panicked bool) {
	defer func() { panicked = recover() != nil }()
	return call(), false
}

func pipeNodeByteWire(text string) string {
	var result strings.Builder
	for i := range len(text) {
		if i != 0 {
			result.WriteByte(',')
		}
		fmt.Fprint(&result, text[i])
	}
	return result.String()
}

func pipeBit(value bool) int {
	if value {
		return 1
	}
	return 0
}

func TestGoLeanPipeNode(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_TEMPLATE_PARSE_PIPE_NODE"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	trees := []*Tree{nil, {Name: "first"}, {Name: "second"}}
	treeID := map[*Tree]int{nil: 0, trees[1]: 1, trees[2]: 2}
	emit := func(present, hasBuilder, kind, pos, line, tree, assign, added int, initial string, declTags, cmdTags []int) {
		t.Helper()
		var decl []*VariableNode
		if declTags != nil {
			decl = make([]*VariableNode, 0, len(declTags))
			for _, tag := range declTags {
				decl = append(decl, makePipeTestDecl(tag))
			}
		}
		var commands []*CommandNode
		if cmdTags != nil {
			commands = make([]*CommandNode, 0, len(cmdTags)+1)
			for _, tag := range cmdTags {
				commands = append(commands, makePipeTestCommand(tag))
			}
		}
		var node *PipeNode
		if present != 0 {
			node = &PipeNode{NodeType: NodeType(kind), Pos: Pos(pos), Line: line, IsAssign: assign != 0, tr: trees[tree], Decl: decl, Cmds: commands}
		}
		var builder *strings.Builder
		if hasBuilder != 0 {
			builder = &strings.Builder{}
			builder.WriteString(initial)
		}
		_, writePanic := pipeNodeObserve(func() struct{} {
			node.writeTo(builder)
			return struct{}{}
		})
		text, stringPanic := pipeNodeObserve(node.String)
		foundTree, treePanic := pipeNodeObserve(node.tree)
		copy, copyPanic := pipeNodeObserve(node.Copy)
		copyPipe, copyPipePanic := pipeNodeObserve(node.CopyPipe)

		fmt.Fprintf(out, "%d %d %d %d %d %d %d %d %d %d %d %d", present, hasBuilder, kind, pos, line, tree,
			assign, pipeBit(declTags != nil), pipeBit(cmdTags != nil), added, len(initial), len(declTags))
		for i := range len(initial) {
			fmt.Fprintf(out, " %d", initial[i])
		}
		for _, tags := range [][]int{declTags, cmdTags} {
			for _, tag := range tags {
				fmt.Fprintf(out, " %d", tag)
			}
		}
		if writePanic {
			fmt.Fprint(out, "@panic:")
		} else {
			fmt.Fprint(out, "@ok:")
		}
		if builder == nil {
			fmt.Fprint(out, "nil")
		} else {
			fmt.Fprint(out, pipeNodeByteWire(builder.String()))
		}
		if stringPanic {
			fmt.Fprint(out, "~panic")
		} else {
			fmt.Fprint(out, "~", pipeNodeByteWire(text))
		}
		if treePanic {
			fmt.Fprint(out, "~panic")
		} else {
			if foundTree != trees[tree] {
				t.Fatal("tree returned a different pointer")
			}
			fmt.Fprintf(out, "~%d", tree)
		}
		writeNode := func(result *PipeNode) {
			t.Helper()
			id, known := treeID[result.tr]
			if !known {
				t.Fatal("operation provided an unexpected tree pointer")
			}
			fmt.Fprintf(out, "~%d,%d,%d,%d,%t,%t,%t,%t:", result.NodeType, result.Pos, result.Line,
				id, result.IsAssign, result == node, result.Decl != nil, result.Cmds != nil)
			for i, child := range result.Decl {
				if i != 0 {
					fmt.Fprint(out, ",")
				}
				var tag int
				switch {
				case child == nil:
					tag = 0
				case len(child.Ident) == 0:
					tag = 1
				case slices.Equal(child.Ident, []string{"$x", "f"}):
					tag = 2
				case slices.Equal(child.Ident, []string{"$y"}):
					tag = 3
				default:
					t.Fatalf("unexpected declaration identifiers %q", child.Ident)
				}
				if result != node {
					if child == nil || i >= len(decl) || child == decl[i] {
						t.Fatal("copy did not create an independent declaration")
					}
					tag += 8
				}
				fmt.Fprint(out, tag)
			}
			fmt.Fprint(out, ":")
			for i, child := range result.Cmds {
				if i != 0 {
					fmt.Fprint(out, ",")
				}
				var tag int
				if child != nil {
					tag = 1
					if len(child.Args) != 0 {
						tag = child.Args[0].(*pipeTestArg).tag
					}
					if result != node && (i >= len(commands) || child == commands[i]) {
						t.Fatal("copy did not create an independent command")
					}
				}
				fmt.Fprint(out, tag)
			}
		}
		if copyPanic {
			fmt.Fprint(out, "~panic")
		} else if typed := copy.(*PipeNode); typed == nil {
			fmt.Fprint(out, "~typed-nil")
		} else {
			writeNode(typed)
		}
		if copyPipePanic {
			fmt.Fprint(out, "~panic")
		} else if copyPipe == nil {
			fmt.Fprint(out, "~nil")
		} else {
			writeNode(copyPipe)
		}
		appended := makePipeTestCommand(added)
		_, appendPanic := pipeNodeObserve(func() struct{} {
			node.append(appended)
			return struct{}{}
		})
		if appendPanic {
			fmt.Fprint(out, "~panic")
		} else {
			if node.Cmds[len(commands)] != appended || !slices.Equal(node.Cmds[:len(commands)], commands) ||
				!slices.Equal(node.Decl, decl) {
				t.Fatal("append changed a supplied command/declaration identity")
			}
			writeNode(node)
		}
		fmt.Fprintln(out)
	}

	fixed := []struct{ decls, commands []int }{
		{nil, nil}, {[]int{}, []int{}}, {[]int{1}, []int{1}}, {[]int{0}, []int{2}},
		{[]int{2, 3}, []int{2, 1}}, {[]int{2}, []int{3}},
		{[]int{3}, []int{4}}, {nil, []int{0, 5}},
	}
	for present := range 2 {
		for builder := range 2 {
			for tree := range trees {
				for assign := range 2 {
					for i, c := range fixed {
						emit(present, builder, -1, math.MaxInt, math.MinInt, tree, assign, i%6, "pre\x00", c.decls, c.commands)
					}
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		tags := func(max int) []int {
			if random.IntN(3) == 0 {
				return nil
			}
			result := make([]int, random.IntN(6))
			for i := range result {
				result[i] = random.IntN(max)
			}
			return result
		}
		for range 17_000 {
			initial := make([]byte, random.IntN(13))
			for i := range initial {
				initial[i] = byte(random.Uint32())
			}
			emit(random.IntN(2), random.IntN(2), int(random.Uint64()), int(random.Uint64()), int(random.Uint64()),
				random.IntN(len(trees)), random.IntN(2), random.IntN(6), string(initial), tags(4), tags(6))
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
