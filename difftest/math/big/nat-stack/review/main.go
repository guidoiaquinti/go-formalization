package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	cases := []struct{ input, want string }{
		{"0 0 0 0", "-|0:|0|0:||0:|0:|0|-||-|-"},
		{"4 2 1 1 11 12 13 14 15 16 17 18", "-|0:|4|8:11,12,13,14,1043915,16,17,18|1043915,16|4:11,12,13,14|0:|4|8:11,12,13,14,1043915,16,17,18|1043915,16|4:11,12,13,14|0:"},
		{"0 4 0 1 11 12 13 14 15 16 17 18", "-|0:|0|4:1043915,12,13,14|1043915,12,13,14|0:|0:|0|-|11259375,0,0,0|-|-"},
		{"0 5 0 1 11 12 13 14 15 16 17 18", "-|0:|0|8:1043915,12,13,14,15,16,17,18|1043915,12,13,14,15|0:|0:|0|8:1043915,12,13,14,15,16,17,18|1043915,12,13,14,15|0:|0:"},
	}
	var input strings.Builder
	for _, c := range cases {
		fmt.Fprintln(&input, c.input)
	}
	rows := check.LeanRows("godiff-math-big-nat-stack", len(cases), strings.NewReader(input.String()))
	for i, got := range rows {
		if got != cases[i].want {
			log.Fatalf("fixture %d: Lean %q, want %q", i, got, cases[i].want)
		}
	}
	mutations := []struct {
		symbol         string
		fixture, field int
		altered        string
	}{
		{"getStack", 0, 0, "0:"},
		{"getStackInner", 0, 1, "-"},
		{"stackInner.free", 1, 6, "4:11,12,13,14"},
		{"stackInner.save", 1, 2, "8"},
		{"stackInner.restore", 1, 5, "8:11,12,13,14,1043915,16,17,18"},
		{"stackInner.nat", 1, 4, "15,16"},
		{"stack.free", 1, 11, "-"},
		{"stack.save", 1, 7, "0"},
		{"stack.restore", 1, 10, "0:"},
		{"stack.nat", 2, 9, "1043915,12,13,14"},
	}
	for _, m := range mutations {
		parts := strings.Split(rows[m.fixture], "|")
		parts[m.field] = m.altered
		if strings.Join(parts, "|") == cases[m.fixture].want {
			log.Fatalf("altered observation survived: %s", m.symbol)
		}
	}
	fmt.Printf("rejected %d altered stack observations\n", len(mutations))
	if err := check.TestInPackage("math/big", "TestGoLeanStackReview", "difftest/math/big/nat-stack/testdata/stack_review_test.go"); err != nil {
		log.Fatal(err)
	}
}
