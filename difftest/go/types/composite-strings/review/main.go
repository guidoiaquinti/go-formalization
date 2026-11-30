package main

import (
	"fmt"
	"go/types"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Native types.Type
	Input  string
	Want   string
}

func main() {
	integer, boolean := types.Typ[types.Int], types.Typ[types.Bool]
	pointer := types.Typ[types.UnsafePointer]
	receive := types.NewChan(types.RecvOnly, integer)
	var emptyTuple *types.Tuple
	embedded := types.NewField(0, nil, "int", integer, true)
	other := types.NewField(0, nil, "Other", boolean, false)
	cases := []fixture{
		{types.NewArray(types.NewSlice(boolean), 2147483647), "0 1 5 1 2147483647", "[2147483647][]bool"},
		{types.NewChan(types.SendRecv, receive), "0 0 2 2 2 0", "chan (<-chan int)"},
		{types.NewChan(types.SendOnly, receive), "0 0 2 2 2 1", "chan<- <-chan int"},
		{types.NewMap(boolean, types.NewPointer(pointer)), "0 1 0 3 4 3", "map[bool]*unsafe.Pointer"},
		{types.NewPointer(types.NewSlice(integer)), "0 0 5 4", "*[]int"},
		{types.NewSlice(types.NewPointer(pointer)), "0 3 4 5", "[]*unsafe.Pointer"},
		{types.NewStruct([]*types.Var{embedded, other}, []string{"\tx\n"}), "0 0 8 1 3 9 120 10", `struct{int "\tx\n"; Other bool}`},
		{emptyTuple, "9", "()"},
		{types.NewTuple(types.NewVar(0, nil, "value", receive), types.NewVar(0, nil, "", boolean)), "0 0 2 2 7 1", "(value <-chan int, bool)"},
	}
	var input strings.Builder
	for i, c := range cases {
		if got := c.Native.String(); got != c.Want {
			log.Fatalf("row %d Go got %q, want %q", i, got, c.Want)
		}
		fmt.Fprintln(&input, c.Input)
	}
	rows := check.LeanRows("godiff-go-types-composite-strings", len(cases), strings.NewReader(input.String()))
	for i, row := range rows {
		if row != cases[i].Want {
			log.Fatalf("row %d Lean got %q, want %q", i, row, cases[i].Want)
		}
	}
	for _, m := range []struct {
		row   int
		wrong string
	}{
		{0, "[]bool"}, {1, "chan <-chan int"}, {2, "chan<- (<-chan int)"}, {3, "map[*unsafe.Pointer]bool"},
		{4, "[]*int"}, {5, "[]*Pointer"}, {6, `struct{int int "\tx\n"; Other bool}`}, {7, "<nil>"}, {8, "(<-chan int, bool)"},
	} {
		if rows[m.row] == m.wrong {
			log.Fatalf("row %d accepted %q", m.row, m.wrong)
		}
	}
	log.Print("nine literal composite String fixtures passed with Go and Lean, rejecting nine wrong observations")
}
