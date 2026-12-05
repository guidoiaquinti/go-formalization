package main

import (
	"bytes"
	"fmt"
	"log"
	"path"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	var input bytes.Buffer
	var want []string
	for _, platform := range []string{"unix", "windows"} {
		for _, unixRoot := range []string{"/", "/go", "/go toolchain", "/工具/go"} {
			root := unixRoot
			executable := path.Join(unixRoot, "bin", "go")
			if platform == "windows" {
				root = "C:" + strings.ReplaceAll(root, "/", "\\")
				executable = "C:" + strings.ReplaceAll(executable, "/", "\\") + ".exe"
			}
			fmt.Fprintf(&input, "%s\tpresent\t%s\n%s\tmissing\t%s\n", platform, root, platform, root)
			want = append(want, executable, "go")
		}
	}
	for i, got := range check.LeanRows("godiff-traceviewer-go-cmd", len(want), &input) {
		if got != want[i] {
			return fmt.Errorf("case %d: got %q, want %q", i, got, want[i])
		}
	}
	const fixture = "difftest/internal/trace/traceviewer/go-cmd/testdata/go_cmd_test.go"
	if err := check.TestInPackage("internal/trace/traceviewer", "TestGoLeanGoCmd", fixture); err != nil {
		return err
	}
	fmt.Printf("Go command selection: %d Lean cases and 4 native filesystem cases\n", len(want))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
