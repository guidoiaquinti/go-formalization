package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Base, Ref, Want string
}

// expected maintains a stack of output components, including empty ones
// that contribute separators when joined. A parent removes a component.
func expected(base, ref string) string {
	full := ref
	switch {
	case ref == "":
		full = base
	case ref[0] != '/':
		var directory string
		parts := strings.Split(base, "/")
		if len(parts) > 1 {
			directory = strings.Join(parts[:len(parts)-1], "/") + "/"
		}
		full = directory + ref
	}
	if full == "" {
		return ""
	}

	parts := strings.Split(full, "/")
	stack := make([]string, 0, len(parts))
	for _, part := range parts {
		switch part {
		case ".":
			if len(stack) == 0 {
				stack = append(stack, "")
			}
		case "..":
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
			if len(stack) == 1 && stack[0] == "" {
				stack = stack[:0]
			}
		default:
			stack = append(stack, part)
		}
	}
	last := parts[len(parts)-1]
	result := strings.Join(stack, "/")
	if last == "." || last == ".." {
		result += "/"
	}
	if !strings.HasPrefix(result, "/") {
		result = "/" + result
	}
	return result
}

func wire(path string) string {
	fields := make([]string, len(path))
	for i := range fields {
		fields[i] = strconv.Itoa(int(path[i]))
	}
	return "path:" + strings.Join(fields, ",")
}

func main() {
	file, err := os.CreateTemp("", "golean-resolve-path-*")
	must(err)
	defer os.Remove(file.Name())
	out := bufio.NewWriter(file)
	enc := gob.NewEncoder(out)
	compare := func(label string, cases []fixture) {
		var input bytes.Buffer
		for _, c := range cases {
			must(enc.Encode(c))
			fmt.Fprint(&input, len(c.Base))
			for _, s := range []string{c.Base, c.Ref} {
				for i := 0; i < len(s); i++ {
					fmt.Fprint(&input, " ", s[i])
				}
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-net-url-resolve-path", len(cases), &input) {
			if want := wire(cases[i].Want); got != want {
				c := cases[i]
				log.Fatalf("%s row %d base=%q ref=%q: Lean got %q, want %q", label, i, c.Base, c.Ref, got, want)
			}
		}
		fmt.Printf("%s: %d cases agree with Lean\n", label, len(cases))
	}

	paths := []string{"", "/", "//", "///", ".", "..", "./", "../", "a", "a/", "a/b", "/a/b", "a//b",
		"/a/b/..", "..//.", "a/../../b", "a/./b", "%2e/%2f", "/\x00/\xff", "/a/b/."}
	var edges []fixture
	for _, base := range paths {
		for _, ref := range paths {
			edges = append(edges, fixture{base, ref, expected(base, ref)})
		}
	}
	compare("boundaries", edges)

	segments := []string{"", ".", "..", "...", "a", "b", "%2e", "\x00", "\xff"}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		sample := func() string {
			parts := make([]string, rng.Intn(10))
			for i := range parts {
				if rng.Intn(3) == 0 {
					raw := make([]byte, rng.Intn(10))
					_, _ = rng.Read(raw)
					parts[i] = string(raw)
				} else {
					parts[i] = segments[rng.Intn(len(segments))]
				}
			}
			return strings.Join(parts, "/")
		}
		for block := range 4 {
			cases := make([]fixture, 5000)
			for i := range cases {
				base, ref := sample(), sample()
				cases[i] = fixture{base, ref, expected(base, ref)}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), cases)
		}
	}

	must(out.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_RESOLVE_PATH_CASES", file.Name()))
	must(check.TestInPackage("net/url", "TestGoLeanResolvePath", "difftest/net/url/resolve-path/testdata/resolve_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
