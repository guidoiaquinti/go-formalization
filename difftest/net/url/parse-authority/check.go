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
	Strict                 bool
	Scheme, Auth, Expected string
}

func main() {
	file, err := os.CreateTemp("", "golean-url-parse-authority-*")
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
			for _, field := range []string{c.Scheme, c.Auth} {
				for j := 0; j < len(field); j++ {
					fmt.Fprint(&input, " ", field[j])
				}
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-net-url-parse-authority", len(cases), &input) {
			c := cases[i]
			c.Expected = got
			must(enc.Encode(c))
		}
		fmt.Printf("%s: %d authority rows recorded\n", label, len(cases))
	}
	schemes := []string{"http", "https", "other", "", "HTTP"}
	hosts := []string{"", "host", "host:0", "host:x", "a:1,b:2", "h%25", "a/b", "h%ff",
		"[::1]", "[::1", "[::1%25eth0]:80", "[127.0.0.1]", "[::ffff:192.0.2.1]", "[g::1]", "\xff"}
	creds := []string{"", "@", "a@", ":@", "a:@", ":b@", "a:b:c@", "a@b@", "a%40b:%3A@",
		"?@", "a%:b@", "a:b%@", "a%:b%@", "a+z:p+w@", "\xff@", "aé@", "%%@"}
	var edges []fixture
	for _, strict := range []bool{false, true} {
		for _, scheme := range schemes {
			for _, host := range hosts {
				for _, user := range creds {
					edges = append(edges, fixture{Strict: strict, Scheme: scheme, Auth: user + host})
				}
			}
		}
	}
	compare("boundaries", edges)

	parts := []string{"", "@", ":", "%", "?", "!", "a", "é", "%ff", "%40", "%3a", "\x00", "\xff"}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		sample := func() string {
			var out strings.Builder
			for range rng.Intn(8) {
				if rng.Intn(3) == 0 {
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
				user, host := sample(), sample()
				if i%2 == 0 {
					host = hosts[rng.Intn(len(hosts))]
				}
				if i%3 == 0 {
					user = creds[rng.Intn(len(creds))]
				} else {
					user += "@"
				}
				cases[i] = fixture{Strict: block%2 == 0, Scheme: schemes[rng.Intn(len(schemes))], Auth: user + host}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), cases)
		}
	}
	must(out.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_URL_PARSE_AUTHORITY", file.Name()))
	const fixtureDir = "difftest/net/url/parse-authority/testdata/"
	const hostFixture = "difftest/net/url/parse-host/testdata/host_test.go"
	must(check.TestInPackage("net/url", "TestGoLeanParseAuthority", fixtureDir+"authority_test.go", hostFixture))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
