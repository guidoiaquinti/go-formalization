package types

import (
	"bufio"
	"fmt"
	"go/token"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanTypesSubstList(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_SUBST_LIST"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	pkg := NewPackage("probe/subst", "probe")
	pool := []*Var{
		NewVar(token.NoPos, pkg, "source", Typ[Int]),
		NewVar(token.NoPos, pkg, "source", Typ[Int]),
		NewVar(token.NoPos, pkg, "other", Typ[String]),
	}
	ids := map[*Var]int{pool[0]: 1, pool[1]: 2, pool[2]: 3}
	encode := func(vars []*Var) string {
		tokens := make([]string, len(vars))
		for i, v := range vars {
			tokens[i] = strconv.Itoa(ids[v])
		}
		return strings.Join(tokens, ",")
	}
	add := func(input []*Var, script []int) {
		t.Helper()
		snapshot := slices.Clone(input)
		want := slices.Clone(input)
		var trace []*Var
		var output []*Var
		const panicText = "substitution callback panic"
		raised := func() (fault any) {
			defer func() { fault = recover() }()
			output = substList(input, func(v *Var) *Var {
				i := len(trace)
				trace = append(trace, v)
				if i >= len(script) || script[i] == 0 {
					return v
				}
				if script[i] < 0 {
					panic(panicText)
				}
				return pool[script[i]-1]
			})
			return nil
		}()
		stop := len(input)
		for i, decision := range script {
			if i == len(input) {
				break
			}
			if decision < 0 {
				stop = i + 1
				break
			}
			if decision != 0 {
				want[i] = pool[decision-1]
			}
		}
		if !slices.Equal(trace, snapshot[:stop]) || !slices.Equal(input, snapshot) {
			t.Fatalf("wrong callback trace or input mutation: %v %v", trace, input)
		}
		label := "nil"
		switch {
		case slices.Contains(script[:min(len(script), len(input))], -1):
			if raised != panicText || output != nil {
				t.Fatalf("callback panic = %v, output %v", raised, output)
			}
			label = "panic"
		case raised != nil:
			t.Fatalf("unexpected callback panic %v", raised)
		case !slices.Equal(want, snapshot):
			if !slices.Equal(output, want) || &output[0] == &input[0] {
				t.Fatal("changed output did not preserve the expected identities in separate storage")
			}
			label = "separate:" + encode(output)
			output[0] = nil
			if !slices.Equal(input, snapshot) {
				t.Fatal("writing the substitution output changed the input")
			}
		case output != nil:
			t.Fatal("unchanged substitution returned a nonnil slice")
		}
		fmt.Fprintf(rows, "%d", len(snapshot))
		for _, v := range snapshot {
			fmt.Fprintf(rows, " %d", ids[v])
		}
		for _, value := range script {
			fmt.Fprintf(rows, " %d", value)
		}
		fmt.Fprintf(rows, "|%s:%s\n", encode(trace), label)
	}
	add(nil, nil)
	add(make([]*Var, 0, 3), []int{-1})
	for length := 1; length <= 5; length++ {
		for mask := range 1 << length {
			input := make([]*Var, length, length+3)
			script := make([]int, length)
			for i := range input {
				input[i] = pool[i%len(pool)]
				if mask&(1<<i) != 0 {
					script[i] = (i+1)%len(pool) + 1
				}
			}
			add(input, script)
		}
		for i := range length {
			input := make([]*Var, length)
			for i := range input {
				input[i] = pool[0]
			}
			script := make([]int, i+1)
			for j := range i {
				script[j] = 2
			}
			script[i] = -1
			add(input, script)
		}
	}
	add([]*Var{pool[0], pool[1], pool[0]}, []int{1})
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
