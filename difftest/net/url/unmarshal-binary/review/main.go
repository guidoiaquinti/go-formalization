package main

import (
	"fmt"
	"log"
	"net/url"
	"reflect"
)

func main() {
	prior := url.URL{Scheme: "old", Host: "old.example", Path: "/old", Fragment: "old"}
	cases := []struct {
		text string
		want url.URL
		err  bool
	}{
		{"https://alice:pwd@example.test:81/a%2Fb?q=x#hash", url.URL{
			Scheme: "https", User: url.UserPassword("alice", "pwd"), Host: "example.test:81",
			Path: "/a/b", RawPath: "/a%2Fb", RawQuery: "q=x", Fragment: "hash",
		}, false},
		{"scheme:opaque", url.URL{Scheme: "scheme", Opaque: "opaque"}, false},
		{"/bad%ZZ", prior, true},
	}
	evaluate := func(update func(*url.URL, []byte) error) int {
		failures := 0
		for _, c := range cases {
			got := prior
			err := update(&got, []byte(c.text))
			if (err != nil) != c.err || !reflect.DeepEqual(got, c.want) {
				failures++
			}
		}
		return failures
	}
	if got := evaluate((*url.URL).UnmarshalBinary); got != 0 {
		log.Fatalf("Go failed %d fixtures", got)
	}
	clearFirst := func(u *url.URL, text []byte) error {
		*u = url.URL{}
		return u.UnmarshalBinary(text)
	}
	pathOnly := func(u *url.URL, text []byte) error {
		var parsed url.URL
		if err := parsed.UnmarshalBinary(text); err != nil {
			return err
		}
		u.Path = parsed.Path
		return nil
	}
	if got := evaluate(clearFirst); got != 1 {
		log.Fatalf("clear-first mutant failed %d fixtures, want 1", got)
	}
	if got := evaluate(pathOnly); got != 2 {
		log.Fatalf("path-only mutant failed %d fixtures, want 2", got)
	}
	fmt.Println("UnmarshalBinary passed three fixtures; clear-first and path-only mutants failed 1 and 2.")
}
