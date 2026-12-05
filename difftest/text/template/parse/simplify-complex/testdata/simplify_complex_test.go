package parse

import (
	"bufio"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"testing"
)

func TestGoLeanSimplifyComplex(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_TEMPLATE_PARSE_SIMPLIFY_COMPLEX"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	out := bufio.NewWriter(file)
	emit := func(node *NumberNode) {
		t.Helper()
		if node == nil {
			panicked := func() (panicked bool) {
				defer func() { panicked = recover() != nil }()
				node.simplifyComplex()
				return false
			}()
			if !panicked {
				t.Fatal("nil receiver returned normally")
			}
			fmt.Fprintln(out, "0 0 0 0 0 0 0 0 0@panic")
			return
		}
		old := *node
		re, im := real(old.Complex128), imag(old.Complex128)
		signed, unsigned := int64(re), uint64(re)
		flags := 0
		if old.IsInt {
			flags |= 1
		}
		if old.IsUint {
			flags |= 2
		}
		if old.IsFloat {
			flags |= 4
		}
		node.simplifyComplex()
		if node.NodeType != old.NodeType || node.Pos != old.Pos || node.tr != old.tr ||
			node.IsComplex != old.IsComplex || node.Text != old.Text ||
			math.Float64bits(real(node.Complex128)) != math.Float64bits(re) ||
			math.Float64bits(imag(node.Complex128)) != math.Float64bits(im) {
			t.Fatal("simplifyComplex changed untouched metadata or complex bits")
		}
		fmt.Fprintf(out, "1 %d %d %d %d %d %d %d %d@%t,%t,%t,%d,%d,%d\n",
			flags, old.Int64, old.Uint64, math.Float64bits(old.Float64), math.Float64bits(re),
			math.Float64bits(im), signed, unsigned, node.IsInt, node.IsUint, node.IsFloat,
			node.Int64, node.Uint64, math.Float64bits(node.Float64))
	}
	tree := new(Tree)
	makeNode := func(re, im, prior uint64, flags int, signed int64, unsigned uint64) *NumberNode {
		return &NumberNode{NodeType: NodeBool, Pos: 123, tr: tree, Text: "original",
			IsComplex: flags&8 != 0, IsInt: flags&1 != 0, IsUint: flags&2 != 0, IsFloat: flags&4 != 0,
			Int64: signed, Uint64: unsigned, Float64: math.Float64frombits(prior),
			Complex128: complex(math.Float64frombits(re), math.Float64frombits(im))}
	}
	boundaries := []uint64{
		0, 1 << 63, 1, 0x8000000000000001, math.Float64bits(-1), math.Float64bits(1.5),
		math.Float64bits(2), math.Float64bits(-0x1p63), math.Float64bits(0x1p63),
		math.Float64bits(math.Nextafter(0x1p63, 0)), math.Float64bits(math.Nextafter(0x1p64, 0)),
		math.Float64bits(0x1p64), math.Float64bits(math.Inf(-1)), math.Float64bits(math.Inf(1)),
		0x7ff0000000000001, 0xfff8000000000003,
	}
	emit(nil)
	for i, re := range boundaries {
		for j, im := range boundaries {
			emit(makeNode(re, im, 0x7ff8000000000041, (i+j)%16, -101, 202))
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for i := range 17_000 {
			re, im := random.Uint64(), random.Uint64()
			switch i % 4 {
			case 0:
				re = math.Float64bits(float64(int64(random.Uint64())))
			case 1:
				re = math.Float64bits(float64(random.Uint64()))
			case 2:
				re = boundaries[random.IntN(len(boundaries))]
			}
			if i%3 != 0 {
				im = uint64(i%2) << 63
			}
			emit(makeNode(re, im, random.Uint64(), random.IntN(16), int64(random.Uint64()), random.Uint64()))
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
}
