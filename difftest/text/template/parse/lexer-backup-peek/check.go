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
	temp, err := os.MkdirTemp("", "golean-template-parse-lexer-backup-peek-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	path := filepath.Join(temp, "rows")
	if err := os.Setenv("GOLEAN_TEMPLATE_PARSE_LEXER_BACKUP_PEEK", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_TEMPLATE_PARSE_LEXER_BACKUP_PEEK")
	const fixture = "difftest/text/template/parse/lexer-backup-peek/testdata/lexer_backup_peek_test.go"
	if err := check.TestInPackage("text/template/parse", "TestGoLeanLexerBackupPeek", fixture); err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	const count = 51168
	rows := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(rows) != count {
		return fmt.Errorf("got %d Go rows, want %d", len(rows), count)
	}
	var input strings.Builder
	var expected []string
	for _, row := range rows {
		args, result, ok := strings.Cut(row, "@")
		if !ok {
			return fmt.Errorf("invalid Go fixture row %q", row)
		}
		fmt.Fprintln(&input, args)
		expected = append(expected, result)
	}
	for i, got := range check.LeanRows("godiff-text-template-parse-lexer-backup-peek", count, strings.NewReader(input.String())) {
		if got != expected[i] {
			return fmt.Errorf("fixture %q: Lean returned %q", rows[i], got)
		}
	}
	fmt.Println("Go and Lean agreed on 51,168 profiles for each of lexer.backup and lexer.peek (PCG seeds 17, 103, 2027, stream 0)")
	return nil
}

func main() {
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}
