package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"reflect"
	"runtime"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type scenario struct {
	rune        rune
	live        bool
	typeMode    int
	name, input string
	want        [4]string
}

func main() {
	const utfPrefix = "json: invalid UTF-8 in string: "
	const fieldPrefix = "json: cannot unmarshal object key "
	rows := []scenario{
		{-1, true, 2, "field\xff\x00", "01e+000", [4]string{
			"01e+000", "\xef\xbf\xbd", utfPrefix + `"01e+000"`,
			fieldPrefix + `"01e+000"` + " into unexported field field\xff\x00 of type *int",
		}},
		{0x10ffff, true, 1, "\n", "\xff\t\u00a0", [4]string{
			"\xff\t\u00a0", "\xf4\x8f\xbf\xbf", utfPrefix + `"\xff\t\u00a0"`,
			fieldPrefix + `"\xff\t\u00a0"` + " into unexported field \n of type int",
		}},
		{0xd800, true, 0, "unused", "\xef\xbf\xbd\xe2\x80", [4]string{
			"\xef\xbf\xbd\xe2\x80", "\xef\xbf\xbd", utfPrefix + `"�\xe2\x80"`, "<panic>",
		}},
		{0, false, 0, "", "", [4]string{"", "\x00", "<panic>", "<panic>"}},
		{'é', true, 1, "name", "\"\"", [4]string{
			"\"\"", "\xc3\xa9", utfPrefix + `"\"\""`,
			fieldPrefix + `"\"\""` + " into unexported field name of type int",
		}},
	}
	mutants := []struct {
		row, column int
		value       string
	}{
		{0, 0, "1"},
		{1, 0, "�\t\u00a0"},
		{0, 1, ""},
		{1, 1, "�"},
		{2, 1, "\xed\xa0\x80"},
		{3, 1, ""},
		{1, 2, utfPrefix + `"�\t\u00a0"`},
		{2, 2, utfPrefix + `"�\ufffd"`},
		{3, 2, utfPrefix + `""`},
		{4, 2, utfPrefix + `""""`},
		{0, 3, fieldPrefix + `"01e+000"` + ` into unexported field "field\xff\x00" of type *int`},
		{0, 3, fieldPrefix + `"01e+000"` + " into unexported field field\xff\x00 of type int"},
		{2, 3, fieldPrefix + `"�\xe2\x80"` + " into unexported field unused of type <nil>"},
	}
	var input bytes.Buffer
	for i, c := range rows {
		if got := native(c); got != c.want {
			log.Fatalf("Go row %d got %q, want %q", i, got, c.want)
		}
		mode := 0
		if c.live {
			mode = 1
		}
		fmt.Fprint(&input, c.rune, " ", mode, " ", c.typeMode, " ", len(c.name))
		for _, b := range []byte(c.name + c.input) {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
	}
	got := check.LeanRows("godiff-json-legacy-string", len(rows), &input)
	for i, row := range got {
		expected := make([]string, 0, len(rows[i].want))
		for _, field := range rows[i].want {
			expected = append(expected, wire(field))
		}
		if want := strings.Join(expected, "|"); row != want {
			log.Fatalf("Lean row %d got %q, want %q", i, row, want)
		}
	}
	for _, m := range mutants {
		if strings.Split(got[m.row], "|")[m.column] == wire(m.value) {
			log.Fatalf("row %d field %d accepted incorrect output %q", m.row, m.column, m.value)
		}
	}
	log.Printf("%d independent Go and Lean rows rejected %d altered outputs", len(rows), len(mutants))
}

func native(c scenario) [4]string {
	var utf *json.InvalidUTF8Error
	var field *json.UnmarshalFieldError
	if c.live {
		types := []reflect.Type{nil, reflect.TypeFor[int](), reflect.TypeFor[*int]()}
		utf = &json.InvalidUTF8Error{S: c.input}
		field = &json.UnmarshalFieldError{
			Key: c.input, Field: reflect.StructField{Name: c.name}, Type: types[c.typeMode],
		}
	}
	return [4]string{json.Number(c.input).String(), json.Delim(c.rune).String(),
		observe(utf.Error), observe(field.Error)}
}

func observe(method func() string) (result string) {
	defer func() {
		if recovered := recover(); recovered != nil {
			if err, ok := recovered.(runtime.Error); !ok || !strings.Contains(err.Error(), "nil pointer") {
				panic(recovered)
			}
			result = "<panic>"
		}
	}()
	return method()
}

func wire(text string) string {
	if text == "<panic>" {
		return "panic"
	}
	octets := make([]string, 0, len(text))
	for _, octet := range []byte(text) {
		octets = append(octets, strconv.Itoa(int(octet)))
	}
	return strings.Join(octets, ",")
}
