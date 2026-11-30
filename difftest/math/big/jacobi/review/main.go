package main

import (
	"fmt"
	"log"
	"math/big"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func observe(x, y *big.Int) (result string) {
	defer func() {
		if p := recover(); p != nil {
			msg, ok := p.(string)
			if !ok {
				panic(p)
			}
			result = "panic:" + msg
		}
	}()
	return strconv.Itoa(big.Jacobi(x, y))
}

func main() {
	rows := []struct{ x, y, want string }{
		{"-2", "-3", "-1"},
		{"-2", "3", "1"},
		{"-11", "-1", "-1"},
		{"0", "-1", "1"},
		{"2", "5", "-1"},
		{"3", "7", "-1"},
		{"5", "9", "1"},
		{"6", "15", "0"},
		{"13", "21", "-1"},
		{"1", "0", "panic:big: invalid 2nd argument to Int.Jacobi: need odd integer but got 0"},
		{"7", "-4", "panic:big: invalid 2nd argument to Int.Jacobi: need odd integer but got -4"},
	}
	var input strings.Builder
	for _, c := range rows {
		x, xok := new(big.Int).SetString(c.x, 10)
		y, yok := new(big.Int).SetString(c.y, 10)
		if !xok || !yok {
			log.Fatal("invalid literal fixture")
		}
		if got := observe(x, y); got != c.want || x.String() != c.x || y.String() != c.y {
			log.Fatalf("native (%s,%s): got %s want %s; operands now %s,%s", c.x, c.y, got, c.want, x, y)
		}
		fmt.Fprintln(&input, c.x, c.y)
	}
	n := 0
	for i, got := range check.LeanRows("godiff-math-big-jacobi", len(rows), strings.NewReader(input.String())) {
		c := rows[i]
		if got != c.want {
			n++
			fmt.Printf("Lean (%s,%s): got %s want %s\n", c.x, c.y, got, c.want)
		}
	}
	fmt.Printf("%d literal Jacobi fixtures, %d mismatches\n", len(rows), n)
	if n != 0 {
		log.Fatal("Jacobi controls failed")
	}
}
