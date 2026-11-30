package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mode         int
	Index        int64
	Suffix, Want string
}

func run() error {
	var rows []fixture
	var input bytes.Buffer
	add := func(mode int, index int64, suffix string) {
		if mode != 3 {
			suffix = ""
		}
		want := suffix + "/" + strconv.FormatUint(uint64(index), 10)
		rows = append(rows, fixture{mode, index, suffix, want})
		fmt.Fprint(&input, mode, " ", index)
		for _, b := range []byte(suffix) {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
	}
	suffixes := []string{"", "/", "/leaf/~1", "/😀/0"}
	for mode := range 4 {
		for _, index := range []int64{math.MinInt64, -1, 0, 1, 9, 10, 99, 100, math.MaxInt64} {
			add(mode, index, "/leaf/~1")
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 20_000 {
			add(rng.Intn(4), int64(rng.Uint64()), suffixes[rng.Intn(len(suffixes))])
		}
	}
	for i, got := range check.LeanRows("godiff-jsontext-wrap-array-index", len(rows), &input) {
		row := rows[i]
		octets := make([]string, len(row.Want))
		for j, b := range []byte(row.Want) {
			octets[j] = strconv.Itoa(int(b))
		}
		want := fmt.Sprintf("%t|%s", row.Mode == 3, strings.Join(octets, ","))
		if got != want {
			return fmt.Errorf("row %d %+v: Lean returned %q, want %q", i, row, got, want)
		}
	}
	f, err := os.CreateTemp("", "golean-wrap-array-index-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = gob.NewEncoder(f).Encode(rows)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_WRAP_ARRAY_INDEX", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/jsontext", "TestGoLeanWrapArrayIndex",
		"difftest/encoding/json/jsontext/wrap-array-index/testdata/index_test.go")
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
