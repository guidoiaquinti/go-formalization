package main

import (
	"bytes"
	"fmt"
	"log"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	file, err := os.CreateTemp("", "golean-fmt-pointer-format-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_FMT_POINTER_ROWS", file.Name()); err != nil {
		return err
	}
	const dir = "difftest/fmt/pointer-format/testdata/"
	if err := check.TestInPackage("fmt", "TestGoLeanFmtPointer", dir+"export_test.go", dir+"pointer_test.go"); err != nil {
		return err
	}
	raw, err := os.ReadFile(file.Name())
	if err != nil {
		return err
	}
	const count = 12*7*128*3 + 2 + 60000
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
	got := check.LeanRows("godiff-fmt-pointer-format", count, &input)
	for i, expected := range want {
		if got[i] != expected {
			return fmt.Errorf("case %d: Go row %s, Lean %s", i+1, rows[i], got[i])
		}
	}
	fmt.Printf("Go and Lean matched fmt pointer formatting on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
