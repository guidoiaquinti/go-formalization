package types

import (
	"fmt"
	"go/token"
	"math/rand/v2"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func observeOperandTypes(operands []*operand) (types []Type, panicked bool) {
	defer func() {
		if fault := recover(); fault != nil {
			if _, ok := fault.(runtime.Error); !ok {
				panic(fault)
			}
			panicked = true
		}
	}()
	return operandTypes(operands), false
}

func TestGoLeanOperandTypes(t *testing.T) {
	var typedNil *Basic
	named := NewNamed(NewTypeName(token.NoPos, nil, "Number", nil), Typ[Int], nil)
	alias := NewAlias(NewTypeName(token.NoPos, nil, "AliasOfNumber", nil), named)
	catalog := []Type{
		nil, typedNil, Typ[Int], Typ[String], Typ[UntypedNil],
		NewSlice(Typ[Int]), NewSlice(Typ[Int]), named, alias,
	}
	ids := make(map[Type]int, len(catalog))
	for id, typ := range catalog {
		ids[typ] = id
	}
	if len(ids) != len(catalog) {
		t.Fatal("type fixture identities must be distinct")
	}

	var rows strings.Builder
	record := func(profile []int, emptyNonNil bool) {
		fmt.Fprint(&rows, "0")
		var operands []*operand
		if len(profile) > 0 || emptyNonNil {
			operands = make([]*operand, len(profile))
		}
		for i, id := range profile {
			fmt.Fprintf(&rows, " %d", id)
			if id >= 0 {
				operands[i] = &operand{mode_: operandMode(byte(19 * i)), typ_: catalog[id]}
			}
		}
		before := slices.Clone(operands)
		result, panicked := observeOperandTypes(operands)
		if !slices.Equal(operands, before) {
			t.Fatal("input operand pointers changed")
		}
		for i, id := range profile {
			if id >= 0 && operands[i].typ_ != catalog[id] {
				t.Fatal("stored type changed")
			}
		}
		switch {
		case panicked:
			fmt.Fprintln(&rows, "|panic")
		case result == nil:
			fmt.Fprintln(&rows, "|nil")
		default:
			codes := make([]string, len(result))
			for i, typ := range result {
				id, ok := ids[typ]
				if !ok {
					t.Fatalf("unexpected type identity %T", typ)
				}
				codes[i] = strconv.Itoa(id)
			}
			fmt.Fprintf(&rows, "|%s\n", strings.Join(codes, ","))
		}
	}
	record(nil, true)
	for length, combinations := 0, 1; length <= 3; length, combinations = length+1, combinations*10 {
		for code := range combinations {
			profile := make([]int, length)
			for i := range profile {
				profile[i] = code%10 - 1
				code /= 10
			}
			record(profile, false)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for i := range 20000 {
			profile := make([]int, random.IntN(25))
			for j := range profile {
				profile[j] = random.IntN(9)
			}
			if i%2 == 0 && len(profile) > 0 {
				profile[random.IntN(len(profile))] = -1
			}
			record(profile, false)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_OPERAND_TYPES_OUTPUT"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
