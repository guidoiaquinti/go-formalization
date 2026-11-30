package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"net/url"
	"os"
	"path"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Path, Raw, WantPath, WantRaw, Escape string
	Elements                             []string
	Invalid                              bool
}

// expected uses the public slash-only path and URL primitives for the
// constituent operations. It computes the field update on the original state.
func expected(c fixture) fixture {
	base := (&url.URL{Path: c.Path, RawPath: c.Raw}).EscapedPath()
	rooted := strings.HasPrefix(base, "/")
	if !rooted {
		base = "/" + base
	}
	joined := path.Join(append([]string{base}, c.Elements...)...)
	if !rooted {
		joined = strings.TrimPrefix(joined, "/")
	}
	last := base
	if len(c.Elements) > 0 {
		last = c.Elements[len(c.Elements)-1]
	}
	if strings.HasSuffix(last, "/") && !strings.HasSuffix(joined, "/") {
		joined += "/"
	}
	var err error
	c.WantPath, err = url.PathUnescape(joined)
	if err != nil {
		c.Invalid = true
		c.Escape = string(err.(url.EscapeError))
		c.WantPath, c.WantRaw = c.Path, c.Raw
		return c
	}
	canonical := (&url.URL{Path: c.WantPath}).EscapedPath()
	if c.WantPath == "*" {
		canonical = "%2A"
	}
	if canonical != joined {
		c.WantRaw = joined
	}
	return c
}

func wire(path string) string {
	out := make([]string, len(path))
	for i := range out {
		out[i] = strconv.Itoa(int(path[i]))
	}
	return strings.Join(out, ",")
}

func main() {
	file, err := os.CreateTemp("", "golean-url-join-path-*")
	must(err)
	defer os.Remove(file.Name())
	out := bufio.NewWriter(file)
	enc := gob.NewEncoder(out)
	compare := func(label string, cases []fixture) {
		var input bytes.Buffer
		for _, c := range cases {
			must(enc.Encode(c))
			for i, field := range append([]string{c.Path, c.Raw}, c.Elements...) {
				if i != 0 {
					fmt.Fprint(&input, " ")
				}
				fmt.Fprint(&input, len(field))
				for j := 0; j < len(field); j++ {
					fmt.Fprint(&input, " ", field[j])
				}
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-net-url-join-path", len(cases), &input) {
			c := cases[i]
			status := "ok"
			if c.Invalid {
				status = "escape:" + wire(c.Escape)
			}
			want := strings.Join([]string{status, wire(c.WantPath), wire(c.WantRaw), wire(c.WantPath), wire(c.WantRaw)}, "|")
			if got != want {
				log.Fatalf("%s row %d path=%q raw=%q elements=%q got %q want %q", label, i, c.Path, c.Raw, c.Elements, got, want)
			}
		}
		fmt.Printf("%s: %d cases agree with Lean\n", label, len(cases))
	}

	paths := [][2]string{{"", ""}, {"*", ""}, {"/", ""}, {"/a", ""}, {"/a", "/%61"}, {"a//b/", "a//%62/"}, {"/a", "/%G1"}, {"a?b", ""}, {"\xff", "%ff"}, {"/ab/..", ""}}
	elements := [][]string{nil, {""}, {"."}, {".."}, {"../../a"}, {"/a//b/"}, {"b//"}, {"%"}, {"%ff", "%2e"}, {"b", "", "../"}, {"%2f"}, {"\xff"}, {"%2A"}}
	var edges []fixture
	for _, p := range paths {
		for _, elems := range elements {
			edges = append(edges, expected(fixture{Path: p[0], Raw: p[1], Elements: elems}))
		}
	}
	compare("boundaries", edges)

	words := []string{"", "*", "/", "//", ".", "..", "%", "/%2f", "%ff", "%61", "a/", "a/../b", "?", "\x00", "\xff"}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		sample := func() string {
			if rng.Intn(3) == 0 {
				raw := make([]byte, rng.Intn(12))
				_, _ = rng.Read(raw)
				return string(raw)
			}
			return words[rng.Intn(len(words))]
		}
		for block := range 4 {
			cases := make([]fixture, 5000)
			for i := range cases {
				parts := make([]string, rng.Intn(6))
				for j := range parts {
					parts[j] = sample()
				}
				p, raw := sample(), sample()
				if i%8 == 0 {
					base := paths[rng.Intn(len(paths))]
					p, raw = base[0], base[1]
				}
				cases[i] = expected(fixture{Path: p, Raw: raw, Elements: parts})
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), cases)
		}
	}

	must(out.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_URL_JOIN_PATH_CASES", file.Name()))
	must(check.TestInPackage("net/url", "TestGoLeanJoinPath", "difftest/net/url/join-path/testdata/join_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
