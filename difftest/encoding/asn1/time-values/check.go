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
	temp, err := os.MkdirTemp("", "golean-encoding-asn1-time-values-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(temp)
	data := filepath.Join(temp, "cases")
	if err := os.Setenv("GOLEAN_ASN1_TIME_VALUES", data); err != nil {
		return nil, err
	}
	const fixture = "difftest/encoding/asn1/time-values/testdata/time_value_test.go"
	if err := check.TestInPackage("encoding/asn1", "TestGoLeanASN1TimeValues", fixture); err != nil {
		return nil, err
	}
	const contract = "difftest/encoding/asn1/time-values/testdata/utc_location_test.go"
	if err := check.TestInPackage("encoding/asn1", "TestUTCTimeLocalOffsetReplay", contract); err != nil {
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
		input, want, ok := strings.Cut(row, "|")
		if !ok {
			return fmt.Errorf("invalid Go oracle output %q", row)
		}
		inputs[i], wants[i] = input, want
	}
	for i, got := range check.LeanRows("godiff-encoding-asn1-time-values", len(rows), strings.NewReader(strings.Join(inputs, "\n")+"\n")) {
		if got != wants[i] {
			return fmt.Errorf("case [%s]: Lean returned %q, want %q", inputs[i], got, wants[i])
		}
	}
	fmt.Printf("%d deterministic and seeded ASN.1 time value profiles agreed in Go and Lean\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
