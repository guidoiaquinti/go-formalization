package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/sync/fatal/testdata/"
	if err := check.TestInPackage("sync", "TestGoLeanTermination", dir+"export_test.go", dir+"probe_test.go"); err != nil {
		log.Fatal(err)
	}
	const internalDir = "difftest/internal/sync/fatal/testdata/"
	if err := check.TestInPackage("internal/sync", "TestGoLeanInternalTermination", internalDir+"export_test.go", internalDir+"probe_test.go"); err != nil {
		log.Fatal(err)
	}
	var input strings.Builder
	var expected []string
	for _, message := range []string{"", "sentinel", "two\nlines", "trailing\n", "\n\n", "tab\tand\rreturn", "λ☃", "\x00\xff"} {
		input.WriteByte('0')
		for _, b := range []byte(message) {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
		var row strings.Builder
		row.WriteString("2 false")
		for _, b := range []byte("fatal error: " + strings.ReplaceAll(message, "\n", "\n\t") + "\n") {
			fmt.Fprintf(&row, " %d", b)
		}
		diagnostic := row.String()
		expected = append(expected, strings.Join([]string{diagnostic, diagnostic + " true", diagnostic, diagnostic + " true"}, " | "))
	}
	for i, got := range check.LeanRows("godiff-sync-fatal", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d deterministic diagnostic and termination profiles matched per adapter\n", len(expected))
}
