package main

import (
	"bytes"
	"fmt"
	"log"
	"math/rand"
	"net/url"
	"path"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type input struct {
	base     string
	elements []string
}

func byteWire(s string) string {
	fields := make([]string, len(s))
	for i := range fields {
		fields[i] = strconv.Itoa(int(s[i]))
	}
	return strings.Join(fields, ",")
}

func outcome(result string, err error) string {
	switch e := err.(type) {
	case nil:
		return "ok:" + byteWire(result)
	case *url.Error:
		return "parse:" + byteWire(fmt.Sprintf("%q:%q:%T:%s", e.Op, e.URL, e.Err, e.Err))
	case url.EscapeError:
		return "escape:" + byteWire(string(e))
	default:
		log.Fatalf("unexpected JoinPath error type %T", err)
		return ""
	}
}

func parsedInput(c input) (int, []string, string) {
	u, err := url.Parse(c.base)
	if err != nil {
		e, ok := err.(*url.Error)
		if !ok {
			log.Fatalf("unexpected Parse error type %T", err)
		}
		detail := fmt.Sprintf("%q:%q:%T:%s", e.Op, e.URL, e.Err, e.Err)
		return 0, []string{detail}, outcome("", e)
	}
	var user, password string
	kind := 0
	if u.User != nil {
		kind = 1
		user = u.User.Username()
		var present bool
		if password, present = u.User.Password(); present {
			kind = 2
		}
	}
	status := 1 + 4*kind
	if u.OmitHost {
		status++
	}
	if u.ForceQuery {
		status += 2
	}

	base := u.EscapedPath()
	rooted := strings.HasPrefix(base, "/")
	if !rooted {
		base = "/" + base
	}
	joined := path.Join(append([]string{base}, c.elements...)...)
	if !rooted {
		joined = strings.TrimPrefix(joined, "/")
	}
	last := base
	if len(c.elements) > 0 {
		last = c.elements[len(c.elements)-1]
	}
	if strings.HasSuffix(last, "/") && !strings.HasSuffix(joined, "/") {
		joined += "/"
	}
	if _, escapeErr := url.PathUnescape(joined); escapeErr != nil {
		err = escapeErr
	}
	var rendered string
	if err == nil {
		rendered = u.JoinPath(c.elements...).String()
	}
	return status, []string{u.Scheme, u.Opaque, user, password, u.Host, u.Path, u.RawPath, u.RawQuery, u.Fragment, u.RawFragment}, outcome(rendered, err)
}

func compare(label string, cases []input) {
	var protocol bytes.Buffer
	want := make([]string, len(cases))
	for i, c := range cases {
		status, fields, expected := parsedInput(c)
		fmt.Fprint(&protocol, status)
		for _, field := range append(fields, c.elements...) {
			fmt.Fprint(&protocol, " ", len(field))
			for j := 0; j < len(field); j++ {
				fmt.Fprint(&protocol, " ", field[j])
			}
		}
		fmt.Fprintln(&protocol)
		want[i] = expected
		got, err := url.JoinPath(c.base, c.elements...)
		if actual := outcome(got, err); actual != expected || err != nil && got != "" {
			log.Fatalf("%s case %d base=%q elements=%q: Go returned %q and %v, want %q", label, i, c.base, c.elements, got, err, expected)
		}
	}
	for i, got := range check.LeanRows("godiff-net-url-package-join-path", len(cases), &protocol) {
		if got != want[i] {
			log.Fatalf("%s case %d input=%q: Lean got %q, want %q", label, i, cases[i], got, want[i])
		}
	}
	fmt.Printf("%s: %d URL joins agree with Go and Lean\n", label, len(cases))
}

func main() {
	bases := []string{"", "/", "/a", "a?b=c#", "https://example.org/a?", "https://user:pass@[::1]:42/a%2fb#x",
		"x:/a", "x:///a", "x:opaque", "//host/a", "/%FF", "\xff", "%",
		"/a#%", "http://[bad", "http://host:bad/", "1:x", "/\x00"}
	elements := [][]string{nil, {""}, {"a/"}, {".."}, {"../../a"}, {"/a//b/"}, {"%"}, {"%/"}, {"%ff", "%2e"}, {"b", "", "../"}, {"%2f"}, {"\xff"}}
	var edges []input
	for _, base := range bases {
		for _, elems := range elements {
			edges = append(edges, input{base, elems})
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
			cases := make([]input, 5000)
			for i := range cases {
				base := bases[rng.Intn(len(bases))]
				switch i % 4 {
				case 0:
					base = sample()
				case 1:
					base += sample()
				case 2:
					base += "?" + sample() + "#" + sample()
				}
				parts := make([]string, rng.Intn(6))
				for j := range parts {
					parts[j] = sample()
				}
				cases[i] = input{base, parts}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), cases)
		}
	}
}
