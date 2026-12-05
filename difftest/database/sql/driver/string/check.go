package main

import (
	"database/sql/driver"
	"fmt"
	"log"
	"math/rand"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type profile struct {
	kind  int
	value int64
	data  string
}
type named string
type label string

func (s label) String() string { return "label:" + string(s) }

func (p profile) input() any {
	switch p.kind {
	case 0:
		return p.data
	case 1:
		return []byte(p.data)
	case 2:
		return []byte(nil)
	case 3:
		return p.value
	case 4:
		return p.value != 0
	case 5:
		return nil
	case 6:
		return named(p.data)
	default:
		return label(p.data)
	}
}

func wire(s string) string {
	fields := make([]string, len(s))
	for i := range len(s) {
		fields[i] = strconv.Itoa(int(s[i]))
	}
	return strings.Join(fields, ",")
}

func main() {
	var edges []profile
	for kind := range 8 {
		for _, data := range []string{"", "a", "\xff\x00", "é"} {
			edges = append(edges, profile{kind, -1, data})
		}
	}
	check.CompareSamples("godiff-sql-driver-string", edges, func(r *rand.Rand, _ int) profile {
		b := make([]byte, r.Intn(32))
		r.Read(b)
		return profile{r.Intn(8), int64(r.Uint64()), string(b)}
	}, func(p profile) string {
		data := p.data
		if p.kind >= 3 {
			data = fmt.Sprintf("%v", p.input())
		}
		row := strconv.AppendInt(nil, int64(p.kind), 10)
		for i := range len(data) {
			row = strconv.AppendUint(append(row, ' '), uint64(data[i]), 10)
		}
		return string(row)
	}, func(p profile) string {
		input := p.input()
		value, err := driver.String.ConvertValue(input)
		if err != nil {
			log.Fatal(err)
		}
		switch v := value.(type) {
		case string:
			return "text:" + wire(v)
		case []byte:
			if v == nil {
				return "nil-bytes"
			}
			if source := input.([]byte); len(source) > 0 && &v[0] != &source[0] {
				log.Fatal("converter copied a nonempty byte slice")
			}
			return "bytes:" + wire(string(v))
		default:
			log.Fatalf("unexpected result type %T", value)
			return ""
		}
	}, func(p profile) string {
		switch p.kind {
		case 0:
			return "text:" + wire(p.data)
		case 1:
			return "bytes:" + wire(p.data)
		case 2:
			return "nil-bytes"
		default:
			return "text:" + wire(fmt.Sprintf("%v", p.input()))
		}
	})
}
