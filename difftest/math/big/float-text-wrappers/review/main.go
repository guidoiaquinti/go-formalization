package main

import (
	"bytes"
	"fmt"
	"log"
	"math"
	"math/big"
	"runtime"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	kind, negative int
	integer        int64
	text, display  string
}

func native(c fixture) *big.Float {
	switch c.kind {
	case 3:
		return nil
	case 2:
		return new(big.Float).SetInf(c.negative != 0)
	case 1:
		return new(big.Float).SetPrec(64).SetInt64(c.integer)
	default:
		return new(big.Float).SetFloat64(math.Copysign(0, -1))
	}
}

func display(x *big.Float) (value string, panicked bool) {
	defer func() {
		if err := recover(); err != nil {
			if _, ok := err.(runtime.Error); !ok || x != nil {
				panic(err)
			}
			panicked = true
		}
	}()
	return x.String(), false
}

func wire(value []byte) string {
	cells := make([]string, len(value))
	for i, b := range value {
		cells[i] = strconv.Itoa(int(b))
	}
	return strings.Join(cells, ",")
}

func main() {
	cases := []fixture{
		{3, 0, 0, "<nil>", "panic"},
		{0, 1, 0, "-0", "-0"},
		{2, 0, 0, "+Inf", "+Inf"},
		{2, 1, 0, "-Inf", "-Inf"},
		{1, 0, 100000, "100000", "100000"},
		{1, 0, 1000000, "1e+06", "1000000"},
		{1, 0, 123456789012345, "1.23456789012345e+14", "1.23456789e+14"},
	}
	prefix := []byte{0, 255, 124}
	var input strings.Builder
	var want []string
	for i, c := range cases {
		fmt.Fprint(&input, c.kind, " ", c.negative, " ", c.integer, " 0 64")
		for _, b := range prefix {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
		x := native(c)
		originalCapacity := len(prefix)
		if i%2 == 0 {
			originalCapacity += 128
		}
		dst := make([]byte, len(prefix), originalCapacity)
		copy(dst, prefix)
		appended, ae := x.AppendText(dst)
		marshaled, me := x.MarshalText()
		rendered, panicked := display(x)
		if panicked {
			rendered = "panic"
		}
		reused := &appended[0] == &dst[0]
		if ae != nil || me != nil || reused != (i%2 == 0) || !bytes.Equal(dst, prefix) ||
			string(appended) != string(prefix)+c.text || string(marshaled) != c.text || rendered != c.display {
			log.Fatalf("row %d Go append=%q,%v marshal=%q,%v String=%q reuse=%t", i, appended, ae, marshaled, me, rendered, reused)
		}
		stringWire := wire([]byte(c.display))
		if c.kind == 3 {
			stringWire = "panic"
		}
		want = append(want, wire(append(bytes.Clone(prefix), c.text...))+"|"+wire([]byte(c.text))+"|"+stringWire)
	}
	rows := check.LeanRows("godiff-math-big-float-text-wrappers", len(cases), strings.NewReader(input.String()))
	for i, row := range rows {
		if row != want[i] {
			log.Fatalf("row %d gave %q, want %q", i, row, want[i])
		}
	}
	for _, m := range []struct {
		row, field int
		wrong      string
	}{
		{0, 0, wire([]byte("<nil>"))},
		{0, 2, wire([]byte("<nil>"))},
		{1, 1, wire([]byte("0"))},
		{2, 1, wire([]byte("Inf"))},
		{5, 1, wire([]byte("1000000"))},
		{6, 2, wire([]byte(cases[6].text))},
	} {
		if strings.Split(rows[m.row], "|")[m.field] == m.wrong {
			log.Fatalf("row %d field %d accepted %q", m.row, m.field, m.wrong)
		}
	}
	log.Print("seven literal Float text rows passed with Go and Lean, rejecting six wrong observations")
}
