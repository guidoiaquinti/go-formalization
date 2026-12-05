package parse

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

type chainRenderChild struct {
	Node
	bytes  string
	panics bool
	calls  *int
}

func (c chainRenderChild) writeTo(sb *strings.Builder) {
	*c.calls++
	if c.bytes != "" {
		sb.WriteString(c.bytes)
	}
	if c.panics {
		panic("chain child sentinel")
	}
}

func observeChainWrite(node *ChainNode, builder *strings.Builder) (panicked bool) {
	defer func() { panicked = recover() != nil }()
	node.writeTo(builder)
	return false
}

func observeChainString(node *ChainNode) (text string, panicked bool) {
	defer func() { panicked = recover() != nil }()
	return node.String(), false
}

func chainRenderByteWire(text string) string {
	var result strings.Builder
	for i := range len(text) {
		if i != 0 {
			result.WriteByte(',')
		}
		fmt.Fprint(&result, text[i])
	}
	return result.String()
}

func TestGoLeanChainRender(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_TEMPLATE_PARSE_CHAIN_RENDER"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	emit := func(present, builderPresent, mode, fails int, initial, payload string, fields []string) {
		t.Helper()
		calls := 0
		term := chainRenderChild{bytes: payload, panics: fails != 0, calls: &calls}
		var child Node
		switch mode {
		case 1:
			child = term
		case 2:
			child = &PipeNode{Cmds: []*CommandNode{{Args: []Node{term}}}}
		case 3:
			child = (*PipeNode)(nil)
		}
		var node *ChainNode
		if present != 0 {
			node = &ChainNode{Node: child, Field: fields}
		}
		var builder *strings.Builder
		if builderPresent != 0 {
			builder = &strings.Builder{}
			builder.WriteString(initial)
		}
		writtenPanic := observeChainWrite(node, builder)
		expectedCalls := 0
		if present != 0 && (mode == 1 || (mode == 2 && builder != nil)) {
			expectedCalls++
		}
		if calls != expectedCalls {
			t.Fatalf("writeTo delegated %d times, want %d", calls, expectedCalls)
		}
		rendered, renderedPanic := observeChainString(node)
		if present != 0 && (mode == 1 || mode == 2) {
			expectedCalls++
		}
		if calls != expectedCalls {
			t.Fatalf("String total delegation count %d, want %d", calls, expectedCalls)
		}
		fmt.Fprintf(out, "%d %d %d %d %d %d", present, builderPresent, mode, fails, len(initial), len(payload))
		write := func(bytes string) {
			for i := range len(bytes) {
				fmt.Fprintf(out, " %d", bytes[i])
			}
		}
		write(initial)
		write(payload)
		for _, field := range fields {
			fmt.Fprintf(out, " %d", len(field))
			write(field)
		}
		fmt.Fprint(out, "@")
		if writtenPanic {
			fmt.Fprint(out, "panic:")
		} else {
			fmt.Fprint(out, "ok:")
		}
		if builder == nil {
			fmt.Fprint(out, "nil")
		} else {
			fmt.Fprint(out, chainRenderByteWire(builder.String()))
		}
		fmt.Fprint(out, "~")
		if renderedPanic {
			fmt.Fprintln(out, "panic")
		} else {
			fmt.Fprintln(out, chainRenderByteWire(rendered))
		}
	}

	for present := range 2 {
		for builder := range 2 {
			for mode := range 4 {
				for fails := range 2 {
					emit(present, builder, mode, fails, "", "", nil)
					emit(present, builder, mode, fails, "prefix\x00", "child\xff", []string{"", "a.b", "\x00\xff"})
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
			fields := make([]string, random.IntN(5))
			for i := range fields {
				fields[i] = raw()
			}
			emit(random.IntN(2), random.IntN(2), random.IntN(4), random.IntN(2), raw(), raw(), fields)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
