package main

import (
	"bytes"
	"fmt"
	"log"
	"math"
	"math/big"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func wire(r *big.Rat) string {
	return r.Num().String() + "/" + r.Denom().String()
}

func apply(initial int64, mutate func(*big.Rat) *big.Rat) (out string) {
	dst := big.NewRat(initial, 9)
	defer func() {
		if p := recover(); p != nil {
			if p != "division by zero" {
				panic(p)
			}
			out = "panic:" + wire(dst)
		}
	}()
	if mutate(dst) != dst {
		log.Fatal("rational setter returned a different receiver")
	}
	return "ok:" + wire(dst)
}

func construct(x, y int64) (value *big.Rat, outcome string) {
	value = new(big.Rat)
	defer func() {
		if p := recover(); p != nil {
			if p != "division by zero" {
				panic(p)
			}
			outcome = "panic"
		}
	}()
	value = big.NewRat(x, y)
	return value, wire(value)
}

func main() {
	cases := []struct {
		a, b, x, y int64
		u          uint64
		initial    int64
		want       string
	}{
		{-1, 0, -1, 0, math.MaxUint64, 7,
			"panic:-7/9|panic:7/9|panic|-1/1|-1/1|18446744073709551615/1|0|true"},
		{6, -9, 4, 6, 1 << 63, -7,
			"ok:-2/3|ok:2/3|2/3|6/1|4/1|9223372036854775808/1|1|false"},
		{0, 17, math.MinInt64, -1, 0, 7,
			"ok:0/1|ok:9223372036854775808/1|9223372036854775808/1|0/1|-9223372036854775808/1|0/1|1|true"},
		{12, 0, -7, 2, 9, -7,
			"panic:7/9|ok:-7/2|-7/2|12/1|-7/1|9/1|-1|false"},
	}
	var input bytes.Buffer
	for i, c := range cases {
		fmt.Fprintln(&input, c.a, c.b, c.x, c.y, c.u, c.initial)
		a, b := big.NewInt(c.a), big.NewInt(c.b)
		frac := apply(c.initial, func(r *big.Rat) *big.Rat { return r.SetFrac(a, b) })
		frac64 := apply(c.initial, func(r *big.Rat) *big.Rat { return r.SetFrac64(c.x, c.y) })
		created, value := construct(c.x, c.y)
		r := new(big.Rat).SetInt(a)
		a.SetInt64(300)
		native := fmt.Sprintf("%s|%s|%s|%s|%s|%s|%d|%t", frac, frac64, value, wire(r),
			wire(new(big.Rat).SetInt64(c.x)), wire(new(big.Rat).SetUint64(c.u)), created.Sign(), created.IsInt())
		if native != c.want {
			log.Fatalf("row %d: native %q, want %q", i, native, c.want)
		}
	}
	rows := check.LeanRows("godiff-big-rat-construct", len(cases), &input)
	for i, row := range rows {
		if row != cases[i].want {
			log.Fatalf("row %d: Lean %q, want %q", i, row, cases[i].want)
		}
	}
	for _, m := range []struct {
		row, column int
		wrong       string
	}{
		{0, 0, "panic:7/9"},
		{0, 1, "panic:-7/9"},
		{1, 2, "4/6"},
		{1, 3, "300/1"},
		{2, 4, "9223372036854775808/1"},
		{0, 5, "-1/1"},
		{3, 6, "1"},
		{1, 7, "true"},
	} {
		if strings.Split(rows[m.row], "|")[m.column] == m.wrong {
			log.Fatalf("row %d column %d accepted mutant", m.row, m.column)
		}
	}
	fmt.Println("Four independent rational fixtures reject eight incorrect results.")
}
