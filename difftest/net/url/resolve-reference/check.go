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

type urlFields struct {
	Tag                                                 int
	Scheme, Opaque, User, Password, Host, Path, RawPath string
	RawQuery, Fragment, RawFragment                     string
}

type fixture struct {
	Strict        bool
	Base, Ref     urlFields
	Input, Expect string
}

func writeURL(out *bytes.Buffer, u urlFields) {
	fmt.Fprint(out, " ", u.Tag)
	if u.Tag == 0 {
		return
	}
	password := u.Password
	if (u.Tag-1)/4 != 2 {
		password = ""
	}
	for _, field := range []string{u.Scheme, u.Opaque, u.User, password, u.Host, u.Path, u.RawPath, u.RawQuery, u.Fragment, u.RawFragment} {
		fmt.Fprint(out, " ", len(field))
		for i := range len(field) {
			fmt.Fprint(out, " ", field[i])
		}
	}
}

func main() {
	file, err := os.CreateTemp("", "golean-url-reference-*")
	must(err)
	defer os.Remove(file.Name())
	out := bufio.NewWriter(file)
	enc := gob.NewEncoder(out)
	compare := func(label string, cases []fixture) {
		var input bytes.Buffer
		for _, c := range cases {
			flag := 0
			if c.Strict {
				flag = 1
			}
			fmt.Fprint(&input, flag)
			writeURL(&input, c.Base)
			writeURL(&input, c.Ref)
			for j := range len(c.Input) {
				fmt.Fprint(&input, " ", c.Input[j])
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-net-url-resolve-reference", len(cases), &input) {
			c := cases[i]
			c.Expect = got
			must(enc.Encode(c))
		}
		fmt.Printf("%s: %d URL reference rows recorded\n", label, len(cases))
	}
	profiles := []urlFields{
		{}, {Tag: 1},
		{Tag: 11, Scheme: "https", Host: "host", User: "name", Password: "pw", Path: "/x/a", RawQuery: "base=1", Fragment: "x/", RawFragment: "x%2f"},
		{Tag: 7, User: "u", Host: "peer", Path: "/a/b/../c", RawPath: "/%61/b/../c"},
		{Tag: 1, Scheme: "x", Opaque: "opaque", Path: "/a", RawPath: "/%61", RawQuery: "q", Fragment: "z"},
		{Tag: 1, Opaque: "opaque", Path: "a", RawPath: "%61"},
		{Tag: 1, Path: "/foo", RawPath: "/%G1", RawQuery: "new"},
		{Tag: 3, RawFragment: "raw"},
		{Tag: 2, Fragment: "fragment", RawFragment: "bad"},
		{Tag: 1, Path: "*"}, {Tag: 1, Path: "../"}, {Tag: 1, Path: "\xff/%"},
	}
	rawInputs := []string{"", "a", "../", "#f", "#%", "?", "?query", "//host/x", "///host/x", "x:opaque",
		"x:/a/.", "HTTP://a:1,b:2", "https://u:p@[::1]/", "%", "\x00", "\xff", "/%2e/%2f"}
	var edges []fixture
	for _, strict := range []bool{false, true} {
		for _, base := range profiles {
			for _, ref := range profiles {
				for _, raw := range rawInputs {
					edges = append(edges, fixture{strict, base, ref, raw, ""})
				}
			}
		}
	}
	compare("boundaries", edges)

	parts := []string{"", "/", "//", ":", "@", "?", "#", "%", "é", "http", "%25", "%ff",
		"a", "*", "\x00", "\xff", "..", "."}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		sample := func() string {
			var out strings.Builder
			for range rng.Intn(10) {
				if rng.Intn(4) == 0 {
					out.WriteByte(byte(rng.Uint32()))
				} else {
					out.WriteString(parts[rng.Intn(len(parts))])
				}
			}
			return out.String()
		}
		genURL := func() urlFields {
			if rng.Intn(4) == 0 {
				return profiles[rng.Intn(len(profiles))]
			}
			u := urlFields{Tag: 1 + rng.Intn(12), User: sample(), Password: sample()}
			fields := []*string{&u.Scheme, &u.Opaque, &u.Host, &u.Path, &u.RawPath, &u.RawQuery, &u.Fragment, &u.RawFragment}
			for _, field := range fields {
				if rng.Intn(3) == 0 {
					*field = sample()
				}
			}
			return u
		}
		for block := range 4 {
			cases := make([]fixture, 5000)
			for i := range cases {
				raw := sample()
				if i%3 == 0 {
					raw = rawInputs[rng.Intn(len(rawInputs))] + raw
				}
				cases[i] = fixture{block%2 == 0, genURL(), genURL(), raw, ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), cases)
		}
	}
	must(out.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_NET_URL_REFERENCE", file.Name()))
	const hostFixture = "difftest/net/url/parse-host/testdata/host_test.go"
	const parseFixture = "difftest/net/url/parse-url/testdata/parse_test.go"
	const refFixture = "difftest/net/url/resolve-reference/testdata/reference_test.go"
	must(check.TestInPackage("net/url", "TestGoLeanResolveReference", refFixture, parseFixture, hostFixture))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
