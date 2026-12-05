package main

import (
	"bytes"
	"flag"
	"fmt"
	"log"
	"math/rand/v2"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func show(data []byte) string {
	xs := make([]string, len(data))
	for i, b := range data {
		xs[i] = strconv.Itoa(int(b))
	}
	return "[" + strings.Join(xs, ",") + "]"
}

func showSlice(data []byte) string {
	if data == nil {
		return "nil"
	}
	return show(data)
}

func observe(f func() string) (output string) {
	defer func() {
		if p := recover(); p != nil {
			if _, ok := p.(runtime.Error); !ok || !strings.Contains(fmt.Sprint(p), "invalid memory address") {
				panic(p)
			}
			output = "panic"
		}
	}()
	return f()
}

func main() {
	contract := flag.Bool("contract", false, "check whether quoted invalid UTF-8 produces a compilable regexp")
	flag.Parse()
	if *contract {
		raw := "x\xff.y"
		quoted := regexp.QuoteMeta(raw)
		compiles, err := regexp.Compile(quoted)
		fmt.Printf("QuoteMeta(%q) = %q; Compile error = %v\n", raw, quoted, err)
		if err != nil || !compiles.MatchString(raw) {
			log.Fatal("QuoteMeta did not produce a regular expression matching the original string")
		}
		return
	}
	var input strings.Builder
	var expected, fixtures []string
	appendCase := func(mode, capacity, length int, expr string, raw []byte) {
		const meta = `\.+*?()|[]{}^$`
		var want strings.Builder
		for _, b := range raw {
			if strings.ContainsRune(meta, rune(b)) {
				want.WriteByte('\\')
			}
			want.WriteByte(b)
		}
		quoted := regexp.QuoteMeta(string(raw))
		if quoted != want.String() {
			log.Fatalf("QuoteMeta(%q) = %q, want %q", raw, quoted, want.String())
		}
		if utf8.Valid(raw) {
			literal, err := regexp.Compile(`\A` + quoted + `\z`)
			if err != nil || !literal.Match(raw) {
				log.Fatalf("quoted valid text %q did not compile and match: %v", raw, err)
			}
		}

		var re *regexp.Regexp
		stored := expr
		switch mode {
		case 0:
			re, stored = new(regexp.Regexp), ""
		case 1:
		case 2:
			re = regexp.MustCompile(expr)
		case 3:
			re = regexp.MustCompilePOSIX(expr)
		case 4:
			re = regexp.MustCompile(expr)
			re.Longest()
		}
		var backing []byte
		if capacity >= 0 {
			backing = make([]byte, capacity)
			for i := range backing {
				backing[i] = byte(i + 240)
			}
		}
		prefix := backing[:length]
		saved := bytes.Clone(prefix)
		stringResult := observe(func() string { return show([]byte(re.String())) })
		marshalled := observe(func() string {
			data, err := re.MarshalText()
			if err != nil {
				log.Fatal(err)
			}
			return showSlice(data) + " 0"
		})
		appended := observe(func() string {
			data, err := re.AppendText(prefix)
			if err != nil {
				log.Fatal(err)
			}
			reused := 0
			if capacity > 0 && cap(data) > 0 && &backing[0] == &data[:cap(data)][0] {
				reused = 1
			}
			return fmt.Sprintf("%s %d", showSlice(data), reused)
		})
		if mode == 1 {
			if stringResult != "panic" || marshalled != "panic" || appended != "panic" {
				log.Fatal("nil regexp methods did not panic")
			}
		} else {
			wantAppended := append(bytes.Clone(saved), stored...)
			if len(wantAppended) == 0 && capacity >= 0 {
				wantAppended = []byte{}
			}
			reuse := 0
			if capacity > 0 && len(wantAppended) <= capacity {
				reuse = 1
			}
			if stringResult != show([]byte(stored)) || marshalled != showSlice(append([]byte(nil), stored...))+" 0" ||
				appended != fmt.Sprintf("%s %d", showSlice(wantAppended), reuse) {
				log.Fatalf("expression %q mode %d: unexpected text %q / %q / %q", expr, mode, stringResult, marshalled, appended)
			}
		}
		if !bytes.Equal(prefix, saved) {
			log.Fatal("AppendText mutated the prefix")
		}
		var row strings.Builder
		fmt.Fprintf(&row, "%d %d %d %d", mode, capacity, length, len(expr))
		for _, b := range []byte(expr) {
			fmt.Fprintf(&row, " %d", b)
		}
		for _, b := range raw {
			fmt.Fprintf(&row, " %d", b)
		}
		fixtures = append(fixtures, row.String())
		fmt.Fprintln(&input, row.String())
		expected = append(expected, show([]byte(quoted))+" | "+stringResult+" | "+appended+" | "+marshalled)
	}
	patterns := []string{"", "a|ab", "(ab)*", "[a-z]", "a{2,4}", "^.$", "é", "a\\.b"}
	for mode := range 5 {
		for _, expr := range patterns {
			for _, capacity := range []int{-1, 0, 1, 16} {
				appendCase(mode, capacity, max(0, capacity-2), expr, []byte(`\.+*?()|[]{}^$`))
			}
		}
	}
	for i := range 256 {
		appendCase(2, 8, 2, "a", []byte{byte(i)})
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for i := range 20000 {
			capacity := random.IntN(42) - 1
			raw := make([]byte, random.IntN(33))
			for j := range raw {
				raw[j] = byte(random.Uint32())
				if i%2 == 0 {
					raw[j] &= 127
				}
			}
			expr := patterns[random.IntN(len(patterns))]
			if i%3 == 0 {
				expr = fmt.Sprintf("a{%d}%s", random.IntN(15), expr)
			}
			appendCase(random.IntN(5), capacity, random.IntN(max(capacity, 0)+1), expr, raw)
		}
	}
	for i, got := range check.LeanRows("godiff-regexp-text", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("case %d (%s): Lean %q, Go %q", i, fixtures[i], got, expected[i])
		}
	}
	fmt.Printf("%d deterministic regexp text fixtures matched for all four declarations\n", len(expected))
}
