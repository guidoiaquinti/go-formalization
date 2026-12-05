package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	var input bytes.Buffer
	var want []string
	for mode := range 2 {
		for effects := range 64 {
			var ok [6]int
			for i := range ok {
				ok[i] = effects >> i & 1
			}
			fmt.Fprintf(&input, "%d %d %d %d %d %d %d\n", mode, ok[0], ok[1], ok[2], ok[3], ok[4], ok[5])
			outcome := "200|image/svg+xml|false|svg"
			stages := []string{"create temp file", "generate profile", "write profile", "flush temp file", "close temp file", "execute go tool pprof"}
			if mode == 1 {
				outcome = "200|application/octet-stream|false|profile"
				stages = []string{"", "get records", "write profile"}
			}
			for i, stage := range stages {
				if stage != "" && ok[i] == 0 {
					outcome = fmt.Sprintf("500|text/plain; charset=utf-8|%t|%s", mode == 1, stage)
					break
				}
			}
			want = append(want, outcome)
		}
	}
	for i, got := range check.LeanRows("godiff-traceviewer-svg-profile-handler", len(want), &input) {
		if got != want[i] {
			return fmt.Errorf("case %d: got %q, want %q", i, got, want[i])
		}
	}
	const fixture = "difftest/internal/trace/traceviewer/svg-profile-handler/testdata/svg_profile_handler_test.go"
	return check.TestInPackage("internal/trace/traceviewer", "TestGoLeanSVGProfile", fixture)
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
