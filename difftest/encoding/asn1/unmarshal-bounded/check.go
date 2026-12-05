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
	temp, err := os.MkdirTemp("", "golean-encoding-asn1-unmarshal-bounded-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(temp)
	data := filepath.Join(temp, "cases")
	if err := os.Setenv("GOLEAN_ASN1_UNMARSHAL_BOUNDED", data); err != nil {
		return nil, err
	}
	defer os.Unsetenv("GOLEAN_ASN1_UNMARSHAL_BOUNDED")
	const fixture = "difftest/encoding/asn1/unmarshal-bounded/testdata/unmarshal_test.go"
	if err := check.TestInPackage("encoding/asn1", "TestGoLeanASN1UnmarshalBounded", fixture); err != nil {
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
	for i, got := range check.LeanRows("godiff-encoding-asn1-unmarshal-bounded", len(rows), strings.NewReader(strings.Join(inputs, "\n")+"\n")) {
		if got != wants[i] {
			return fmt.Errorf("case [%s]: Lean returned %q, want %q", inputs[i], got, wants[i])
		}
	}
	fmt.Printf("%d deterministic and seeded ASN.1 bounded unmarshal profiles agreed in Go and Lean\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
