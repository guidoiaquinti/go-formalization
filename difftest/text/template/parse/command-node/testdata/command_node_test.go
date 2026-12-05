package parse

import (
	"bufio"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

type commandTestArg struct {
	Node
	tag int
}

func (a *commandTestArg) writeTo(sb *strings.Builder) {
	if a.tag == 6 {
		return
	}
	sb.WriteString(string([]byte{byte(a.tag + 64), 255}))
	if a.tag == 2 {
		panic("argument write sentinel")
	}
}

func (a *commandTestArg) Copy() Node {
	switch a.tag {
	case 3:
		panic("argument copy sentinel")
	case 7:
		return nil
	default:
		return &commandTestArg{tag: a.tag + 8}
	}
}

func makeCommandTestArg(tag int) Node {
	switch tag {
	case 0:
		return nil
	case 4:
		return (*PipeNode)(nil)
	case 5:
		return &PipeNode{Cmds: []*CommandNode{{Args: []Node{&commandTestArg{tag: tag}}}}}
	default:
		return &commandTestArg{tag: tag}
	}
}

func commandTestArgTag(arg Node) int {
	switch arg := arg.(type) {
	case nil:
		return 0
	case *PipeNode:
		if arg == nil {
			return 4
		}
		return arg.Cmds[0].Args[0].(*commandTestArg).tag
	default:
		return arg.(*commandTestArg).tag
	}
}

func commandObserve[T any](call func() T) (value T, panicked bool) {
	defer func() { panicked = recover() != nil }()
	return call(), false
}

func commandByteWire(text string) string {
	var result strings.Builder
	for i := range len(text) {
		if i != 0 {
			result.WriteByte(',')
		}
		fmt.Fprint(&result, text[i])
	}
	return result.String()
}

func TestGoLeanCommandNode(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_TEMPLATE_PARSE_COMMAND_NODE"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	trees := []*Tree{nil, {Name: "first"}, {Name: "second"}}
	treeID := map[*Tree]int{nil: 0, trees[1]: 1, trees[2]: 2}
	emit := func(present, hasBuilder, kind, pos, tree, added int, initial string, tags []int) {
		t.Helper()
		var args []Node
		if tags != nil {
			args = make([]Node, 0, len(tags)+1)
			for _, tag := range tags {
				args = append(args, makeCommandTestArg(tag))
			}
		}
		var node *CommandNode
		if present != 0 {
			node = &CommandNode{NodeType: NodeType(kind), Pos: Pos(pos), tr: trees[tree], Args: args}
		}
		var builder *strings.Builder
		if hasBuilder != 0 {
			builder = &strings.Builder{}
			builder.WriteString(initial)
		}
		_, writePanic := commandObserve(func() struct{} {
			node.writeTo(builder)
			return struct{}{}
		})
		text, stringPanic := commandObserve(node.String)
		foundTree, treePanic := commandObserve(node.tree)
		copy, copyPanic := commandObserve(node.Copy)

		var slice int
		if tags != nil {
			slice = 1
		}
		fmt.Fprintf(out, "%d %d %d %d %d %d %d %d", present, hasBuilder, kind, pos, tree, slice, added, len(initial))
		for i := range len(initial) {
			fmt.Fprintf(out, " %d", initial[i])
		}
		for _, tag := range tags {
			fmt.Fprintf(out, " %d", tag)
		}
		if writePanic {
			fmt.Fprint(out, "@panic:")
		} else {
			fmt.Fprint(out, "@ok:")
		}
		if builder == nil {
			fmt.Fprint(out, "nil")
		} else {
			fmt.Fprint(out, commandByteWire(builder.String()))
		}
		if stringPanic {
			fmt.Fprint(out, "~panic")
		} else {
			fmt.Fprint(out, "~", commandByteWire(text))
		}
		if treePanic {
			fmt.Fprint(out, "~panic")
		} else {
			if foundTree != trees[tree] {
				t.Fatal("tree returned a different pointer")
			}
			fmt.Fprintf(out, "~%d", tree)
		}
		writeNode := func(result *CommandNode) {
			id, known := treeID[result.tr]
			if !known {
				t.Fatal("operation provided an unexpected tree pointer")
			}
			fmt.Fprintf(out, "~%d,%d,%d,%t,%t:", result.NodeType, result.Pos, id, result == node, result.Args != nil)
			for i, arg := range result.Args {
				if i != 0 {
					fmt.Fprint(out, ",")
				}
				fmt.Fprint(out, commandTestArgTag(arg))
			}
		}
		if copyPanic {
			fmt.Fprint(out, "~panic")
		} else if typed := copy.(*CommandNode); typed == nil {
			fmt.Fprint(out, "~typed-nil")
		} else {
			writeNode(typed)
		}
		appended := makeCommandTestArg(added)
		_, appendPanic := commandObserve(func() struct{} {
			node.append(appended)
			return struct{}{}
		})
		if appendPanic {
			fmt.Fprint(out, "~panic")
		} else {
			if node.Args[len(args)] != appended {
				t.Fatal("append changed the supplied argument identity")
			}
			for i, arg := range args {
				if node.Args[i] != arg {
					t.Fatal("append changed a preceding argument identity")
				}
			}
			writeNode(node)
		}
		fmt.Fprintln(out)
	}

	fixed := [][]int{nil, {}, {6}, {0}, {4}, {5}, {5, 1}, {1, 2, 1}, {6, 3, 5}, {7, 4}}
	for present := range 2 {
		for builder := range 2 {
			for tree := range trees {
				for i, args := range fixed {
					emit(present, builder, -1, math.MaxInt, tree, i%8, "pre\x00", args)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			var args []int
			if random.IntN(3) != 0 {
				args = make([]int, random.IntN(7))
				for i := range args {
					args[i] = random.IntN(8)
				}
			}
			initial := make([]byte, random.IntN(13))
			for i := range initial {
				initial[i] = byte(random.Uint32())
			}
			emit(random.IntN(2), random.IntN(2), int(random.Uint64()), int(random.Uint64()),
				random.IntN(len(trees)), random.IntN(8), string(initial), args)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
