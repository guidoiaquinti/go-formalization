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
	dir, err := os.MkdirTemp("", "golean-doc-comment-printer-markdown-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "rows")
	const casesEnv = "GOLEAN_DOC_COMMENT_PRINTER_MARKDOWN_ROWS"
	if err := os.Setenv(casesEnv, path); err != nil {
		return err
	}
	defer os.Unsetenv(casesEnv)
	const fixture = "difftest/go/doc/comment/printer-markdown/testdata/printer_markdown_test.go"
	if err := check.TestInPackage("go/doc/comment", "TestGoLeanDocCommentPrinterMarkdown", fixture, "difftest/go/doc/comment/inline-render/testdata/fixture_test.go"); err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	const count = 60012
	rows := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(rows) != count {
		return fmt.Errorf("got %d Go rows, want %d", len(rows), count)
	}
	var input strings.Builder
	var expected []string
	for _, row := range rows {
		args, result, ok := strings.Cut(row, "~")
		if !ok {
			return fmt.Errorf("invalid Go fixture row %q", row)
		}
		fmt.Fprintln(&input, args)
		expected = append(expected, result)
	}
	for i, got := range check.LeanRows("godiff-doc-comment-printer-markdown", count, strings.NewReader(input.String())) {
		if got != expected[i] {
			return fmt.Errorf("fixture %q: Lean returned %q", rows[i], got)
		}
	}
	fmt.Println("Go and Lean agreed on 60,012 Printer.Markdown profiles (PCG seeds 17, 2718, 65537, stream 0)")
	return nil
}

func main() {
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}
