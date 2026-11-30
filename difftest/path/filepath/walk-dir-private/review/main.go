package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	cases := []struct{ input, want string }{
		{"0 0 0 0 1 0 0 0 0", "ok|root:d,root/a:f,root/d:d,root/z:f"},
		{"0 0 0 0 0 1 0 0 0", "ok|root:d,root/a:f,root/d:d,root/d/b:f,root/z:f"},
		{"0 0 0 1 0 0 0 0 0", "ok|root:d,root/a:f"},
		{"0 0 0 0 0 2 0 0 0", "skipAll|root:d,root/a:f,root/d:d,root/d/b:f"},
		{"0 1 0 0 0 0 0 0 0", "ok|root:d,root:d:7,root/a:f,root/d:d,root/d/b:f,root/d/c:f,root/z:f"},
		{"0 1 0 0 0 0 0 0 1", "ok|root:d,root:d:7"},
		{"0 1 0 0 0 0 0 0 2", "skipAll|root:d,root:d:7"},
		{"0 1 1 0 0 0 0 0 3", "ok|root:d"},
		{"1 0 0 0 0 1 0 0 0", "ok|root:d,root\\a:f,root\\d:d,root\\d\\b:f,root\\z:f"},
	}
	var input strings.Builder
	for _, c := range cases {
		input.WriteString(c.input + "\n")
	}
	var skipErrorCallback, discardPartial int
	for i, got := range check.LeanRows("godiff-path-filepath-walk-dir-private", len(cases), strings.NewReader(input.String())) {
		want := cases[i].want
		if got != want {
			log.Fatalf("fixture %d: Lean=%s want=%s", i, got, want)
		}
		if strings.Replace(want, ",root:d:7", "", 1) != want {
			skipErrorCallback++
		}
		if before, _, ok := strings.Cut(want, ":7,"); ok && before+":7" != want {
			discardPartial++
		}
	}
	if skipErrorCallback != 3 || discardPartial != 1 {
		log.Fatalf("mutation failures: omit second callback=%d, discard partial children=%d, want 3 and 1",
			skipErrorCallback, discardPartial)
	}
	fmt.Printf("private walkDir model passed %d rows; mutants failed %d and %d\n",
		len(cases), skipErrorCallback, discardPartial)
	const data = "difftest/path/filepath/walk-dir-private/"
	if err := check.TestInPackage("path/filepath", "TestGoLeanWalkDirReview", data+"testdata/bridge_test.go", data+"review/testdata/review_test.go"); err != nil {
		log.Fatal(err)
	}
}
