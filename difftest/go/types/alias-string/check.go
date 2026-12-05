package main

import (
	"fmt"
	"go/token"
	"go/types"
	"log"
	"math/rand/v2"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	id, qualified, mode int
	tags                []int
}

var arguments = []types.Type{types.Typ[types.Int], types.NewSlice(types.Typ[types.String]), types.NewPointer(types.Typ[types.Bool])}
var argumentText = []string{"int", "[]string", "*bool"}
var boundText = []string{"any", "comparable"}

func (c fixture) names() (string, string) {
	path := ""
	if c.qualified == 1 {
		path = fmt.Sprintf("example.test/p%d", c.id%17)
	}
	return path, fmt.Sprintf("Alias%d", c.id)
}

func (c fixture) actual() string {
	path, name := c.names()
	var pkg *types.Package
	if c.qualified != 0 {
		pkg = types.NewPackage(path, "differentName")
	}
	obj := types.NewTypeName(token.NoPos, pkg, name, nil)
	alias := types.NewAlias(obj, types.Typ[types.Int])
	if c.mode == 0 {
		return alias.String()
	}
	params := make([]*types.TypeParam, len(c.tags))
	args := make([]types.Type, len(c.tags))
	for index, tag := range c.tags {
		bound := 0
		if c.mode == 1 {
			bound = tag
		} else {
			args[index] = arguments[tag]
		}
		param := types.NewTypeName(token.NoPos, pkg, fmt.Sprintf("T%d", index), nil)
		params[index] = types.NewTypeParam(param, types.Universe.Lookup(boundText[bound]).Type())
	}
	alias.SetTypeParams(params)
	if c.mode == 1 {
		return alias.String()
	}
	instance, err := types.Instantiate(nil, alias, args, true)
	if err != nil {
		log.Fatalf("case %+v: %v", c, err)
	}
	return instance.(*types.Alias).String()
}

func (c fixture) expected() string {
	path, name := c.names()
	if path != "" {
		name = path + "." + name
	}
	var groups []string
	switch c.mode {
	case 1:
		for start := 0; start < len(c.tags); {
			end := start + 1
			for end < len(c.tags) && c.tags[end] == c.tags[start] {
				end++
			}
			names := make([]string, 0, end-start)
			for index := start; index < end; index++ {
				names = append(names, fmt.Sprintf("T%d", index))
			}
			groups = append(groups, strings.Join(names, ", ")+" "+boundText[c.tags[start]])
			start = end
		}
	case 2:
		for _, tag := range c.tags {
			groups = append(groups, argumentText[tag])
		}
	}
	if len(groups) != 0 {
		name += "[" + strings.Join(groups, ", ") + "]"
	}
	return name
}

func main() {
	var input strings.Builder
	var rows []fixture
	var expected []string
	appendCase := func(c fixture) {
		want := c.expected()
		if got := c.actual(); got != want {
			log.Fatalf("case %+v: Go returned %q, want %q", c, got, want)
		}
		fmt.Fprintf(&input, "%d %d %d", c.id, c.qualified, c.mode)
		for _, tag := range c.tags {
			fmt.Fprintf(&input, " %d", tag)
		}
		input.WriteByte('\n')
		rows = append(rows, c)
		expected = append(expected, want)
	}
	for qualified := range 3 {
		appendCase(fixture{qualified: qualified})
		for _, tags := range [][]int{{0}, {0, 0}, {0, 1}, {0, 1, 0}} {
			appendCase(fixture{qualified: qualified, mode: 1, tags: tags})
		}
		appendCase(fixture{qualified: qualified, mode: 2, tags: []int{2, 0, 1}})
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			c := fixture{id: random.IntN(1 << 20), qualified: random.IntN(3), mode: random.IntN(3)}
			if c.mode != 0 {
				c.tags = make([]int, 1+random.IntN(4))
				for i := range c.tags {
					c.tags[i] = random.IntN(c.mode + 1)
				}
			}
			appendCase(c)
		}
	}
	for i, got := range check.LeanRows("godiff-go-types-alias-string", len(rows), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("case %+v: Lean returned %q, want %q", rows[i], got, expected[i])
		}
	}
	fmt.Printf("%d Alias.String cases agreed in Go and Lean\n", len(rows))
}
