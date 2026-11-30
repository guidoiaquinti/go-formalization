package main

import (
	"bytes"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"fmt"
	"log"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func field[T any](opts json.Options, getter func(T) json.Options, render func(T) string) string {
	v, ok := json.GetOption(opts, getter)
	if !ok {
		return "-"
	}
	return render(v)
}

func main() {
	var wire bytes.Buffer
	var want []string
	options := []json.Options{
		nil, json.Deterministic(false), json.Deterministic(true),
		jsontext.WithIndent(" "), jsontext.WithIndent("\t"), jsontext.WithIndentPrefix(" "),
		jsontext.Multiline(false),
		json.JoinOptions(json.Deterministic(true), jsontext.WithIndent("\t")),
	}
	asByte := func(s string) string {
		if len(s) != 1 {
			log.Fatalf("unexpected option bytes %q", s)
		}
		return strconv.Itoa(int(s[0]))
	}
	var visit func([]int)
	visit = func(codes []int) {
		fmt.Fprint(&wire, 0)
		det, multi, indent, prefix := "-", "-", "-", "-"
		sources := make([]json.Options, len(codes))
		for i, code := range codes {
			fmt.Fprint(&wire, " ", code)
			sources[i] = options[code]
			switch code {
			case 1:
				det = "false"
			case 2:
				det = "true"
			case 3:
				multi, indent = "true", "32"
			case 4:
				multi, indent = "true", "9"
			case 5:
				multi, prefix = "true", "32"
			case 6:
				multi = "false"
			case 7:
				det, multi, indent = "true", "true", "9"
			}
		}
		fmt.Fprintln(&wire)
		got := json.JoinOptions(sources...)
		expected := fmt.Sprint(det, " ", multi, " ", indent, " ", prefix)
		actual := fmt.Sprint(
			field(got, json.Deterministic, strconv.FormatBool), " ",
			field(got, jsontext.Multiline, strconv.FormatBool), " ",
			field(got, jsontext.WithIndent, asByte), " ",
			field(got, jsontext.WithIndentPrefix, asByte),
		)
		if actual != expected {
			log.Fatalf("sources %v: Go %q, want %q", codes, actual, expected)
		}
		want = append(want, expected)
		if len(codes) < 4 {
			for code := range options {
				visit(append(codes, code))
			}
		}
	}
	visit(nil)
	for i, got := range check.LeanRows("godiff-json-v2-join-options", len(want), &wire) {
		if got != want[i] {
			log.Fatalf("fixture %d: Lean %q, want %q", i, got, want[i])
		}
	}
	fmt.Printf("%d JoinOptions cases passed\n", len(want))
}
