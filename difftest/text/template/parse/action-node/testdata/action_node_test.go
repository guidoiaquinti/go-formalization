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

type actionTestChild struct {
	Node
	payload               string
	writeFails, copyFails bool
	writes, copies        *int
}

func (c *actionTestChild) writeTo(sb *strings.Builder) {
	(*c.writes)++
	sb.WriteString(c.payload)
	if c.writeFails {
		panic("write delegate sentinel")
	}
}

func (c *actionTestChild) Copy() Node {
	(*c.copies)++
	if c.copyFails {
		panic("copy delegate sentinel")
	}
	clone := *c
	return &clone
}

func actionObserve[T any](call func() T) (value T, panicked bool) {
	defer func() { panicked = recover() != nil }()
	return call(), false
}

func actionByteWire(text string) string {
	var result strings.Builder
	for i := range len(text) {
		if i != 0 {
			result.WriteByte(',')
		}
		fmt.Fprint(&result, text[i])
	}
	return result.String()
}

func TestGoLeanActionNode(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_TEMPLATE_PARSE_ACTION_NODE"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	emit := func(present, hasTree, hasPipe, hasBuilder, writeFails, copyFails, tag, pos, line int,
		initial, left, right, payload string) {
		t.Helper()
		writes, copies := 0, 0
		child := &actionTestChild{payload: payload, writeFails: writeFails != 0,
			copyFails: copyFails != 0, writes: &writes, copies: &copies}
		var tree *Tree
		if hasTree != 0 {
			tree = &Tree{leftDelim: left, rightDelim: right}
		}
		var pipe *PipeNode
		if hasPipe != 0 {
			pipe = &PipeNode{Cmds: []*CommandNode{{Args: []Node{child}}}}
		}
		var action *ActionNode
		if present != 0 {
			action = &ActionNode{NodeType: NodeType(tag), Pos: Pos(pos), Line: line, tr: tree, Pipe: pipe}
		}
		var builder *strings.Builder
		if hasBuilder != 0 {
			builder = &strings.Builder{}
			builder.WriteString(initial)
		}
		_, writePanic := actionObserve(func() struct{} {
			action.writeTo(builder)
			return struct{}{}
		})
		text, stringPanic := actionObserve(action.String)
		foundTree, treePanic := actionObserve(action.tree)
		copy, copyPanic := actionObserve(action.Copy)
		wantWrites, wantCopies := 0, 0
		if action != nil && pipe != nil {
			wantCopies++
			if tree != nil {
				wantWrites++
				if builder != nil {
					wantWrites++
				}
			}
		}
		if writes != wantWrites || copies != wantCopies {
			t.Fatalf("delegate calls write=%d copy=%d, want write=%d copy=%d", writes, copies, wantWrites, wantCopies)
		}

		fmt.Fprintf(out, "%d %d %d %d %d %d %d %d %d %d %d %d", present, hasTree, hasPipe, hasBuilder,
			writeFails, copyFails, tag, pos, line, len(initial), len(left), len(right))
		for _, raw := range []string{initial, left, right, payload} {
			for i := range len(raw) {
				fmt.Fprintf(out, " %d", raw[i])
			}
		}
		fmt.Fprint(out, "@")
		if writePanic {
			fmt.Fprint(out, "panic:")
		} else {
			fmt.Fprint(out, "ok:")
		}
		if builder == nil {
			fmt.Fprint(out, "nil")
		} else {
			fmt.Fprint(out, actionByteWire(builder.String()))
		}
		if stringPanic {
			fmt.Fprint(out, "~panic")
		} else {
			fmt.Fprint(out, "~", actionByteWire(text))
		}
		if treePanic {
			fmt.Fprint(out, "~panic")
		} else {
			if foundTree != tree {
				t.Fatal("tree returned a different pointer")
			}
			fmt.Fprintf(out, "~%d", hasTree)
		}
		if copyPanic {
			fmt.Fprintln(out, "~panic")
			return
		}
		fresh := copy.(*ActionNode)
		if fresh.tr != tree {
			t.Fatal("copy changed the action's tree pointer")
		}
		pipeResult := 0
		if fresh.Pipe != nil {
			if fresh.Pipe == pipe || fresh.Pipe.Cmds[0].Args[0] == child {
				t.Fatal("copy did not retain the independently copied pipe")
			}
			if fresh.Pipe.Cmds[0].Args[0].(*actionTestChild).payload != payload {
				t.Fatal("copy lost the delegated child's bytes")
			}
			pipeResult = 2
		}
		fmt.Fprintf(out, "~%d,%d,%d,%d,%d,%t\n", fresh.NodeType, fresh.Pos, fresh.Line, hasTree, pipeResult, fresh != action)
	}

	for present := range 2 {
		for tree := range 2 {
			for pipe := range 2 {
				for builder := range 2 {
					for writeFails := range 2 {
						for copyFails := range 2 {
							emit(present, tree, pipe, builder, writeFails, copyFails, -1, math.MinInt, math.MaxInt,
								"prefix\x00", "<\xff", "\x00>", "payload")
							emit(present, tree, pipe, builder, writeFails, copyFails, 1, 0, 0, "", "", "", "")
						}
					}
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
			emit(random.IntN(2), random.IntN(2), random.IntN(2), random.IntN(2), random.IntN(2), random.IntN(2),
				int(random.Uint64()), int(random.Uint64()), int(random.Uint64()), raw(), raw(), raw(), raw())
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
