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

type templateTestArg struct {
	Node
	tag int
}

func (a *templateTestArg) writeTo(sb *strings.Builder) {
	sb.WriteString(string([]byte{byte(a.tag + 64), 255}))
	if a.tag == 3 {
		panic("template pipe write sentinel")
	}
}

func (a *templateTestArg) Copy() Node {
	if a.tag == 4 {
		panic("template pipe copy sentinel")
	}
	return &templateTestArg{tag: a.tag + 8}
}

func templateObserve[T any](call func() T) (value T, panicked bool) {
	defer func() { panicked = recover() != nil }()
	return call(), false
}

func templateByteWire(text string) string {
	var result strings.Builder
	for i := range len(text) {
		if i != 0 {
			result.WriteByte(',')
		}
		fmt.Fprint(&result, text[i])
	}
	return result.String()
}

func TestGoLeanTemplateNode(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_TEMPLATE_PARSE_TEMPLATE_NODE"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	emit := func(present, hasBuilder, kind, pos, line, tree, pipeMode int, initial, left, right, name string) {
		t.Helper()
		var treePointer *Tree
		if tree != 0 {
			treePointer = &Tree{leftDelim: left, rightDelim: right}
		}
		var pipe *PipeNode
		if pipeMode != 0 {
			pipe = &PipeNode{}
			if pipeMode != 1 {
				pipe.Cmds = []*CommandNode{{Args: []Node{&templateTestArg{tag: pipeMode}}}}
			}
		}
		var node *TemplateNode
		if present != 0 {
			node = &TemplateNode{NodeType: NodeType(kind), Pos: Pos(pos), Line: line, tr: treePointer, Name: name, Pipe: pipe}
		}
		var builder *strings.Builder
		if hasBuilder != 0 {
			builder = new(strings.Builder)
			builder.WriteString(initial)
		}
		_, writePanic := templateObserve(func() struct{} {
			node.writeTo(builder)
			return struct{}{}
		})
		text, stringPanic := templateObserve(node.String)
		foundTree, treePanic := templateObserve(node.tree)
		copy, copyPanic := templateObserve(node.Copy)

		fmt.Fprintf(out, "%d %d %d %d %d %d %d %d %d %d", present, hasBuilder, kind, pos, line, tree,
			pipeMode, len(initial), len(left), len(right))
		for _, raw := range []string{initial, left, right, name} {
			for i := range len(raw) {
				fmt.Fprintf(out, " %d", raw[i])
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
			fmt.Fprint(out, templateByteWire(builder.String()))
		}
		if stringPanic {
			fmt.Fprint(out, "~panic")
		} else {
			fmt.Fprint(out, "~", templateByteWire(text))
		}
		if treePanic {
			fmt.Fprint(out, "~panic")
		} else {
			if foundTree != treePointer {
				t.Fatal("tree returned a different pointer")
			}
			fmt.Fprintf(out, "~%d", tree)
		}
		if copyPanic {
			fmt.Fprintln(out, "~panic")
			return
		}
		fresh := copy.(*TemplateNode)
		if fresh.tr != treePointer {
			t.Fatal("copy changed the template's tree pointer")
		}
		pipeTag := 0
		if fresh.Pipe != nil {
			if fresh.Pipe == pipe || fresh.Pipe.Decl == nil {
				t.Fatal("copy did not retain an independently copied pipe")
			}
			pipeTag = 9
			if len(fresh.Pipe.Cmds) != 0 {
				copyArg := fresh.Pipe.Cmds[0].Args[0]
				if fresh.Pipe.Cmds[0] == pipe.Cmds[0] || copyArg == pipe.Cmds[0].Args[0] {
					t.Fatal("copy did not retain independently copied pipe children")
				}
				pipeTag = copyArg.(*templateTestArg).tag
			}
		}
		fmt.Fprintf(out, "~%d,%d,%d,%d,%d,%t:%s\n", fresh.NodeType, fresh.Pos, fresh.Line, tree, pipeTag,
			fresh != node, templateByteWire(fresh.Name))
	}
	for present := range 2 {
		for builder := range 2 {
			for tree := range 3 {
				for pipe := range 5 {
					emit(present, builder, -1, math.MinInt, math.MaxInt, tree, pipe,
						"pre\x00", "{{", "}}", "name\"\n\xff")
					emit(present, builder, int(NodeTemplate), 0, -1, tree, pipe, "", "", "", "")
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		raw := func() string {
			data := make([]byte, random.IntN(21))
			for i := range data {
				data[i] = byte(random.Uint32())
			}
			return string(data)
		}
		for range 17_000 {
			emit(random.IntN(2), random.IntN(2), int(random.Uint64()), int(random.Uint64()), int(random.Uint64()),
				random.IntN(3), random.IntN(5), raw(), raw(), raw(), raw())
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
