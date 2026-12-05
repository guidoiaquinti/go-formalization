package main

import (
	"fmt"
	"log"
	"math/rand/v2"
	"runtime"
	"strings"
	"text/template/parse"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type profile struct {
	present bool
	old     []string
	field   string
}

func observe(c profile) (outcome string, fields []string) {
	term := &parse.BoolNode{True: true}
	var node *parse.ChainNode
	if c.present {
		node = &parse.ChainNode{NodeType: parse.NodeChain, Pos: 37, Node: term, Field: c.old}
	}
	defer func() {
		if failure := recover(); failure != nil {
			switch value := failure.(type) {
			case string:
				outcome = value
			case runtime.Error:
				outcome = "nil receiver"
			default:
				panic(failure)
			}
		}
		if node != nil {
			if node.NodeType != parse.NodeChain || node.Pos != 37 || node.Node != term {
				log.Fatal("ChainNode.Add changed unrelated node fields")
			}
			fields = node.Field
		}
	}()
	node.Add(c.field)
	return "ok", nil
}

func expected(c profile) (string, []string) {
	field, hasDot := strings.CutPrefix(c.field, ".")
	switch {
	case !hasDot:
		return "no dot in field", c.old
	case field == "":
		return "empty field", c.old
	case !c.present:
		return "nil receiver", nil
	default:
		result := make([]string, len(c.old)+1)
		copy(result, c.old)
		result[len(c.old)] = field
		return "ok", result
	}
}

func wire(outcome string, fields []string) string {
	var result strings.Builder
	result.WriteString(outcome)
	for _, field := range fields {
		fmt.Fprintf(&result, "|%d:", len(field))
		for i := 0; i < len(field); i++ {
			if i != 0 {
				result.WriteByte(',')
			}
			fmt.Fprint(&result, field[i])
		}
	}
	return result.String()
}

func randomBytes(random *rand.Rand) string {
	bytes := make([]byte, random.IntN(21))
	for i := range bytes {
		bytes[i] = byte(random.Uint32())
	}
	return string(bytes)
}

func cases() []profile {
	var result []profile
	boundaries := []string{"", ".", "..", ".x", ".x.y", "x", "é", ".é", ".\xff", ".\x00", "\x00."}
	for _, field := range boundaries {
		result = append(result, profile{false, nil, field}, profile{true, nil, field},
			profile{true, []string{}, field}, profile{true, []string{"a", "", "a", "\x00\xff"}, field})
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			present := random.IntN(5) != 0
			var old []string
			if present {
				old = make([]string, random.IntN(5), 6)
				for i := range old {
					old[i] = randomBytes(random)
				}
			}
			var field string
			switch random.IntN(5) {
			case 0:
				field = ""
			case 1:
				field = "."
			case 2:
				field = ".." + randomBytes(random)
			case 3:
				field = "." + randomBytes(random)
			case 4:
				field = randomBytes(random)
			}
			result = append(result, profile{present, old, field})
		}
	}
	return result
}

func main() {
	var input strings.Builder
	profiles := cases()
	want := make([]string, 0, len(profiles))
	for i, c := range profiles {
		expected := wire(expected(c))
		if actual := wire(observe(c)); actual != expected {
			log.Fatalf("profile %d %+v: Go returned %q, want %q", i, c, actual, expected)
		}
		want = append(want, expected)
		if c.present {
			input.WriteByte('1')
		} else {
			input.WriteByte('0')
		}
		fmt.Fprintf(&input, " %d", len(c.old))
		for _, field := range c.old {
			fmt.Fprintf(&input, " %d", len(field))
			for j := 0; j < len(field); j++ {
				fmt.Fprintf(&input, " %d", field[j])
			}
		}
		for j := 0; j < len(c.field); j++ {
			fmt.Fprintf(&input, " %d", c.field[j])
		}
		input.WriteByte('\n')
	}
	for i, got := range check.LeanRows("godiff-text-template-parse-chain-add", len(want), strings.NewReader(input.String())) {
		if got != want[i] {
			log.Fatalf("profile %d %+v: Lean returned %q, want %q", i, profiles[i], got, want[i])
		}
	}
	fmt.Printf("ChainNode.Add agreed on %d profiles (PCG seeds 17, 103, 2027, stream 0)\n", len(want))
}
