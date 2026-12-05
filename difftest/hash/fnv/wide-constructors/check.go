package main

import (
	"bytes"
	"fmt"
	"hash"
	"hash/fnv"
	"log"
	"math/big"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	cases := []struct {
		name    string
		newHash func() hash.Hash
		offset  string
	}{
		{"New64", func() hash.Hash { return fnv.New64() }, "14695981039346656037"},
		{"New64a", func() hash.Hash { return fnv.New64a() }, "14695981039346656037"},
		{"New128", fnv.New128, "144066263297769815596495629667062367629"},
		{"New128a", fnv.New128a, "144066263297769815596495629667062367629"},
	}
	rows := check.LeanRows("godiff-fnv-wide-constructors", len(cases), &bytes.Buffer{})
	for i, tc := range cases {
		got := new(big.Int).SetBytes(tc.newHash().Sum(nil)).String()
		if got != tc.offset || rows[i] != tc.offset {
			log.Fatalf("%s: Go=%s Lean=%s want=%s", tc.name, got, rows[i], tc.offset)
		}
	}
	fmt.Printf("Matched %d deterministic constructor offsets\n", len(cases))
}
