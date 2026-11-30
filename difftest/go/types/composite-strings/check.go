package main

import (
	"fmt"
	"go/token"
	"go/types"
	"log"
	"math/rand"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type expression struct {
	typ  types.Type
	wire []int
}

var basics = []types.BasicKind{types.Int, types.Bool, types.String, types.UnsafePointer}
var tags = []string{"", "json:\"field\"", "a\"b", "a\\b", "\tline\nnext", "space space", "raw !"}

func leaf(index int) expression {
	return expression{types.Typ[basics[index]], []int{0, index}}
}

func wrap(t types.Type, child expression, op ...int) expression {
	return expression{t, append(append([]int{}, child.wire...), op...)}
}

func makeType(r *rand.Rand, op, depth int) expression {
	child := leaf(r.Intn(len(basics)))
	if depth > 0 {
		child = makeType(r, 1+r.Intn(9), depth-1)
	}
	switch op {
	case 1:
		lengths := []int{0, 1, 9, 10, 99, 100, 2147483647, int(r.Int31n(1 << 30))}
		n := lengths[r.Intn(len(lengths))]
		return wrap(types.NewArray(child.typ, int64(n)), child, 1, n)
	case 2:
		dir := r.Intn(3)
		return wrap(types.NewChan(types.ChanDir(dir), child.typ), child, 2, dir)
	case 3:
		key := leaf(r.Intn(len(basics)))
		wire := append(append(append([]int{}, key.wire...), child.wire...), 3)
		return expression{types.NewMap(key.typ, child.typ), wire}
	case 4:
		return wrap(types.NewPointer(child.typ), child, 4)
	case 5:
		return wrap(types.NewSlice(child.typ), child, 5)
	case 6:
		return expression{types.NewStruct(nil, nil), []int{6}}
	case 7:
		named := r.Intn(2)
		name := ""
		if named == 1 {
			name = "value"
		}
		params := types.NewTuple(types.NewVar(token.NoPos, nil, name, child.typ), types.NewVar(token.NoPos, nil, "", types.Typ[types.Bool]))
		return wrap(params, child, 7, named)
	case 8:
		embedded := r.Intn(2)
		name := "field"
		if embedded == 1 {
			name = "int"
			child = leaf(0)
		}
		tag := tags[r.Intn(len(tags))]
		fields := []*types.Var{types.NewField(token.NoPos, nil, name, child.typ, embedded == 1), types.NewField(token.NoPos, nil, "Other", types.Typ[types.Bool], false)}
		wire := []int{8, embedded, len(tag)}
		for i := range len(tag) {
			wire = append(wire, int(tag[i]))
		}
		return wrap(types.NewStruct(fields, []string{tag}), child, wire...)
	case 9:
		return expression{types.NewTuple(), []int{9}}
	default:
		panic("unknown composite")
	}
}

func compare(rows []expression, want []string) {
	var input strings.Builder
	for _, e := range rows {
		for i, n := range e.wire {
			if i != 0 {
				input.WriteByte(' ')
			}
			fmt.Fprint(&input, n)
		}
		input.WriteByte('\n')
	}
	for i, got := range check.LeanRows("godiff-go-types-composite-strings", len(rows), strings.NewReader(input.String())) {
		native := rows[i].typ.String()
		if native != got || (want != nil && want[i] != native) {
			log.Fatalf("fixture %v: Go %q Lean %q fixed %v", rows[i].wire, native, got, want)
		}
	}
}

func fixed() {
	intType, stringType, unsafePtr := leaf(0), leaf(2), leaf(3)
	pointer := wrap(types.NewPointer(intType.typ), intType, 4)
	slice := wrap(types.NewSlice(intType.typ), intType, 5)
	recv := wrap(types.NewChan(types.RecvOnly, intType.typ), intType, 2, 2)
	rows := []expression{
		wrap(types.NewArray(intType.typ, 0), intType, 1, 0),
		wrap(types.NewChan(types.SendRecv, recv.typ), recv, 2, 0),
		{types.NewMap(stringType.typ, slice.typ), []int{0, 2, 0, 0, 5, 3}},
		wrap(types.NewPointer(unsafePtr.typ), unsafePtr, 4),
		wrap(types.NewSlice(pointer.typ), pointer, 5),
		{types.NewStruct(nil, nil), []int{6}},
		wrap(types.NewStruct([]*types.Var{types.NewField(0, nil, "field", intType.typ, false), types.NewField(0, nil, "Other", types.Typ[types.Bool], false)}, []string{"a\""}), intType, 8, 0, 2, 97, 34),
		{types.NewTuple(), []int{9}},
		wrap(types.NewTuple(types.NewVar(0, nil, "value", intType.typ), types.NewVar(0, nil, "", types.Typ[types.Bool])), intType, 7, 1),
	}
	compare(rows, []string{"[0]int", "chan (<-chan int)", "map[string][]int", "*unsafe.Pointer", "[]*int", "struct{}", "struct{field int \"a\\\"\"; Other bool}", "()", "(value int, bool)"})
	fmt.Printf("%d literal composite String cases\n", len(rows))
}

func main() {
	fixed()
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for _, op := range []int{1, 2, 3, 4, 5, 8, 7} {
			rows := make([]expression, 20000)
			for i := range rows {
				rows[i] = makeType(r, op, r.Intn(4))
			}
			compare(rows, nil)
			fmt.Printf("seed=%d root=%d: %d pinned composite String rows\n", seed, op, len(rows))
		}
	}
}
