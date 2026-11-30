package syntax

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"testing"
)

type primitiveFixture struct {
	Start, NumCap                                         int
	Opcode                                                uint8
	Arg, LeftHead, LeftTail, RightHead, RightTail, Target uint32
	Body                                                  []Inst
	Want                                                  string
}

func TestGoLeanCompilerPrimitives(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_REGEXP_COMPILER_PRIMITIVES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	link := func(list patchList) string { return fmt.Sprintf("%d,%d", list.head, list.tail) }
	fragWire := func(f frag) string { return fmt.Sprintf("%d,%s,%t", f.i, link(f.out), f.nullable) }
	program := func(p *Prog) string {
		var b strings.Builder
		fmt.Fprintf(&b, "%d,%d:", p.Start, p.NumCap)
		for j, i := range p.Inst {
			if j != 0 {
				b.WriteByte(';')
			}
			fmt.Fprintf(&b, "%d,%d,%d", int(i.Op), i.Out, i.Arg)
		}
		return b.String()
	}
	caught := func(call func()) (status string) {
		defer func() {
			if failure := recover(); failure != nil {
				if !strings.Contains(fmt.Sprint(failure), "index out of range") {
					panic(failure)
				}
				status = "bounds"
			}
		}()
		call()
		return ""
	}
	decoder := gob.NewDecoder(file)
	rows := 0
	for {
		var row primitiveFixture
		if err := decoder.Decode(&row); err != nil {
			if err == io.EOF {
				break
			}
			t.Fatal(err)
		}
		rows++
		newCompiler := func() compiler {
			return compiler{p: &Prog{Inst: slices.Clone(row.Body), Start: row.Start, NumCap: row.NumCap}}
		}
		c := newCompiler()
		old := c.p
		c.init()
		if c.p == old || old.Start != row.Start || old.NumCap != row.NumCap || !slices.EqualFunc(old.Inst, row.Body, func(a, b Inst) bool {
			return a.Op == b.Op && a.Arg == b.Arg && a.Out == b.Out && slices.Equal(a.Rune, b.Rune)
		}) {
			t.Fatal("init did not allocate fresh program storage")
		}
		fields := []string{link(makePatchList(row.Target)), program(c.p), fragWire(new(compiler).fail())}
		for _, operation := range []func(*compiler) frag{
			func(c *compiler) frag { return c.inst(InstOp(row.Opcode)) }, (*compiler).nop,
			func(c *compiler) frag { return c.cap(row.Arg) },
		} {
			c := newCompiler()
			output := operation(&c)
			fields = append(fields, ":"+fragWire(output)+":"+program(c.p))
		}
		left, right := patchList{row.LeftHead, row.LeftTail}, patchList{row.RightHead, row.RightTail}
		c = newCompiler()
		state := caught(func() { left.patch(c.p, row.Target) })
		fields = append(fields, state+"::"+program(c.p))
		c = newCompiler()
		var joined patchList
		state = caught(func() { joined = left.append(c.p, right) })
		fields = append(fields, state+":"+link(joined)+":"+program(c.p))
		if got := strings.Join(fields, "|"); got != row.Want {
			t.Fatalf("row %d %+v: Go %q", rows, row, got)
		}
	}
	if rows == 0 {
		t.Fatal("no compiler primitive fixtures")
	}
	t.Logf("compared %d compiler primitive fixtures", rows)
}
