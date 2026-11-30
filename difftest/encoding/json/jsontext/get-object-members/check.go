package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mode, Capacity, Length int
}

func run() error {
	var rows []fixture
	var input bytes.Buffer
	add := func(mode, capacity, length int) {
		rows = append(rows, fixture{mode, capacity, length})
		fmt.Fprintln(&input, mode, capacity, length)
	}
	add(0, 0, 0)
	add(1, 0, 0)
	for _, capacity := range []int{0, 1, 2, 1023, 1024, 2048} {
		for _, length := range []int{0, capacity / 2, capacity} {
			add(2, capacity, length)
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 20_000 {
			mode := rng.Intn(3)
			capacity := 0
			if mode == 2 {
				capacity = rng.Intn(129)
			}
			add(mode, capacity, rng.Intn(capacity+1))
		}
	}
	for i, got := range check.LeanRows("godiff-jsontext-get-object-members", len(rows), &input) {
		r := rows[i]
		want := fmt.Sprintf("%t %t 0 %d", r.Mode != 0, r.Mode != 2, r.Capacity)
		if want != got {
			return fmt.Errorf("row %d %+v: Lean %q, want %q", i, r, got, want)
		}
	}
	f, err := os.CreateTemp("", "golean-get-object-members-*")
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
	if err := os.Setenv("GOLEAN_GET_OBJECT_MEMBERS", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/jsontext", "TestGoLeanGetObjectMembers",
		"difftest/encoding/json/jsontext/get-object-members/testdata/pool_test.go")
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
