package lazyregexp

import (
	"bytes"
	"fmt"
	"math/rand"
	"os"
	"reflect"
	"regexp"
	"regexp/syntax"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanLazyRegexpOperations(t *testing.T) {
	original := inTest
	defer func() { inTest = original }()
	var rows bytes.Buffer
	list := func(fields []string) string { return "[" + strings.Join(fields, ",") + "]" }
	wire := func(s string) string {
		fields := make([]string, len(s))
		for i := range len(s) {
			fields[i] = strconv.Itoa(int(s[i]))
		}
		return list(fields)
	}
	stringList := func(values []string) string {
		if values == nil {
			return "nil"
		}
		fields := make([]string, len(values))
		for i, value := range values {
			fields[i] = wire(value)
		}
		return list(fields)
	}
	optionalBytes := func(value []byte) string {
		if value == nil {
			return "nil"
		}
		return wire(string(value))
	}
	byteList := func(values [][]byte) string {
		if values == nil {
			return "nil"
		}
		fields := make([]string, len(values))
		for i, value := range values {
			fields[i] = optionalBytes(value)
		}
		return list(fields)
	}
	indexWire := func(values []int) string {
		if values == nil {
			return "nil"
		}
		fields := make([]string, len(values))
		for i, value := range values {
			fields[i] = strconv.Itoa(value)
		}
		return list(fields)
	}
	type compiled struct {
		re      *regexp.Regexp
		program *syntax.Prog
		names   []string
	}
	cache := make(map[string]compiled)
	observe := func(pattern, text, template string, n, order int) {
		t.Helper()
		entry, found := cache[pattern]
		if !found {
			tree, err := syntax.Parse(pattern, syntax.Perl)
			if err != nil {
				t.Fatal(err)
			}
			program, err := syntax.Compile(tree.Simplify())
			if err != nil {
				t.Fatal(err)
			}
			entry = compiled{regexp.MustCompile(pattern), program, tree.CapNames()}
			cache[pattern] = entry
		}
		inTest = order%2 == 0
		lazy := New(pattern)
		data, repl := []byte(text), []byte(template)
		r := entry.re
		observe := []func() (any, any, string){
			func() (any, any, string) { v := lazy.FindString(text); return v, r.FindString(text), wire(v) },
			func() (any, any, string) {
				v := lazy.FindAllString(text, n)
				return v, r.FindAllString(text, n), stringList(v)
			},
			func() (any, any, string) {
				v := lazy.FindStringSubmatch(text)
				return v, r.FindStringSubmatch(text), stringList(v)
			},
			func() (any, any, string) {
				v := lazy.FindStringSubmatchIndex(text)
				return v, r.FindStringSubmatchIndex(text), indexWire(v)
			},
			func() (any, any, string) { v := lazy.FindSubmatch(data); return v, r.FindSubmatch(data), byteList(v) },
			func() (any, any, string) {
				v := lazy.MatchString(text)
				return v, r.MatchString(text), strconv.FormatBool(v)
			},
			func() (any, any, string) {
				v := lazy.ReplaceAll(data, repl)
				return v, r.ReplaceAll(data, repl), optionalBytes(v)
			},
			func() (any, any, string) {
				v := lazy.ReplaceAllString(text, template)
				return v, r.ReplaceAllString(text, template), wire(v)
			},
			func() (any, any, string) { v := lazy.SubexpNames(); return v, r.SubexpNames(), stringList(v) },
		}
		output := make([]string, len(observe))
		for offset := range observe {
			i := (offset + order) % len(observe)
			got, want, rendered := observe[i]()
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("operation %d, pattern %q, input %q, template %q, n=%d: got %#v, want %#v", i, pattern, text, template, n, got, want)
			}
			output[i] = rendered
		}
		p := entry.program
		fmt.Fprintf(&rows, "%d %d %d %d %d %d %d", p.Start, p.StartCond(), p.NumCap, r.NumSubexp(), n, len(text), len(template))
		appendBytes := func(s string) {
			for i := range len(s) {
				fmt.Fprintf(&rows, " %d", s[i])
			}
		}
		appendBytes(text)
		appendBytes(template)
		for _, name := range entry.names {
			fmt.Fprintf(&rows, " %d", len(name))
			appendBytes(name)
		}
		for _, inst := range p.Inst {
			fmt.Fprintf(&rows, " %d %d %d %d", inst.Op, inst.Out, inst.Arg, len(inst.Rune))
			for _, r := range inst.Rune {
				fmt.Fprintf(&rows, " %d", r)
			}
		}
		fmt.Fprintf(&rows, "|%s\n", strings.Join(output, " "))
	}
	patterns := []string{"", "a", "^a$", "a|ab", "^(a)(b*)$", "(a)?(b*)", "(?P<n>a)?(b)",
		"(?P<n>a)|(?P<n>b)", "(a){0}", "(a*)*", `\b(a+)\b`, "(?i:k)", "([é�]+)", "(?s:.)", "(.*)b", "^$"}
	texts := []string{"", "a", "ab", "abb", "aaa", "a b", "a\nb", "éa", "kK", "\xff"}
	templates := []string{"", "x", "$0", "$1/$2", "${n}", "$n", "$$1", "$é", "\xff", "$1x", "${1}x", "$"}
	for i, pattern := range patterns {
		for j, text := range texts {
			observe(pattern, text, templates[(i+j)%len(templates)], j%5-2, i+j)
		}
	}
	characters := []string{"a", "b", "c", " ", "\n", "é", "K", "\xff"}
	for _, seed := range []int64{17, 103, 2027} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			var text strings.Builder
			for range random.Intn(15) {
				text.WriteString(characters[random.Intn(len(characters))])
			}
			observe(patterns[random.Intn(len(patterns))], text.String(), templates[random.Intn(len(templates))], random.Intn(9)-3, i)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_LAZYREGEXP_OPERATIONS_ROWS"), rows.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
}
