package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func goCases() ([]byte, error) {
	temp, err := os.MkdirTemp("", "golean-linker-outbuf-storage-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(temp)
	data := filepath.Join(temp, "cases")
	if err := os.Setenv("GOLEAN_LINKER_OUTBUF_STORAGE", data); err != nil {
		return nil, err
	}
	defer os.Unsetenv("GOLEAN_LINKER_OUTBUF_STORAGE")
	const fixture = "difftest/cmd/link/internal/ld/outbuf-storage/testdata/outbuf_storage_test.go"
	if err := check.TestInPackage("cmd/link/internal/ld", "TestGoLeanLinkerOutBufStorage", fixture); err != nil {
		return nil, err
	}
	return os.ReadFile(data)
}

func run() error {
	raw, err := goCases()
	if err != nil {
		return err
	}
	rows := strings.Split(strings.TrimSpace(string(raw)), "\n")
	inputs := make([]string, len(rows))
	wants := make([]string, len(rows))
	for i, row := range rows {
		input, want, ok := strings.Cut(row, "\t")
		if !ok {
			return fmt.Errorf("invalid Go oracle output %q", row)
		}
		inputs[i], wants[i] = input, want
	}
	for i, got := range check.LeanRows("godiff-linker-outbuf-storage", len(rows), strings.NewReader(strings.Join(inputs, "\n")+"\n")) {
		if got != wants[i] {
			return fmt.Errorf("case [%s]: Lean returned %q, want %q", inputs[i], got, wants[i])
		}
	}
	fmt.Printf("%d deterministic and seeded linker output storage traces agreed in Go and Lean\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
