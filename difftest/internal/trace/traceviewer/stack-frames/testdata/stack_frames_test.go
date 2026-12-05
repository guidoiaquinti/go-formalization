package traceviewer

import (
	"encoding/json"
	"fmt"
	"internal/trace"
	"internal/trace/traceviewer/format"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanStackFrames(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_TRACEVIEWER_STACK_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Next   int
		Stacks [3][]struct {
			PC    uint64
			Label int
			Line  uint64
		}
		Want string
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for i, tc := range cases {
		frames := map[string]format.Frame{"-1": {Parent: -2}}
		var events []string
		e := Emitter{frameSeq: tc.Next, frameTree: frameNode{children: make(map[uint64]frameNode)}}
		e.c.ConsumeViewerFrame = func(key string, f format.Frame) {
			if _, present := frames[key]; present {
				t.Fatalf("case %d repeated frame key %q", i, key)
			}
			events = append(events, fmt.Sprintf("%s:%d:%s", key, f.Parent, f.Name))
			frames[key] = f
		}
		var ids [3]int
		for j, stack := range tc.Stacks {
			input := make([]trace.StackFrame, len(stack))
			for k, f := range stack {
				input[k] = trace.StackFrame{PC: f.PC, Func: fmt.Sprintf("fn%d", f.Label), Line: f.Line}
			}
			if j == 1 {
				ids[j] = e.buildBranch(e.frameTree, input)
			} else {
				ids[j] = e.Stack(input)
			}
		}
		walk := func(id int) string {
			var chain []string
			WalkStackFrames(frames, id, func(i int) { chain = append(chain, strconv.Itoa(i)) })
			return strings.Join(chain, ",")
		}
		got := fmt.Sprintf("%d %d %d %d|%s|%s;%s;%s;%s;%s", ids[0], ids[1], ids[2], e.frameSeq,
			strings.Join(events, ";"), walk(ids[0]), walk(ids[1]), walk(ids[2]), walk(-1), walk(0))
		if got != tc.Want {
			t.Fatalf("case %d: got %q; want %q", i, got, tc.Want)
		}
	}
}
