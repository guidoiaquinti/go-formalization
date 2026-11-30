package main

import (
	"fmt"
	"go/token"
	"go/types"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type cause struct{}

func (*cause) Error() string { return "typed nil" }

type badCause struct{}

func (*badCause) Error() string { panic("must propagate") }

func observe(f func() string) (result string) {
	defer func() {
		if recover() != nil {
			result = "panic"
		}
	}()
	return f()
}

func encode(prefix, text string) string {
	var b strings.Builder
	b.WriteString(prefix)
	for _, r := range text {
		fmt.Fprintf(&b, " %d", r)
	}
	return b.String()
}

func main() {
	fs := token.NewFileSet()
	f := fs.AddFile("raw.go", -1, 100)
	f.AddLine(10)
	f.AddLineColumnInfo(10, "mapped.go", 70, 0)
	plain := types.Error{Msg: "m"}
	noSet := types.Error{Pos: 1, Msg: "m"}
	mapped := types.Error{Fset: fs, Pos: f.Pos(11), Msg: "é", Soft: true}
	var nilArg *types.ArgumentError
	var typed error = (*cause)(nil)
	hard := &badCause{}
	arg := func(e *types.ArgumentError, identity string, want error) string {
		msg := observe(func() string { return encode("ok", e.Error()) })
		result := observe(func() string {
			if e.Unwrap() != want {
				return "changed identity"
			}
			return identity
		})
		return msg + "|" + result
	}
	cases := []struct {
		input, got, want, mutant string
	}{
		{"0 1 0 0 0 109", observe(func() string { return encode("ok", plain.Error()) }), encode("ok", "-: m"), encode("ok", "m")},
		{"0 0 0 0 0 109", observe(func() string { return encode("ok", noSet.Error()) }), "panic", encode("ok", "-: m")},
		{encode("0 1 70 0 9", "mapped.goé"), observe(func() string { return encode("ok", mapped.Error()) }), encode("ok", "mapped.go:70: é"), encode("ok", "mapped.go:70:0: é")},
		{encode("1 1 99 7 2", "typed nil"), arg(&types.ArgumentError{Index: 99, Err: typed}, "7", typed), encode("ok", "typed nil") + "|7", "panic|nil"},
		{"1 1 -1 9 3", arg(&types.ArgumentError{Index: -1, Err: hard}, "9", hard), "panic|9", "panic|panic"},
		{"1 1 0 5 0", arg(&types.ArgumentError{}, "nil", nil), "panic|nil", "ok|nil"},
		{"1 0 0 5 0", arg(nilArg, "nil", nil), "panic|panic", "panic|nil"},
	}
	var input strings.Builder
	for _, c := range cases {
		fmt.Fprintln(&input, c.input)
	}
	for i, value := range check.LeanRows("godiff-go-types-error-views", len(cases), strings.NewReader(input.String())) {
		c := cases[i]
		if value != c.want || c.got != c.want || c.got == c.mutant {
			log.Fatalf("fixture %d: Go %q, Lean %q, want %q", i, c.got, value, c.want)
		}
	}
	fmt.Println("Seven fixed Go and Lean error-view fixtures passed and distinguished seven changed outcomes.")
}
