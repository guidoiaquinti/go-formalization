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
	Capacity, Length, Cleared int
	Pooled                    bool
}

func run() error {
	var rows []fixture
	var input bytes.Buffer
	add := func(capacity, length int) {
		pooled := capacity <= 1023
		cleared := 0
		if pooled {
			cleared = length
		}
		rows = append(rows, fixture{capacity, length, cleared, pooled})
		fmt.Fprintln(&input, capacity, length)
	}
	for _, capacity := range []int{0, 1, 2, 1022, 1023, 1024, 1025, 2048} {
		for _, length := range []int{0, capacity / 2, capacity} {
			add(capacity, length)
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 20_000 {
			capacity := rng.Intn(2049)
			add(capacity, rng.Intn(capacity+1))
		}
	}
	for i, got := range check.LeanRows("godiff-jsontext-put-object-members", len(rows), &input) {
		r := rows[i]
		if want := fmt.Sprintf("%t %d", r.Pooled, r.Cleared); want != got {
			return fmt.Errorf("row %d %+v: Lean %q, want %q", i, r, got, want)
		}
	}
	f, err := os.CreateTemp("", "golean-put-object-members-*")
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
	if err := os.Setenv("GOLEAN_PUT_OBJECT_MEMBERS", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/jsontext", "TestGoLeanPutObjectMembers",
		"difftest/encoding/json/jsontext/put-object-members/testdata/pool_test.go")
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
