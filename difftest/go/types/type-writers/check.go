package main

import (
	"bytes"
	"fmt"
	"go/token"
	"go/types"
	"log"
	"math/rand/v2"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type renderedType struct {
	got      types.Type
	text     string
	wire     []int
	recvOnly bool
}
type parameter struct {
	name  int
	value renderedType
}

func main() {
	host, dep := types.NewPackage("probe/host", "host"), types.NewPackage("probe/dep", "dep")
	named := []types.Type{
		types.NewNamed(types.NewTypeName(token.NoPos, host, "HostNum", nil), types.Typ[types.Int], nil),
		types.NewNamed(types.NewTypeName(token.NoPos, dep, "DepNum", nil), types.Typ[types.Int], nil),
	}
	basicNames := []string{"int", "string", "bool", "float64", "byte"}
	names := []string{"", "x", "y", "First", "Second", "result", "ok"}
	tags := []string{"", "json:\"first\"", "note\tvalue"}
	parts := [][2]string{{"probe/host.", "probe/dep."}, {"host.", "dep."}, {"", ""}, {"", "probe/dep."}, {"H.", "D."}}
	qualifiers := []types.Qualifier{nil, func(p *types.Package) string { return p.Name() }, func(*types.Package) string { return "" },
		types.RelativeTo(host), func(p *types.Package) string {
			if p == host {
				return "H"
			}
			return "D"
		}}
	var input strings.Builder
	var wants []string
	makeBasic := func(i int) renderedType {
		return renderedType{got: types.Universe.Lookup(basicNames[i]).Type(), text: basicNames[i], wire: []int{0, i}}
	}
	makeNamed := func(i int, mode int) renderedType {
		name := []string{"HostNum", "DepNum"}[i]
		return renderedType{got: named[i], text: parts[mode][i] + name, wire: []int{1, i}}
	}
	var generate func(*rand.Rand, int, int) renderedType
	generate = func(rng *rand.Rand, depth, mode int) renderedType {
		if depth == 0 || rng.IntN(3) == 0 {
			if rng.IntN(2) == 0 {
				return makeBasic(rng.IntN(len(basicNames)))
			}
			return makeNamed(rng.IntN(len(named)), mode)
		}
		child := generate(rng, depth-1, mode)
		kind := 2 + rng.IntN(6)
		switch kind {
		case 2:
			return renderedType{got: types.NewPointer(child.got), text: "*" + child.text, wire: append([]int{2}, child.wire...)}
		case 3:
			return renderedType{got: types.NewSlice(child.got), text: "[]" + child.text, wire: append([]int{3}, child.wire...)}
		case 4:
			n := rng.IntN(5)
			return renderedType{got: types.NewArray(child.got, int64(n)), text: fmt.Sprintf("[%d]%s", n, child.text), wire: append([]int{4, n}, child.wire...)}
		case 5:
			key := makeBasic(rng.IntN(len(basicNames)))
			return renderedType{got: types.NewMap(key.got, child.got), text: "map[" + key.text + "]" + child.text,
				wire: append(append([]int{5}, key.wire...), child.wire...)}
		case 6:
			dir := rng.IntN(3)
			text := []string{"chan ", "chan<- ", "<-chan "}[dir] + child.text
			if dir == 0 && child.recvOnly {
				text = "chan (" + child.text + ")"
			}
			return renderedType{got: types.NewChan(types.ChanDir(dir), child.got), text: text, wire: append([]int{6, dir}, child.wire...), recvOnly: dir == 2}
		default:
			second := generate(rng, depth-1, mode)
			tag := rng.IntN(len(tags))
			display := ""
			if tag != 0 {
				display = " " + strconv.Quote(tags[tag])
			}
			fields := []*types.Var{types.NewField(token.NoPos, host, "First", child.got, false), types.NewField(token.NoPos, host, "Second", second.got, false)}
			return renderedType{got: types.NewStruct(fields, []string{tags[tag], ""}),
				text: "struct{First " + child.text + display + "; Second " + second.text + "}",
				wire: append(append([]int{7, tag}, child.wire...), second.wire...)}
		}
	}
	emit := func(mode, initial int, t renderedType, params, results []parameter, variadic bool) {
		variant := 0
		if variadic {
			variant = 1
		}
		pre := []string{"", "prior> ", "type="}[initial]
		q := qualifiers[mode]
		makeTuple := func(ps []parameter, variadic bool) (*types.Tuple, string) {
			vars := make([]*types.Var, len(ps))
			text := make([]string, len(ps))
			for i, p := range ps {
				typ := p.value.got
				display := p.value.text
				if variadic && i == len(ps)-1 {
					typ = types.NewSlice(typ)
					display = "..." + display
				}
				name := names[p.name]
				vars[i] = types.NewParam(token.NoPos, host, name, typ)
				if name != "" {
					display = name + " " + display
				}
				text[i] = display
			}
			return types.NewTuple(vars...), "(" + strings.Join(text, ", ") + ")"
		}
		p, pt := makeTuple(params, variadic)
		r, rt := makeTuple(results, false)
		sig := types.NewSignatureType(nil, nil, nil, p, r, variadic)
		sign := pt
		if len(results) == 1 && results[0].name == 0 {
			sign += " " + results[0].value.text
		} else if len(results) > 0 {
			sign += " " + rt
		}
		var a, b, c bytes.Buffer
		a.WriteString(pre)
		b.WriteString(pre)
		c.WriteString(pre)
		types.WriteType(&a, t.got, q)
		types.WriteType(&b, sig, q)
		types.WriteSignature(&c, sig, q)
		expected := []string{t.text, pre + t.text, "func" + sign, pre + "func" + sign, pre + sign}
		observed := []string{types.TypeString(t.got, q), a.String(), types.TypeString(sig, q), b.String(), c.String()}
		if strings.Join(expected, "|") != strings.Join(observed, "|") {
			log.Fatalf("profile %d: Go %q want %q", mode, observed, expected)
		}
		fmt.Fprintf(&input, "%d %d %d %d %d", mode, initial, len(params), len(results), variant)
		for _, n := range t.wire {
			fmt.Fprintf(&input, " %d", n)
		}
		for _, items := range [][]parameter{params, results} {
			for _, value := range items {
				fmt.Fprintf(&input, " %d", value.name)
				for _, n := range value.value.wire {
					fmt.Fprintf(&input, " %d", n)
				}
			}
		}
		fmt.Fprintln(&input)
		wants = append(wants, strings.Join(expected, "|"))
	}
	for mode := range 5 {
		for initial := range 3 {
			n := makeNamed(1, mode)
			emit(mode, initial, makeBasic(4), nil, nil, false)
			emit(mode, initial, n, []parameter{{1, n}}, []parameter{{0, n}}, true)
			emit(mode, initial, n, []parameter{{0, n}}, []parameter{{5, n}}, false)
			emit(mode, initial, makeNamed(0, mode), []parameter{{1, n}, {2, n}}, []parameter{{5, n}, {6, makeBasic(2)}}, true)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for i := range 17000 {
			mode := i % 5
			params, results := make([]parameter, rng.IntN(4)), make([]parameter, rng.IntN(3))
			for j := range params {
				name := 0
				if j < 2 && rng.IntN(2) == 0 {
					name = j + 1
				}
				params[j] = parameter{name, generate(rng, 3, mode)}
			}
			for j := range results {
				name := 0
				if rng.IntN(2) == 0 {
					name = j + 5
				}
				results[j] = parameter{name, generate(rng, 3, mode)}
			}
			emit(mode, i%3, generate(rng, 4, mode), params, results, len(params) > 0 && rng.IntN(2) == 0)
		}
	}
	for i, got := range check.LeanRows("godiff-go-types-type-writers", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			log.Fatalf("row %d: Lean %q want %q", i, got, wants[i])
		}
	}
	fmt.Printf("%d generated type/signature writer profiles agreed in Go and Lean\n", len(wants))
}
