package main

import (
	"fmt"
	"log"
	"path"
	"strings"
)

func main() {
	cases := []struct {
		raw  string
		want bool
	}{
		{"", false},
		{"\\server", false},
		{"C:/dir", false},
		{" /dir", false},
		{"a/b", false},
		{"/", true},
		{"/\x00\xff", true},
		{"//", true},
		{"/..", true},
	}
	mismatches := 0
	for _, test := range cases {
		if got := path.IsAbs(test.raw); got != test.want {
			log.Fatalf("IsAbs(%q) = %t, want %t", test.raw, got, test.want)
		}
		if strings.Contains(test.raw, "/") != test.want {
			mismatches++
		}
	}
	if mismatches != 3 {
		log.Fatalf("any-slash mutant mismatches = %d, want 3", mismatches)
	}
	fmt.Printf("%d IsAbs controls passed, rejecting the any-slash mutant %d times\n", len(cases), mismatches)
}
