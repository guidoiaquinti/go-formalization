package syntax

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

type goLeanCompileNode struct {
	Op            uint8
	Flags         uint16
	Min, Max, Cap int
	Runes         []rune
	Children      []int
}

type goLeanCompileFixture struct {
	Nodes        []goLeanCompileNode
	Root, Budget int
	Flags        uint16
	Fold         rune
	Runes        []rune
	Want         string
}

func goLeanProgramWire(p *Prog) string {
	var wire strings.Builder
	fmt.Fprintf(&wire, "%d,%d:", p.Start, p.NumCap)
	for j, i := range p.Inst {
		if j != 0 {
			wire.WriteByte(';')
		}
		fmt.Fprintf(&wire, "%d,%d,%d:", i.Op, i.Out, i.Arg)
		for k, r := range i.Rune {
			if k != 0 {
				wire.WriteByte(',')
			}
			fmt.Fprint(&wire, r)
		}
	}
	return wire.String()
}

func goLeanTreeFragmentWire(p *Prog, f frag) string {
	return fmt.Sprintf("%d,%d,%d,%t:%s", f.i, f.out.head, f.out.tail, f.nullable, goLeanProgramWire(p))
}

func goLeanCompilerCatch(call func() string) (result string) {
	defer func() {
		if p := recover(); p != nil {
			if p != "regexp: unhandled case in compile" {
				panic(p)
			}
			result = fmt.Sprintf("panic:%s", p)
		}
	}()
	return call()
}

func TestGoLeanCompileTree(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_REGEXP_COMPILE_TREE"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for n := 0; ; n++ {
		var row goLeanCompileFixture
		if err := decoder.Decode(&row); err != nil {
			if err != io.EOF || n == 0 {
				t.Fatalf("row %d: %v", n, err)
			}
			break
		}
		nodes := make([]Regexp, len(row.Nodes))
		for i, fixture := range row.Nodes {
			node := Regexp{Op: Op(fixture.Op), Flags: Flags(fixture.Flags), Min: fixture.Min,
				Max: fixture.Max, Cap: fixture.Cap, Rune: fixture.Runes}
			for _, child := range fixture.Children {
				node.Sub = append(node.Sub, &nodes[child])
			}
			nodes[i] = node
		}
		root := &nodes[row.Root]
		var c compiler
		c.init()
		runeFrag := c.rune(row.Runes, Flags(row.Flags))
		got := strings.Join([]string{strconv.FormatInt(int64(minFoldRune(row.Fold)), 10),
			strconv.FormatBool(repeatIsValid(root, row.Budget)), goLeanTreeFragmentWire(c.p, runeFrag),
			goLeanCompilerCatch(func() string {
				var c compiler
				c.init()
				f := c.compile(root)
				return goLeanTreeFragmentWire(c.p, f)
			}),
			goLeanCompilerCatch(func() string {
				p, err := Compile(root)
				if err != nil {
					t.Fatalf("row %d: unexpected error %v", n, err)
				}
				return goLeanProgramWire(p)
			}),
		}, "|")
		if got != row.Want {
			t.Fatalf("row %d %+v: Go %q", n, row, got)
		}
	}
}
