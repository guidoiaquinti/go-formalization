package main

import (
	"fmt"
	"log"
	"path"
	"strings"
)

func main() {
	dirCases := []struct{ input, want string }{
		{"leaf", "."},
		{"a/b/..", "a/b"},
		{"/leaf", "/"},
		{"a/../b", "."},
	}
	var cleanFirstFailures int
	for _, test := range dirCases {
		if got := path.Dir(test.input); got != test.want {
			log.Fatalf("Dir(%q) = %q, want %q", test.input, got, test.want)
		}
		if path.Dir(path.Clean(test.input)) != test.want {
			cleanFirstFailures++
		}
	}
	if cleanFirstFailures != 1 {
		log.Fatalf("Dir after cleaning the full path failed %d cases, want 1", cleanFirstFailures)
	}

	const rooted = "/..//a/../."
	const relative = "../../../a/../.."
	if got := path.Clean(rooted); got != "/" {
		log.Fatalf("Clean rooted parent result: %q, want root", got)
	}
	if got := path.Clean(relative); got != "../../../.." {
		log.Fatalf("Clean relative parent result: %q, want four parents", got)
	}
	if mutant := "/" + path.Clean(strings.TrimLeft(rooted, "/")); mutant != "/.." {
		log.Fatalf("resolving rooted parents as relative gave %q, want /..", mutant)
	}
	if mutant := strings.TrimPrefix(path.Clean("/"+relative), "/"); mutant != "" {
		log.Fatalf("resolving relative parents as rooted gave %q, want empty", mutant)
	}
	joinCases := []struct {
		elements []string
		want     string
	}{
		{[]string{"a", "", "/b"}, "a/b"},
		{[]string{"", ""}, ""},
	}
	resetFailures := 0
	for _, test := range joinCases {
		if got := path.Join(test.elements...); got != test.want {
			log.Fatalf("Join(%q) = %q, want %q", test.elements, got, test.want)
		}
		start := 0
		for i, element := range test.elements {
			if path.IsAbs(element) {
				start = i
			}
		}
		if path.Join(test.elements[start:]...) != test.want {
			resetFailures++
		}
	}
	if resetFailures != 1 {
		log.Fatalf("resetting at the last rooted element failed %d cases, want 1", resetFailures)
	}
	fmt.Println("Path normalization fixtures passed; clean-before-split and later-root reset rejected")
}
