package main

import (
	"bytes"
	"fmt"
	"html/template"
	"log"
	"math/rand"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type argument struct {
	Kind  int
	Word  int64
	Bytes string
}

type stringer struct {
	position int
	calls    *[]int
	text     string
	failure  bool
}

func (s *stringer) String() string {
	*s.calls = append(*s.calls, s.position)
	if s.failure {
		panic("fixture")
	}
	return s.text
}

func arguments(spec []argument, calls *[]int) []any {
	args := make([]any, len(spec))
	for i, arg := range spec {
		switch arg.Kind {
		case 0:
			args[i] = arg.Bytes
		case 1:
			args[i] = arg.Word
		case 2:
			args[i] = arg.Word == 1
		case 3:
			args[i] = nil
		case 4:
			text := arg.Bytes
			args[i] = &text
		case 5:
			args[i] = (*string)(nil)
		case 6, 7:
			args[i] = &stringer{position: i, calls: calls, text: arg.Bytes, failure: arg.Kind == 7}
		}
	}
	return args
}

func expected(spec []argument) (string, []int, []int) {
	var formatted strings.Builder
	kinds := make([]int, len(spec))
	var calls []int
	for i, arg := range spec {
		kind := arg.Kind
		if kind == 3 || kind == 4 {
			kind = 0
		}
		if i > 0 && kinds[i-1] != 0 && kind != 0 {
			formatted.WriteByte(' ')
		}
		kinds[i] = kind
		switch arg.Kind {
		case 0, 4:
			formatted.WriteString(arg.Bytes)
		case 1:
			formatted.WriteString(strconv.FormatInt(arg.Word, 10))
		case 2:
			formatted.WriteString(strconv.FormatBool(arg.Word == 1))
		case 3:
			formatted.WriteString("<no value>")
		case 5:
			formatted.WriteString("<nil>")
		case 6:
			calls = append(calls, i)
			formatted.WriteString(arg.Bytes)
		case 7:
			calls = append(calls, i)
			formatted.WriteString("%!v(PANIC=String method: fixture)")
		}
	}
	return formatted.String(), kinds, calls
}

func classify(value any, original argument, normalized int) bool {
	switch actual := value.(type) {
	case string:
		want := original.Bytes
		if original.Kind == 3 {
			want = "<no value>"
		}
		return normalized == 0 && actual == want
	case int64:
		return normalized == 1 && actual == original.Word
	case bool:
		return normalized == 2 && actual == (original.Word == 1)
	case *string:
		return normalized == 5 && actual == nil
	case *stringer:
		return normalized == original.Kind
	default:
		return false
	}
}

func joined(values []int) string {
	text := make([]string, len(values))
	for i, v := range values {
		text[i] = strconv.Itoa(v)
	}
	return strings.Join(text, ",")
}

func main() {
	sample := []argument{
		{Kind: 0, Bytes: "a&<\x00"}, {Kind: 1, Word: -63}, {Kind: 2, Word: 1},
		{Kind: 3}, {Kind: 4, Bytes: "="}, {Kind: 5}, {Kind: 6, Bytes: "é"},
		{Kind: 7}, {Kind: 0, Bytes: ""}, {Kind: 4, Bytes: "\xff\u2028"},
	}
	cases := [][]argument{nil}
	for _, first := range sample {
		cases = append(cases, []argument{first})
		for _, second := range sample {
			cases = append(cases, []argument{first, second})
			for _, third := range sample {
				cases = append(cases, []argument{first, second, third})
			}
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 20_000 {
			spec := make([]argument, random.Intn(8))
			for i := range spec {
				kind := random.Intn(8)
				spec[i].Kind = kind
				if kind == 1 {
					spec[i].Word = int64(random.Uint64())
				} else if kind == 2 {
					spec[i].Word = int64(random.Intn(2))
				} else if kind == 0 || kind == 4 || kind == 6 {
					raw := make([]byte, random.Intn(9))
					random.Read(raw)
					spec[i].Bytes = string(raw)
				}
			}
			cases = append(cases, spec)
		}
	}

	var input bytes.Buffer
	for _, spec := range cases {
		input.WriteByte('0')
		for _, arg := range spec {
			fmt.Fprintf(&input, " %d %d %d", arg.Kind, arg.Word, len(arg.Bytes))
			for i := range len(arg.Bytes) {
				fmt.Fprintf(&input, " %d", arg.Bytes[i])
			}
		}
		input.WriteByte('\n')
	}

	for i, lean := range check.LeanRows("godiff-html-template-variadic-escapers", len(cases), &input) {
		spec := cases[i]
		plain, kinds, trace := expected(spec)
		results := []string{template.HTMLEscapeString(plain), template.JSEscapeString(plain), url.QueryEscape(plain)}
		for j, escape := range []func(...any) string{template.HTMLEscaper, template.JSEscaper, template.URLQueryEscaper} {
			var calls []int
			args := arguments(spec, &calls)
			if observed := escape(args...); observed != results[j] || !slices.Equal(calls, trace) {
				log.Fatalf("case %+v, escaper %d: got %q with calls %v, want %q with calls %v",
					spec, j, observed, calls, results[j], trace)
			}
			for k, value := range args {
				if !classify(value, spec[k], kinds[k]) {
					log.Fatalf("case %+v, escaper %d: argument %d is %T", spec, j, k, value)
				}
			}
		}
		want := fmt.Sprintf("x%x|x%x|x%x|%s|%s", results[0], results[1], results[2], joined(kinds), joined(trace))
		if lean != want {
			log.Fatalf("case %+v: Lean got %q, want %q", spec, lean, want)
		}
	}
	fmt.Printf("%d variadic cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}
