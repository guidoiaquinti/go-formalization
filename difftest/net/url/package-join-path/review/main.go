package main

import (
	"errors"
	"fmt"
	"log"
	"net/url"
)

func main() {
	fixtures := []struct {
		base  string
		elems []string
		want  string
		err   string
	}{
		{"https://example.invalid/a/?q=1#frag", []string{"b//"}, "https://example.invalid/a/b/?q=1#frag", ""},
		{"a", []string{"../../b"}, "b", ""},
		{"/%61", []string{"%2f"}, "/%61/%2f", ""},
		{"/bad%", []string{"x"}, "", "parse"},
		{"/a", []string{"%"}, "", "join"},
		{"/bad%", []string{"%GG"}, "", "parse"},
		{"mailto:user@example.invalid", []string{"x"}, "mailto:user@example.invalid", ""},
		{"", nil, "/", ""},
	}
	type join func(string, ...string) (string, error)
	implementations := []struct {
		name string
		run  join
		want int
	}{
		{"Go", url.JoinPath, 0},
		{"use the method that suppresses join errors", func(base string, elem ...string) (string, error) {
			u, err := url.Parse(base)
			if err != nil {
				return "", err
			}
			return u.JoinPath(elem...).String(), nil
		}, 1},
		{"discard the parse error", func(base string, elem ...string) (string, error) {
			result, err := url.JoinPath(base, elem...)
			var parseErr *url.Error
			if errors.As(err, &parseErr) {
				return result, nil
			}
			return result, err
		}, 2},
		{"serialize only the escaped path", func(base string, elem ...string) (string, error) {
			got, err := url.JoinPath(base, elem...)
			if err != nil {
				return got, err
			}
			u, err := url.Parse(got)
			if err != nil {
				return "", err
			}
			return u.EscapedPath(), nil
		}, 2},
	}
	for _, impl := range implementations {
		failures := 0
		for _, c := range fixtures {
			got, err := impl.run(c.base, c.elems...)
			if got != c.want || !matchesError(c.err, c.base, err) {
				fmt.Printf("%s: base=%q elements=%q returned %q, %v\n", impl.name, c.base, c.elems, got, err)
				failures++
			}
		}
		fmt.Printf("%s disagreed on %d of %d fixtures\n", impl.name, failures, len(fixtures))
		if failures != impl.want {
			log.Fatalf("%s: got %d mismatches, want %d", impl.name, failures, impl.want)
		}
	}
}

func matchesError(kind, base string, err error) bool {
	switch kind {
	case "":
		return err == nil
	case "parse":
		wrapped, ok := err.(*url.Error)
		return ok && wrapped.Op == "parse" && wrapped.URL == base && wrapped.Err == url.EscapeError("%")
	case "join":
		return err == url.EscapeError("%")
	default:
		panic("unknown expected error")
	}
}
