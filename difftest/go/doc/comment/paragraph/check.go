package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func collect() ([]byte, error) {
	temp, err := os.MkdirTemp("", "golean-doc-paragraph-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(temp)
	path := filepath.Join(temp, "rows")
	if err := os.Setenv("GOLEAN_DOC_PARAGRAPH_ROWS", path); err != nil {
		return nil, err
	}
	if err := check.TestInPackage("go/doc/comment", "TestGoLeanParagraph",
		"difftest/go/doc/comment/paragraph/testdata/paragraph_test.go"); err != nil {
		return nil, err
	}
	return os.ReadFile(path)
}

func main() {
	data, err := collect()
	if err != nil {
		log.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	inputs, wants := make([]string, len(lines)), make([]string, len(lines))
	for i, line := range lines {
		var ok bool
		inputs[i], wants[i], ok = strings.Cut(line, "|")
		if !ok {
			log.Fatalf("invalid Go row %q", line)
		}
	}
	for i, got := range check.LeanRows("godiff-doc-comment-paragraph", len(lines), strings.NewReader(strings.Join(inputs, "\n")+"\n")) {
		if got != wants[i] {
			log.Fatalf("paragraph row %q: Lean got %q, want %q", inputs[i], got, wants[i])
		}
	}
	fmt.Printf("%d documentation paragraph cases agreed with Go and Lean (seeds [17 2718 65537])\n", len(lines))
}
