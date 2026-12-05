package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func compare() error {
	tmp, err := os.MkdirTemp("", "golean-socktest-cookie-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	path := filepath.Join(tmp, "rows")
	if err := os.Setenv("GOLEAN_SOCKTEST_COOKIE_ROWS", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_SOCKTEST_COOKIE_ROWS")
	const fixture = "difftest/net/internal/socktest/cookie/testdata/cookie_test.go"
	if err := check.TestInPackage("net/internal/socktest", "TestGoLeanCookieFields", fixture); err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	rows := strings.Split(strings.TrimSpace(string(data)), "\n")
	const count = 2 + 64 + 64 + 60_000
	if len(rows) != count {
		return fmt.Errorf("got %d Go rows, want %d", len(rows), count)
	}
	var input strings.Builder
	expected := make([]string, 0, count)
	for _, row := range rows {
		word, output, ok := strings.Cut(row, "|")
		if !ok {
			return fmt.Errorf("invalid Go row %q", row)
		}
		fmt.Fprintln(&input, word)
		expected = append(expected, output)
	}
	for i, got := range check.LeanRows("godiff-net-socktest-cookie", count, strings.NewReader(input.String())) {
		if got != expected[i] {
			return fmt.Errorf("cookie row %q: Lean returned %q", rows[i], got)
		}
	}
	fmt.Printf("Go and Lean agreed on all three cookie fields across %d inputs\n", count)
	return nil
}

func main() {
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}
