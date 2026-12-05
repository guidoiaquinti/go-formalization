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

func numberCopyObserve[T any](call func() T) (value T, panicked bool) {
	defer func() { panicked = recover() != nil }()
	return call(), false
}

func numberCopyWire(text string) string {
	var result strings.Builder
	for i := range len(text) {
		if i != 0 {
			result.WriteByte(',')
		}
		fmt.Fprint(&result, text[i])
	}
	return result.String()
}

func TestGoLeanNumberCopy(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_TEMPLATE_PARSE_NUMBER_COPY"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	trees := []*Tree{nil, {Name: "first"}, {Name: "second"}}
	emit := func(present, kind, pos, tree, flags int, signed int64, unsigned, float, realBits, imagBits uint64, text string) {
		t.Helper()
		var node *NumberNode
		if present != 0 {
			node = &NumberNode{NodeType: NodeType(kind), Pos: Pos(pos), tr: trees[tree],
				IsInt: flags&1 != 0, IsUint: flags&2 != 0, IsFloat: flags&4 != 0, IsComplex: flags&8 != 0,
				Int64: signed, Uint64: unsigned, Float64: math.Float64frombits(float),
				Complex128: complex(math.Float64frombits(realBits), math.Float64frombits(imagBits)), Text: text}
		}
		foundTree, treePanic := numberCopyObserve(node.tree)
		copy, copyPanic := numberCopyObserve(node.Copy)

		fmt.Fprintf(out, "%d %d %d %d %d %d %d %d %d %d", present, kind, pos, tree, flags,
			signed, unsigned, float, realBits, imagBits)
		for i := range len(text) {
			fmt.Fprintf(out, " %d", text[i])
		}
		if treePanic {
			fmt.Fprint(out, "@panic")
		} else {
			if foundTree != trees[tree] {
				t.Fatal("tree returned a different pointer")
			}
			fmt.Fprintf(out, "@%d", tree)
		}
		if copyPanic {
			fmt.Fprintln(out, "~panic")
			return
		}
		fresh := copy.(*NumberNode)
		if fresh.tr != trees[tree] {
			t.Fatal("copy changed the number's tree pointer")
		}
		fmt.Fprintf(out, "~%d,%d,%d,%t,%t,%t,%t,%d,%d,%d,%d,%d,%t:%s\n",
			fresh.NodeType, fresh.Pos, tree, fresh.IsInt, fresh.IsUint, fresh.IsFloat, fresh.IsComplex,
			fresh.Int64, fresh.Uint64, math.Float64bits(fresh.Float64),
			math.Float64bits(real(fresh.Complex128)), math.Float64bits(imag(fresh.Complex128)),
			fresh != node, numberCopyWire(fresh.Text))
		fresh.Pos = Pos(pos ^ 1)
		fresh.Text = "changed:" + text
		fresh.IsComplex = !fresh.IsComplex
		if node.Pos != Pos(pos) || node.Text != text || node.IsComplex != (flags&8 != 0) {
			t.Fatal("changing copied fields modified the source")
		}
	}

	fixtures := []struct {
		kind, pos                   int
		signed                      int64
		unsigned, float, real, imag uint64
		text                        string
	}{
		{-1, math.MinInt, math.MinInt64, math.MaxUint64, 0x8000000000000000, 0x7ff0000000000000, 0xfff0000000000000, "-0"},
		{int(NodeNumber), math.MaxInt, math.MaxInt64, 0, 0x7ff8000000000017, 0xfff8000000000009, 0x7ff0000000000001, "\x00\xff"},
		{int(NodeBool), 0, 0, 1, 1, 0x8000000000000001, 0, ""},
		{0, -1, -3, 5, 0x3ff0000000000000, 0x4000000000000000, 0xc008000000000000, "0x1_ff"},
	}
	for present := range 2 {
		for tree := range trees {
			for flags := range 16 {
				for _, c := range fixtures {
					emit(present, c.kind, c.pos, tree, flags, c.signed, c.unsigned, c.float, c.real, c.imag, c.text)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			text := make([]byte, random.IntN(21))
			for i := range text {
				text[i] = byte(random.Uint32())
			}
			emit(random.IntN(2), int(random.Uint64()), int(random.Uint64()), random.IntN(len(trees)), random.IntN(16),
				int64(random.Uint64()), random.Uint64(), random.Uint64(), random.Uint64(), random.Uint64(), string(text))
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
