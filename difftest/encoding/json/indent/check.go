package main

import (
	"bytes"
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func render(status, value string) string {
	fields := make([]string, len(value))
	for i, b := range []byte(value) {
		fields[i] = strconv.Itoa(int(b))
	}
	return status + " " + strings.Join(fields, ",")
}

func main() {
	var wire bytes.Buffer
	var want []string
	add := func(source, prefix, indent, body, trailing string, valid bool) {
		dst := bytes.NewBufferString("P:")
		err := json.Indent(dst, []byte(source), prefix, indent)
		formatted := []byte(body)
		if strings.Trim(prefix+indent, " \t") == "" {
			var formatErr error
			formatted, formatErr = jsontext.AppendFormat(nil, []byte(source),
				json.ReportErrorsWithLegacySemantics(true), jsontext.AllowDuplicateNames(true),
				jsontext.AllowInvalidUTF8(true), jsontext.PreserveRawStrings(true),
				jsontext.Multiline(true), jsontext.WithIndentPrefix(prefix), jsontext.WithIndent(indent))
			if (formatErr == nil) != valid || valid && string(formatted) != body {
				log.Fatalf("source %q: formatter %q, %v, expected body %q", source, formatted, formatErr, body)
			}
		}
		flag, status, expected := 0, "error", "P:"
		if valid {
			flag, status, expected = 1, "ok", "P:"+body+trailing
			if err != nil {
				log.Fatalf("source %q: unexpected error %v", source, err)
			}
		} else {
			var syntax *json.SyntaxError
			if !errors.As(err, &syntax) {
				log.Fatalf("source %q: got error %v, want syntax error", source, err)
			}
		}
		if dst.String() != expected {
			log.Fatalf("source %q: bytes %q, want %q", source, dst.String(), expected)
		}
		fmt.Fprint(&wire, flag, " ", len(source))
		for _, b := range []byte(source) {
			fmt.Fprint(&wire, " ", b)
		}
		if valid {
			for _, b := range formatted {
				fmt.Fprint(&wire, " ", b)
			}
		}
		fmt.Fprintln(&wire)
		want = append(want, render(status, expected))
	}
	add(" \nnull\t\r\n", "P", "I", "null", "\t\r\n", true)
	add("[[1]]\n", ".", "-", "[\n.-[\n.--1\n.-]\n.]", "\n", true)
	add("[1,2]", "é", "\n!", "[\né\n!1,\né\n!2\né]", "", true)
	add(" [1,] \r", "P", "I", "", "", false)
	add("", "", " ", "", "", false)
	add(`{"k":"\u0061","\u006b":"\/"}`, "", " ", "{\n \"k\": \"\\u0061\",\n \"\\u006b\": \"\\/\"\n}", "", true)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 20_000 {
			value := strconv.FormatInt(int64(rng.Uint64()), 10)
			lead := []string{"", " ", "\n\t"}[rng.Intn(3)]
			trail := []string{"", " ", "\r\n\t"}[rng.Intn(3)]
			prefix := []string{"", " ", ">"}[rng.Intn(3)]
			indent := []string{"", "  ", "\t", "|"}[rng.Intn(4)]
			switch rng.Intn(4) {
			case 0:
				add(lead+value+trail, prefix, indent, value, trail, true)
			case 1:
				add(lead+"["+value+", null]"+trail, prefix, indent,
					"[\n"+prefix+indent+value+",\n"+prefix+indent+"null\n"+prefix+"]", trail, true)
			case 2:
				add(lead+"["+value+",]"+trail, prefix, indent, "", "", false)
			case 3:
				add(lead+value+" null"+trail, prefix, indent, "", "", false)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-json-indent", len(want), &wire) {
		if got != want[i] {
			log.Fatalf("fixture %d: Lean %q, want %q", i, got, want[i])
		}
	}
	fmt.Printf("%d encoding/json.Indent cases passed\n", len(want))
}
