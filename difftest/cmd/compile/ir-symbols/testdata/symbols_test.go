package ir

import (
	"bufio"
	"cmd/compile/internal/types"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestGoLeanIRSymbols(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_COMPILER_IR_SYMBOLS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	symbols := []*types.Sym{nil, {Name: "same"}, {Name: "same"}, {Name: "other"}}
	tokens := map[*types.Sym]int{nil: 0, symbols[1]: 1, symbols[2]: 2, symbols[3]: 3}
	for row := 0; ; row++ {
		var c struct {
			IDs  [8]int
			Want string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && row != 0 {
				t.Logf("%d pinned IR symbol rows", row)
				return
			}
			t.Fatal(err)
		}
		id := func(i int) *types.Sym { return symbols[c.IDs[i]] }
		token := func(s *types.Sym) int {
			v, ok := tokens[s]
			if !ok {
				t.Fatal("invalid symbol identity")
			}
			return v
		}
		branch, label, ident := &BranchStmt{Label: id(0)}, &LabelStmt{Label: id(1)}, &Ident{sym: id(2)}
		name := &Name{sym: id(3), Offset_: -17, Class: PAUTO}
		funcOwn, funcAlias := &Func{Nname: &Name{sym: id(5)}}, &Func{Nname: name}
		field := &types.Field{Sym: id(7)}
		selector, key := &SelectorExpr{Sel: id(6), Selection: field}, &StructKeyExpr{Field: field}
		before := token(name.Sym())
		name.SetSym(id(4))
		got := fmt.Sprintf("%d|%d|%d|%d|%d:%d:%d|%d:%d|%d|%d", token(branch.Sym()), token(label.Sym()), token(ident.Sym()),
			before, token(name.Sym()), name.Offset_, name.Class, token(funcOwn.Sym()), token(funcAlias.Sym()), token(selector.Sym()), token(key.Sym()))
		if got != c.Want {
			t.Fatalf("row %d %+v: Go %q expected %q", row, c, got, c.Want)
		}
	}
}
