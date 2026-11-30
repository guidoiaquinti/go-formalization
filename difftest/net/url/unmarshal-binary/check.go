package main

import (
	"bytes"
	"fmt"
	"log"
	"math/rand"
	"net/url"
	"runtime"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type input struct {
	prior *url.URL
	text  []byte
}

func projection(u *url.URL) (int, []string) {
	if u == nil {
		return 0, nil
	}
	var username, password string
	tag := 1
	if u.User != nil {
		tag += 4
		username = u.User.Username()
		var present bool
		password, present = u.User.Password()
		if present {
			tag += 4
		}
	}
	if u.OmitHost {
		tag++
	}
	if u.ForceQuery {
		tag += 2
	}
	return tag, []string{u.Scheme, u.Opaque, username, password, u.Host,
		u.Path, u.RawPath, u.RawQuery, u.Fragment, u.RawFragment}
}

func byteWire(s string) string {
	parts := make([]string, len(s))
	for i := range parts {
		parts[i] = strconv.Itoa(int(s[i]))
	}
	return strings.Join(parts, ",")
}

func stateWire(u *url.URL) string {
	if u == nil {
		return "nil"
	}
	tag, fields := projection(u)
	out := []string{strconv.Itoa(tag)}
	for _, field := range fields {
		out = append(out, byteWire(field))
	}
	return strings.Join(out, "|")
}

func errorDetail(err error) string {
	e, ok := err.(*url.Error)
	if !ok {
		log.Fatalf("unexpected URL unmarshal error type %T", err)
	}
	return fmt.Sprintf("%q:%q:%T:%s", e.Op, e.URL, e.Err, e.Err)
}

func writeField(out *bytes.Buffer, field string) {
	fmt.Fprint(out, " ", len(field))
	for i := 0; i < len(field); i++ {
		fmt.Fprint(out, " ", field[i])
	}
}

func writeState(out *bytes.Buffer, u *url.URL) {
	tag, fields := projection(u)
	fmt.Fprint(out, tag)
	for _, field := range fields {
		writeField(out, field)
	}
}

func invoke(u *url.URL, text []byte) (err error, panicked bool) {
	defer func() {
		if recovered := recover(); recovered != nil {
			fault, ok := recovered.(runtime.Error)
			if !ok || fault.Error() != "runtime error: invalid memory address or nil pointer dereference" {
				panic(recovered)
			}
			panicked = true
		}
	}()
	return u.UnmarshalBinary(text), false
}

func compare(label string, cases []input) {
	var rows bytes.Buffer
	want := make([]string, len(cases))
	for i, c := range cases {
		parsed, parseErr := url.Parse(string(c.text))
		writeState(&rows, c.prior)
		fmt.Fprint(&rows, " ")
		writeState(&rows, parsed)
		switch {
		case parseErr != nil:
			detail := errorDetail(parseErr)
			writeField(&rows, detail)
			want[i] = "error|" + byteWire(detail) + "|" + stateWire(c.prior)
		case c.prior == nil:
			want[i] = "panic"
		default:
			want[i] = "ok|" + stateWire(parsed)
		}
		fmt.Fprintln(&rows)

		var receiver *url.URL
		if c.prior != nil {
			copy := *c.prior
			receiver = &copy
		}
		text := bytes.Clone(c.text)
		err, panicked := invoke(receiver, text)
		var result string
		switch {
		case panicked:
			result = "panic"
		case err != nil:
			if c.prior != nil && *receiver != *c.prior {
				log.Fatalf("%s case %d: parse failure modified receiver", label, i)
			}
			result = "error|" + byteWire(errorDetail(err)) + "|" + stateWire(receiver)
		default:
			result = "ok|" + stateWire(receiver)
		}
		if result != want[i] || !bytes.Equal(text, c.text) {
			log.Fatalf("%s case %d text=%q: Go got %q, want %q", label, i, c.text, result, want[i])
		}
	}
	for i, result := range check.LeanRows("godiff-net-url-unmarshal-binary", len(cases), &rows) {
		if result != want[i] {
			log.Fatalf("%s case %d text=%q: Lean got %q, want %q", label, i, cases[i].text, result, want[i])
		}
	}
	fmt.Printf("%s: %d URL unmarshals agree with Go and Lean\n", label, len(cases))
}

func main() {
	original := &url.URL{Scheme: "old", Opaque: "old:opaque", User: url.UserPassword("old", "secret"),
		Host: "old.host", Path: "/old", RawPath: "/%6fld", OmitHost: true, ForceQuery: true,
		RawQuery: "old=1", Fragment: "old", RawFragment: "%6fld"}
	receivers := []*url.URL{nil, {}, original, {User: url.User("name")}}
	bases := []string{"", "/", "x:opaque", "x:/a", "//host/a", "http://u:p@[::1]:8/%FF?x=y#%2f",
		"x:///a?", "a#frag", "a#", "a:b", "/a%2fb", "%", "a#%", "\x00", "\xff", "http://[bad"}
	var edges []input
	for _, u := range receivers {
		edges = append(edges, input{u, nil})
		for _, base := range bases {
			edges = append(edges, input{u, []byte(base)})
		}
	}
	compare("boundaries", edges)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			cases := make([]input, 5000)
			for i := range cases {
				raw := make([]byte, rng.Intn(24))
				_, _ = rng.Read(raw)
				switch i % 4 {
				case 0:
					raw = append([]byte(bases[rng.Intn(len(bases))]), raw...)
				case 1:
					raw = []byte(bases[rng.Intn(len(bases))] + "?" + url.QueryEscape(string(raw)))
				case 2:
					raw = []byte("https://example.org/" + url.PathEscape(string(raw)) + "#x")
				}
				cases[i] = input{receivers[rng.Intn(len(receivers))], raw}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), cases)
		}
	}
}
