package main

import (
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	var input, goInput strings.Builder
	var rows, wants []string
	appendCase := func(values []int, target int) {
		want := -1
		for i, value := range values {
			if value <= target {
				want = i
			}
		}
		var row strings.Builder
		fmt.Fprint(&row, target)
		fmt.Fprint(&goInput, len(values), " ", target, " ", want)
		for _, value := range values {
			fmt.Fprintf(&row, " %d", value)
			fmt.Fprintf(&goInput, " %d", value)
		}
		goInput.WriteByte('\n')
		wire := row.String()
		fmt.Fprintln(&input, wire)
		rows = append(rows, wire)
		wants = append(wants, strconv.Itoa(want))
	}
	for _, values := range [][]int{nil, {0}, {-2, -2, 0, 0, 5}, {math.MinInt, math.MaxInt}} {
		for _, target := range []int{math.MinInt, -3, -2, -1, 0, 1, 5, 6, math.MaxInt} {
			appendCase(values, target)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			values := make([]int, random.IntN(21))
			for i := range values {
				values[i] = random.IntN(61) - 30
			}
			slices.Sort(values)
			appendCase(values, random.IntN(71)-35)
		}
	}
	for i, got := range check.LeanRows("godiff-go-token-search-ints", len(rows), strings.NewReader(input.String())) {
		if got != wants[i] {
			return fmt.Errorf("case [%s]: Lean returned %q, want %q", rows[i], got, wants[i])
		}
	}
	temp, err := os.MkdirTemp("", "golean-search-ints-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	data := filepath.Join(temp, "cases")
	if err := os.WriteFile(data, []byte(goInput.String()), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_SEARCH_INT_CASES", data); err != nil {
		return err
	}
	const fixture = "difftest/go/token/search-ints/testdata/search_test.go"
	if err := check.TestInPackage("go/token", "TestGoLeanSearchInts", fixture); err != nil {
		return err
	}
	fmt.Printf("%d searchInts cases agreed in Go and Lean\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
