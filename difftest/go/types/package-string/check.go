package main

import (
	"fmt"
	"go/types"
	"log"
	"math/rand/v2"
	"runtime"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func observe(pkg *types.Package) (out string) {
	defer func() {
		if raised := recover(); raised != nil {
			if _, ok := raised.(runtime.Error); !ok || pkg != nil {
				panic(raised)
			}
			out = "panic"
		}
	}()
	text := pkg.String()
	bytes := make([]string, len(text))
	for i := range len(text) {
		bytes[i] = strconv.Itoa(int(text[i]))
	}
	return strings.Join(bytes, ",")
}

func main() {
	var input strings.Builder
	var wants []string
	add := func(pkg *types.Package) {
		if pkg == nil {
			fmt.Fprintln(&input, -1)
		} else {
			name, path := pkg.Name(), pkg.Path()
			fmt.Fprint(&input, len(name))
			for _, text := range []string{name, path} {
				for i := range len(text) {
					fmt.Fprintf(&input, " %d", text[i])
				}
			}
			fmt.Fprintln(&input)
		}
		wants = append(wants, observe(pkg))
	}
	add(nil)
	add(new(types.Package))
	catalog := []string{
		"", "fmt", "example.com/part", "a\x00\n\t\"\\", "例/パッケージ",
		"\u00a0\u2028\u2029\ufeff", "�🌍", "\xff\x80", "\xc0\xaf",
		"\xf0\x9f\x8c", "\xed\xa0\x80", "\x7f",
	}
	for _, name := range catalog {
		for _, path := range catalog {
			add(types.NewPackage(path, name))
		}
	}
	for b := range 256 {
		raw := string([]byte{byte(b)})
		add(types.NewPackage(raw, "package"))
		add(types.NewPackage("path", raw))
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		randomBytes := func() string {
			data := make([]byte, random.IntN(33))
			for i := range data {
				data[i] = byte(random.Uint64())
			}
			return string(data)
		}
		for i := range 20000 {
			name, path := randomBytes(), randomBytes()
			if i%8 == 0 {
				path = name
			}
			add(types.NewPackage(path, name))
		}
	}

	rows := strings.Split(strings.TrimSuffix(input.String(), "\n"), "\n")
	for i, got := range check.LeanRows("godiff-go-types-package-string", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			log.Fatalf("case %d [%s]: Lean returned %q, want %q", i, rows[i], got, wants[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d go/types.Package.String profiles.\n", len(wants))
}
