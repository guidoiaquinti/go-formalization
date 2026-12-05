package main

import (
	"database/sql/driver"
	"fmt"
	"log"
	"math/rand"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type sample struct {
	kind  int
	value int64
	text  string
}
type signed int64
type unsigned uint64
type namedBool bool
type namedString string
type namedBytes []byte

func main() {
	var edges []sample
	for kind := range 11 {
		for _, n := range []int64{-1, 0, 1, 2} {
			edges = append(edges, sample{kind, n, ""})
		}
	}
	tokens := []string{"1", "t", "T", "true", "TRUE", "True", "0", "f", "F", "false", "FALSE", "False", "tRuE", " true", "2", "\xff", ""}
	for _, token := range tokens {
		edges = append(edges, sample{kind: 3, text: token}, sample{kind: 4, text: token})
	}
	check.CompareSamples("godiff-sql-driver-bool", edges, func(r *rand.Rand, i int) sample {
		p := sample{kind: r.Intn(11), value: int64(r.Uint64()), text: tokens[r.Intn(len(tokens))]}
		if i%2 == 0 {
			p.value = int64(r.Intn(4) - 1)
		}
		if i%3 == 0 {
			b := make([]byte, r.Intn(12))
			r.Read(b)
			p.text = string(b)
		}
		return p
	}, func(p sample) string {
		value := strconv.FormatInt(p.value, 10)
		if p.kind == 2 {
			value = strconv.FormatUint(uint64(p.value), 10)
		}
		row := fmt.Appendf(nil, "%d %s", p.kind, value)
		for i := range len(p.text) {
			row = strconv.AppendUint(append(row, ' '), uint64(p.text[i]), 10)
		}
		return string(row)
	}, func(p sample) string {
		var v any
		switch p.kind {
		case 0:
			v = p.value != 0
		case 1:
			v = signed(p.value)
		case 2:
			v = unsigned(p.value)
		case 3:
			v = p.text
		case 4:
			v = []byte(p.text)
		case 5:
			v = nil
		case 6:
			v = uintptr(1)
		case 7:
			v = namedBool(true)
		case 8:
			v = namedString("true")
		case 9:
			v = namedBytes("true")
		case 10:
			v = []byte(nil)
		}
		result, err := driver.Bool.ConvertValue(v)
		label := driver.Bool.String() + " "
		if err != nil {
			if result != nil {
				log.Fatalf("error returned with non-nil value for %T", v)
			}
			return label + "error"
		}
		return label + strconv.FormatBool(result.(bool))
	}, func(p sample) string {
		const prefix = "Bool "
		switch p.kind {
		case 0:
			return prefix + strconv.FormatBool(p.value != 0)
		case 1, 2:
			if p.value == 0 || p.value == 1 {
				return prefix + strconv.FormatBool(p.value == 1)
			}
		case 3, 4:
			switch p.text {
			case "1", "t", "T", "true", "TRUE", "True":
				return "Bool true"
			case "0", "f", "F", "false", "FALSE", "False":
				return "Bool false"
			}
		}
		return prefix + "error"
	})
}
