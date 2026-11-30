package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Pointer, Child, Token, Want string
	Stop, SecondStop            int
}

type expected struct {
	valid, contained       string
	parent, last, attached string
	full, early            []string
	unescaped, escaped     string
}

func main() {
	rows := []struct {
		fixture
		expected
		field       int
		alternative string
	}{
		{fixture{Pointer: "", Child: "x"}, expected{"1", "0", "", "", "/", nil, nil, "", "x"}, 1, "1"},
		{fixture{Pointer: "/a", Child: "/ab", Token: "~01", Stop: 1},
			expected{"1", "0", "", "a", "/a/~001", []string{"a"}, []string{"a"}, "~1", "/ab~001"}, 7, octets("/")},
		{fixture{Pointer: "/a", Child: "/a/", Token: "/~", Stop: 3},
			expected{"1", "1", "", "a", "/a/~1~0", []string{"a"}, []string{"a"}, "/~", "/a/~1~0"}, 4, octets("/a//~")},
		{fixture{Pointer: "//~0/~1/", Child: "//~0/~1/", Token: "\xc0\xaf/\xff", Stop: 2},
			expected{"1", "1", "//~0/~1", "", "//~0/~1//��~1�", []string{"", "~", "/", ""}, []string{"", "~"}, "\xc0\xaf/\xff", "//~0/~1/��~1�"}, 6, tokens([]string{"~", "/"})},
		{fixture{Pointer: "/�", Child: "/�/x", Token: "/~0", Stop: 1},
			expected{"1", "1", "", "�", "/�/~1~00", []string{"�"}, []string{"�"}, "/~", "/�/x~1~00"}, 0, "0"},
		{fixture{Pointer: "/\xff", Child: "/\xff/child", Token: "\xc2", Stop: 1},
			expected{"0", "1", "", "\xff", "/\xff/�", []string{"\xff"}, []string{"\xff"}, "\xc2", "/\xff/child�"}, 8, octets("/\xff/child\xc2")},
		{fixture{Pointer: "raw~1", Child: "raw~1/", Token: "~2", Stop: 1},
			expected{"0", "1", "", "raw/", "raw~1/~02", []string{"raw/"}, []string{"raw/"}, "~2", "raw~1/~02"}, 3, octets("raw~1")},
		{fixture{Pointer: "/~", Child: "/~", Token: "", Stop: 1},
			expected{"0", "1", "", "~", "/~/", []string{"~"}, []string{"~"}, "", "/~"}, 0, "1"},
		{fixture{Pointer: "/a//", Child: "/a//", Token: "λ", Stop: 0},
			expected{"1", "1", "/a/", "", "/a///λ", []string{"a", "", ""}, nil, "λ", "/a//λ"}, 2, octets("/a")},
		{fixture{Pointer: "/a//", Child: "/a//", Token: "λ", Stop: 5},
			expected{"1", "1", "/a/", "", "/a///λ", []string{"a", "", ""}, []string{"a", "", ""}, "λ", "/a//λ"}, 5, tokens([]string{"a"})},
		{fixture{Pointer: "/a//b/", Child: "/a//b/", Stop: 1, SecondStop: 2},
			expected{"1", "1", "/a//b", "", "/a//b//", []string{"a", "", "b", ""}, []string{"a"}, "", "/a//b/"}, 10, tokens([]string{"", "b", ""})},
		{fixture{Pointer: "/a/b", Child: "/a/b", Token: "~1", Stop: 2, SecondStop: 1},
			expected{"1", "1", "/a", "b", "/a/b/~01", []string{"a", "b"}, []string{"a", "b"}, "/", "/a/b~01"}, 9, tokens(nil)},
		{fixture{Pointer: "/a/", Child: "/a/", Stop: 2, SecondStop: 1},
			expected{"1", "1", "/a", "", "/a//", []string{"a", ""}, []string{"a", ""}, "", "/a/"}, 10, tokens([]string{""})},
		{fixture{Pointer: "/~1/~01", Child: "/~1/~01", Stop: 1, SecondStop: 2},
			expected{"1", "1", "/~1", "~1", "/~1/~01/", []string{"/", "~1"}, []string{"/"}, "", "/~1/~01"}, 10, tokens([]string{"/"})},
	}
	// The next three observations come from the same retained iterator.
	reentered := [][3][]string{
		{},
		{nil, {"a"}, nil},
		{},
		{nil, {"~", "/", ""}, nil},
		{nil, {"�"}, nil},
		{nil, {"\xff"}, nil},
		{nil, {"raw/"}, nil},
		{nil, {"~"}, nil},
		{nil, {"a", "", ""}, nil},
		{},
		{{"a", ""}, {"b", ""}, nil},
		{{"b"}, {"b"}, nil},
		{},
		{{"/", "~1"}, {"~1"}, nil},
	}

	f, err := os.CreateTemp("", "golean-jsontext-pointer-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var wire bytes.Buffer
	for i := range rows {
		r := &rows[i]
		e := r.expected
		r.Want = strings.Join([]string{e.valid, e.contained, octets(e.parent), octets(e.last), octets(e.attached), tokens(e.full), tokens(e.early), octets(e.unescaped), octets(e.escaped), tokens(reentered[i][0]), tokens(reentered[i][1]), tokens(reentered[i][2])}, "|")
		must(enc.Encode(r.fixture))
		fmt.Fprint(&wire, r.Stop, " ", r.SecondStop)
		for _, part := range []string{r.Pointer, r.Child, r.Token} {
			fmt.Fprint(&wire, " -2")
			for _, b := range []byte(part) {
				fmt.Fprint(&wire, " ", b)
			}
		}
		fmt.Fprintln(&wire)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_JSONTEXT_POINTER", f.Name()))
	const dir = "difftest/encoding/json/jsontext/pointer/"
	must(check.TestInPackage("encoding/json/jsontext", "TestGoLeanPointerIndependent", dir+"testdata/pointer_test.go", dir+"review/testdata/pointer_test.go"))
	for i, got := range check.LeanRows("godiff-jsontext-pointer", len(rows), &wire) {
		r := rows[i]
		if got != r.Want || strings.Split(got, "|")[r.field] == r.alternative {
			log.Fatalf("row %d: got %q, want %q, alternative field %d=%q", i, got, r.Want, r.field, r.alternative)
		}
	}
	log.Print("14 native and Lean literal rows rejected 14 alternatives")
}

func octets(s string) string {
	parts := make([]string, len(s))
	for i, b := range []byte(s) {
		parts[i] = strconv.Itoa(int(b))
	}
	return strings.Join(parts, ",")
}

func tokens(values []string) string {
	parts := make([]string, len(values))
	for i, v := range values {
		parts[i] = octets(v)
	}
	return strconv.Itoa(len(values)) + ":" + strings.Join(parts, ";")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
