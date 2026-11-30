package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"net/netip"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Strict             bool
	Scheme, Host, Want string
}

func main() {
	file, err := os.CreateTemp("", "golean-url-parse-host-*")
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
			fmt.Fprint(&input, strict, " ", len(c.Scheme))
			for _, field := range []string{c.Scheme, c.Host} {
				for j := 0; j < len(field); j++ {
					fmt.Fprint(&input, " ", field[j])
				}
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-net-url-parse-host", len(cases), &input) {
			c := cases[i]
			c.Want = got
			must(enc.Encode(c))
		}
		fmt.Printf("%s: %d Lean host results recorded\n", label, len(cases))
	}

	schemes := []string{"http", "https", "postgres", "", "HTTP"}
	edges := []string{"", "host", "a:", "a:0", "a:65536", "a:x", "a:1,b:2", "a::1", "::1", "%",
		"x%25", "x%FF", "x%00", "a/b", "\x00", "\xff", "x[::1]", "[::1", "[::1]]", "[[::1]",
		"[]", "[127.0.0.1]", "[::ffff:192.0.2.1]:", "[::]:9", "[fe80::1%25en0]:42", "[::%25]",
		"[::1%25%20]", "[::1%25%0A]", "[::1%2f]", "[::1]:x", "[::1]%25", "[::g%25en0]"}
	var boundaries []fixture
	for _, strict := range []bool{false, true} {
		for _, scheme := range schemes {
			for _, host := range edges {
				boundaries = append(boundaries, fixture{Strict: strict, Scheme: scheme, Host: host})
			}
		}
	}
	compare("boundaries", boundaries)

	ports := []string{"", ":", ":1", ":65536", ":abc", ":1:2", ":%31", "%25"}
	zones := []string{"", "%25en0", "%25", "%25%20", "%25%ff", "%25%0A", "%2f"}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		sample := func(i int) string {
			var address [16]byte
			_, _ = rng.Read(address[:])
			raw := make([]byte, rng.Intn(16))
			_, _ = rng.Read(raw)
			port := ports[rng.Intn(len(ports))]
			switch i % 6 {
			case 0:
				return string(raw)
			case 1:
				return edges[rng.Intn(len(edges))] + string(raw)
			case 2:
				return "[" + netip.AddrFrom16(address).String() + zones[rng.Intn(len(zones))] + "]" + port
			case 3:
				return "[" + string(raw) + "]" + port
			case 4:
				return fmt.Sprintf("a:%d,b%s", rng.Intn(100000), port)
			default:
				return netip.AddrFrom4([4]byte(address[:4])).String() + port
			}
		}
		for block := range 4 {
			cases := make([]fixture, 5000)
			for i := range cases {
				cases[i] = fixture{Strict: block%2 == 0, Scheme: schemes[rng.Intn(len(schemes))], Host: sample(i)}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), cases)
		}
	}

	must(out.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_URL_PARSE_HOST_CASES", file.Name()))
	must(check.TestInPackage("net/url", "TestGoLeanParseHost", "difftest/net/url/parse-host/testdata/host_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
