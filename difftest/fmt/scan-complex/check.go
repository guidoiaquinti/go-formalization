package main

import (
	"bytes"
	"fmt"
	"log"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	file, err := os.CreateTemp("", "golean-fmt-scan-complex-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_FMT_SCAN_COMPLEX_ROWS", file.Name()); err != nil {
		return err
	}
	const dir = "difftest/fmt/scan-complex/testdata/"
	if err := check.TestInPackage("fmt", "TestGoLeanFmtScanComplex", dir+"export_test.go", dir+"complex_test.go"); err != nil {
		return err
	}
	raw, err := os.ReadFile(file.Name())
	if err != nil {
		return err
	}
	const count = 2*4*9*16 + 60000
	rows := bytes.Split(bytes.TrimSuffix(raw, []byte("\n")), []byte("\n"))
	if len(rows) != count {
		return fmt.Errorf("Go produced %d rows, expected %d", len(rows), count)
	}
	var input bytes.Buffer
	want := make([]string, len(rows))
	for i, row := range rows {
		fields, output, found := bytes.Cut(row, []byte("|"))
		if !found {
			return fmt.Errorf("Go row %d has no expected output", i+1)
		}
		input.Write(fields)
		input.WriteByte('\n')
		want[i] = string(output)
	}
	got := check.LeanRows("godiff-fmt-scan-complex", count, &input)
	for i, expected := range want {
		if got[i] != expected {
			return fmt.Errorf("case %d: Go row %s, Lean %s", i+1, rows[i], got[i])
		}
	}
	fmt.Printf("Go and Lean matched fmt complex scanning on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
