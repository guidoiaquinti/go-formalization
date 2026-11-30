package main

import (
	"bytes"
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/strconv/byte-search/fixture"
)

func main() {
	cases := []fixture.Case{
		{Key: 'x', Index: -1},
		{Input: []byte("xx"), Key: 'x', Index: 0},
		{Input: []byte("a:x:x"), Key: 'x', Index: 2},
		{Input: []byte{0xc3, 0xa9}, Key: 0xa9, Index: 1},
		{Input: []byte{0xff, 0, 0xfe}, Key: 0xff, Index: 0},
		{Input: []byte{0, 0xff}, Key: 0xfe, Index: -1},
	}
	fixture.Compare(cases)
	fixture.CompareNative(cases)
	var lastFailures, positiveFailures int
	for _, c := range cases {
		if bytes.LastIndexByte(c.Input, c.Key) != c.Index {
			lastFailures++
		}
		if (c.Index > 0) != (c.Index >= 0) {
			positiveFailures++
		}
	}
	if lastFailures != 2 || positiveFailures != 2 {
		log.Fatalf("last-index mutant failed %d and strictly-positive mutant failed %d, want 2 each", lastFailures, positiveFailures)
	}
	log.Print("Six native and Lean fixtures reject last-index and strictly-positive mutants twice each.")
}
