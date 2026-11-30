package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Strict        bool
	Input, Expect string
}

func main() {
	file, err := os.CreateTemp("", "golean-url-parse-*")
	must(err)
	defer os.Remove(file.Name())
	out := bufio.NewWriter(file)
	enc := gob.NewEncoder(out)
	compare := func(label string, cases []fixture) {
		var input bytes.Buffer
		for _, c := range cases {
			strict := 0
			if c.Strict {
				strict = 1
			}
			fmt.Fprint(&input, strict)
			for j := 0; j < len(c.Input); j++ {
				fmt.Fprint(&input, " ", c.Input[j])
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-net-url-parse-url", len(cases), &input) {
			c := cases[i]
			c.Expect = got
			must(enc.Encode(c))
		}
		fmt.Printf("%s: %d URL rows recorded\n", label, len(cases))
	}
	prefixes := []string{"", "/", "//", "///", "http:", "HTTP+2:", ":", "bad_scheme:", "1:"}
	bodies := []string{"", "*", "foo/bar", "host:1,host:2", "user:p@[::1%25eth0]", "%", "a%2f", "\x00", "\xff"}
	tails := []string{"", "?", "??", "?x=a?y", "#", "#%", "#x%2f", "#\x00", "?x#?"}
	var edges []fixture
	for _, strict := range []bool{false, true} {
		for _, p := range prefixes {
			for _, body := range bodies {
				for _, tail := range tails {
					edges = append(edges, fixture{Strict: strict, Input: p + body + tail})
				}
			}
		}
	}
	compare("boundaries", edges)

	parts := []string{"", "/", "//", ":", "@", "?", "#", "%", "é", "http", "%25", "%ff", "a", "*", "\x00", "\xff"}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		sample := func() string {
			var out strings.Builder
			for range rng.Intn(12) {
				if rng.Intn(4) == 0 {
					out.WriteByte(byte(rng.Uint32()))
				} else {
					out.WriteString(parts[rng.Intn(len(parts))])
				}
			}
			return out.String()
		}
		for block := range 4 {
			cases := make([]fixture, 5000)
			for i := range cases {
				body := sample()
				if i%3 != 0 {
					body = prefixes[rng.Intn(len(prefixes))] + body
				}
				if i%4 != 0 {
					body += tails[rng.Intn(len(tails))]
				}
				cases[i] = fixture{Strict: block%2 == 0, Input: body}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), cases)
		}
	}
	must(out.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_NET_URL_PARSE", file.Name()))
	const hostFixture = "difftest/net/url/parse-host/testdata/host_test.go"
	const parseFixture = "difftest/net/url/parse-url/testdata/parse_test.go"
	must(check.TestInPackage("net/url", "TestGoLeanParseURL", parseFixture, hostFixture))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
