package doc

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"math"
	"math/rand/v2"
	"os"
	"strconv"
	"testing"
)

func TestGoLeanUpdateBasicLitPos(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_DOC_UPDATE_BASIC_LIT_POS_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	run := func(lit *ast.BasicLit, position token.Pos) {
		if lit == nil {
			fmt.Fprintf(w, "%d 0 0 0 %d 0", strconv.IntSize, position)
		} else {
			fmt.Fprintf(w, "%d 1 %d %d %d %d", strconv.IntSize, lit.ValuePos, lit.ValueEnd, position, lit.Kind)
			for i := range len(lit.Value) {
				fmt.Fprintf(w, " %d", lit.Value[i])
			}
		}
		var original ast.BasicLit
		if lit != nil {
			original = *lit
		}
		failed := func() (failed bool) {
			defer func() { failed = recover() != nil }()
			updateBasicLitPos(lit, position)
			return
		}()
		if failed != (lit == nil) {
			t.Fatalf("panic=%v, expected %v", failed, lit == nil)
		}
		if failed {
			fmt.Fprintln(w, "~panic")
			return
		}
		wantRaw := token.NoPos
		if original.ValueEnd != token.NoPos {
			wantRaw = token.Pos(uint(original.ValueEnd) + (uint(position) - uint(original.ValuePos)))
		}
		wantEnd := wantRaw
		if wantRaw == token.NoPos {
			wantEnd = token.Pos(uint(position) + uint(len(original.Value)))
		}
		if lit.Pos() != position || lit.ValueEnd != wantRaw || lit.End() != wantEnd ||
			lit.Kind != original.Kind || lit.Value != original.Value {
			t.Fatalf("position %d original=%+v updated=%+v, want end=%v/%v", position, original, *lit, wantRaw, wantEnd)
		}
		fmt.Fprintf(w, "~%d:%d:%d:%d:", lit.Pos(), lit.ValueEnd, lit.End(), lit.Kind)
		for i := range len(lit.Value) {
			if i > 0 {
				fmt.Fprint(w, ",")
			}
			fmt.Fprint(w, lit.Value[i])
		}
		fmt.Fprintln(w)
	}
	makeLit := func(start, end token.Pos, value string, kind token.Token) *ast.BasicLit {
		return &ast.BasicLit{ValuePos: start, ValueEnd: end, Value: value, Kind: kind}
	}
	parsed, err := parser.ParseExpr("`a\r\nb`")
	if err != nil {
		t.Fatal(err)
	}
	run(parsed.(*ast.BasicLit), 23)
	run(nil, 0)
	run(nil, math.MaxInt)
	run(makeLit(2, 8, "short", token.INT), 20)
	run(makeLit(2, 0, "a\x00\xff", token.STRING), 20)
	run(makeLit(2, 0, "π", token.CHAR), 0)
	run(makeLit(2, 1, "sentinel collision", token.STRING), 1)
	run(makeLit(0, math.MaxInt, "wrap", token.FLOAT), math.MaxInt)
	run(makeLit(math.MinInt, math.MaxInt, "displacement wrap", token.IMAG), math.MinInt)
	run(makeLit(math.MaxInt, 0, "implicit wrap", token.INT), math.MaxInt)
	run(makeLit(-2, -4, "negative end", token.STRING), -8)
	run(makeLit(2, 0, "", token.INT), 2)
	for _, seed := range []uint64{17, 2718, 65537} {
		rng := rand.New(rand.NewPCG(seed, 0))
		kinds := []token.Token{token.INT, token.STRING, token.CHAR, token.FLOAT, token.IMAG}
		for range 20000 {
			start, end, position := token.Pos(rng.Uint64()), token.Pos(rng.Uint64()), token.Pos(rng.Uint64())
			switch rng.IntN(5) {
			case 0:
				end = 0
			case 1:
				position = start - end
			case 2:
				position = math.MaxInt
			}
			raw := make([]byte, rng.IntN(40))
			for i := range raw {
				raw[i] = byte(rng.Uint32())
			}
			run(makeLit(start, end, string(raw), kinds[rng.IntN(len(kinds))]), position)
		}
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
}
