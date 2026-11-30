package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"math/rand"
	"reflect"
	"runtime"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Rune        int32
	Live        bool
	Type        int
	Name, Input string
}

func octets(text string) string {
	out := make([]string, len(text))
	for i := range out {
		out[i] = strconv.Itoa(int(text[i]))
	}
	return strings.Join(out, ",")
}

func observe(call func() string) (out string) {
	defer func() {
		if failure := recover(); failure != nil {
			if err, ok := failure.(runtime.Error); !ok || !strings.Contains(err.Error(), "nil pointer") {
				panic(failure)
			}
			out = "panic"
		}
	}()
	return octets(call())
}

func native(c fixture) string {
	var utf *json.InvalidUTF8Error
	var field *json.UnmarshalFieldError
	if c.Live {
		utf = &json.InvalidUTF8Error{S: c.Input}
		types := []reflect.Type{nil, reflect.TypeFor[int](), reflect.TypeFor[*int]()}
		field = &json.UnmarshalFieldError{
			Key: c.Input, Type: types[c.Type], Field: reflect.StructField{Name: c.Name},
		}
	}
	return strings.Join([]string{octets(json.Number(c.Input).String()), octets(json.Delim(c.Rune).String()),
		observe(utf.Error), observe(field.Error)}, "|")
}

func main() {
	var fixed []fixture
	for _, r := range []int32{math.MinInt32, -1, 0, '[', ']', '{', '}', 0x7f, 0x80, 0x7ff, 0x800, 0xd7ff, 0xd800, 0xdfff, 0xe000, 0xfffd, 0xffff, 0x10000, 0x10ffff, 0x110000, math.MaxInt32} {
		for mode := range 2 {
			for typ := range 3 {
				for _, input := range []string{"", "01.0e-0", "\xff", "é\x00", "\u2028\t\\\"", "�", "\xe2\x80", "\U0010ffff"} {
					fixed = append(fixed, fixture{r, mode == 1, typ, "field\xff\x00", input})
				}
			}
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				text := func() string {
					raw := make([]byte, rng.Intn(24))
					rng.Read(raw)
					return string(raw)
				}
				r := int32(rng.Uint32())
				if i%2 == 0 {
					r = int32(rng.Intn(0x110001))
				}
				rows[i] = fixture{r, rng.Intn(2) == 0, rng.Intn(3), text(), text()}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
}

func compare(label string, rows []fixture) {
	var input bytes.Buffer
	for _, c := range rows {
		live := 0
		if c.Live {
			live = 1
		}
		fmt.Fprint(&input, c.Rune, " ", live, " ", c.Type, " ", len(c.Name))
		for _, b := range []byte(c.Name + c.Input) {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
	}
	for i, got := range check.LeanRows("godiff-json-legacy-string", len(rows), &input) {
		if want := native(rows[i]); got != want {
			log.Fatalf("%s row %d %+v: Lean got %q, Go got %q", label, i, rows[i], got, want)
		}
	}
	fmt.Printf("%s: %d pinned Go and Lean rows\n", label, len(rows))
}
