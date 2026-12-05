package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const domain = 256

func compare() error {
	var input, expected strings.Builder
	want := make([]string, domain)
	for n := range domain {
		c := byte(n)
		alphanumeric := c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9'
		want[n] = fmt.Sprintf("%t %t %t",
			alphanumeric || strings.IndexByte("_@-.[]:", c) >= 0,
			strings.IndexByte(".,:;?!", c) >= 0,
			alphanumeric || strings.IndexByte("$'()*+&#=@~_/-[]{}%", c) >= 0)
		fmt.Fprintln(&input, n)
		fmt.Fprintln(&expected, want[n])
	}

	dir, err := os.MkdirTemp("", "golean-doc-comment-url-bytes-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "want")
	if err := os.WriteFile(path, []byte(expected.String()), 0600); err != nil {
		return err
	}
	const casesEnv = "GOLEAN_DOC_COMMENT_URL_BYTES_ORACLE"
	if err := os.Setenv(casesEnv, path); err != nil {
		return err
	}
	defer os.Unsetenv(casesEnv)
	const fixture = "difftest/go/doc/comment/url-bytes/testdata/url_bytes_test.go"
	if err := check.TestInPackage("go/doc/comment", "TestGoLeanURLBytes", fixture); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-doc-comment-url-bytes", domain, strings.NewReader(input.String())) {
		if got != want[i] {
			return fmt.Errorf("byte %#02x: Lean memberships = %q, want %q", i, got, want[i])
		}
	}
	fmt.Printf("go/doc/comment.isHost, isPunct and isPath agreed with Lean on all %d byte values each\n", domain)
	return nil
}

func main() {
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}
