package main

import (
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	var input, goInput strings.Builder
	var rows, wants []string
	appendCase := func(size, present, last, offset, filename, line, column int) {
		row := fmt.Sprintf("%d %d %d %d %d %d %d", size, present, last, offset, filename, line, column)
		add := offset < size && (present == 0 || last < offset)
		prior := ""
		if present == 1 {
			prior = fmt.Sprintf("%d,0,7,9", last)
		}
		render := func(col int) string {
			data := prior
			if add {
				if data != "" {
					data += ";"
				}
				data += fmt.Sprintf("%d,%d,%d,%d", offset, filename, line, col)
			}
			return "[" + data + "]"
		}
		fmt.Fprintln(&input, row)
		fmt.Fprintln(&goInput, row, add)
		rows = append(rows, row)
		wants = append(wants, render(1)+" "+render(column))
	}
	for _, size := range []int{0, 1, 8} {
		for present := range 2 {
			for _, offset := range []int{math.MinInt, -2, -1, 0, 1, size, size + 1, math.MaxInt} {
				for name := range 3 {
					for _, column := range []int{-1, 0, 1, 23} {
						appendCase(size, present, -1, offset, name, 12, column)
					}
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			size := random.IntN(100)
			appendCase(size, random.IntN(2), random.IntN(size+2)-2, random.IntN(size+4)-2,
				random.IntN(3), int(random.Uint64()), int(random.Uint64()))
		}
	}
	for i, got := range check.LeanRows("godiff-go-token-file-line-info", len(rows), strings.NewReader(input.String())) {
		if got != wants[i] {
			return fmt.Errorf("case [%s]: Lean returned %q, want %q", rows[i], got, wants[i])
		}
	}
	temp, err := os.MkdirTemp("", "golean-line-info-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	data := filepath.Join(temp, "cases")
	if err := os.WriteFile(data, []byte(goInput.String()), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_LINE_INFO_CASES", data); err != nil {
		return err
	}
	const fixture = "difftest/go/token/file-line-info/testdata/info_test.go"
	if err := check.TestInPackage("go/token", "TestGoLeanLineInfo", fixture); err != nil {
		return err
	}
	fmt.Printf("%d File.AddLineInfo and File.AddLineColumnInfo profiles agreed in Go and Lean\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
