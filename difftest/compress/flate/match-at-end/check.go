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
	OldLen, OldOffset, Look, MaxInsert, Candidate, Count     int
	Fail                                                     bool
	Window                                                   []byte
	Length, Offset, Index, Tokens, Literals, Inserted, Block int
	Failed                                                   bool
}

func run() error {
	var rows []fixture
	var input bytes.Buffer
	add := func(oldLen, oldOffset, look, maxInsert, candidate, count int, fail bool,
		match, split int, salt byte) {
		window := make([]byte, 80)
		for i := range window {
			window[i] = byte(13*i) ^ salt
		}
		copy(window[candidate+2:candidate+2+match], window[50:50+match])
		window[candidate+2+match] = window[50+match] ^ 255
		if split <= 1 {
			window[candidate+1] = window[49]
		}
		if split == 0 {
			window[candidate] = window[48]
		}
		r := fixture{OldLen: oldLen, OldOffset: oldOffset, Look: look, MaxInsert: maxInsert,
			Candidate: candidate, Count: count, Fail: fail, Window: window,
			Length: oldLen, Offset: oldOffset, Index: 49, Tokens: count, Block: -1}
		length := min(look-2, match)
		if oldLen < 256 && 48+oldLen < maxInsert && 48-candidate != oldOffset &&
			candidate > 2 && length > oldLen {
			r.Length, r.Offset = length+2-split, 48-candidate
			r.Literals = split
			r.Tokens += split
			if left := 32768 - count; split >= left {
				r.Block = 49 + left - 1
				if fail {
					r.Literals, r.Failed, r.Tokens = left, true, 32768
				} else {
					r.Tokens -= 32768
				}
			}
			r.Index += r.Literals
			if r.Failed {
				r.Index--
			}
			r.Inserted = max(0, min(r.Index+1, maxInsert)-50)
		}
		rows = append(rows, r)
		failCode := 0
		if fail {
			failCode = 1
		}
		fmt.Fprint(&input, oldLen, " ", oldOffset, " ", look, " ", maxInsert, " ", candidate, " ", count, " ", failCode)
		for _, b := range window {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
	}
	for split := range 3 {
		add(4, 9, 20, 70, 8, 0, false, 12, split, 0)
		add(4, 9, 20, 70, 8, 32767, false, 12, split, 0)
		add(4, 9, 20, 70, 8, 32767, true, 12, split, 0)
	}
	add(256, 9, 20, 70, 8, 0, false, 12, 2, 0)
	add(4, 9, 20, 52, 8, 0, false, 12, 2, 0)
	add(4, 40, 20, 70, 8, 0, false, 12, 2, 0)
	add(4, 9, 20, 70, 2, 0, false, 12, 2, 0)
	add(12, 9, 20, 70, 8, 0, false, 12, 2, 0)
	add(1, 9, 20, 50, 8, 0, false, 12, 2, 0)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 20_000 {
			add(1+rng.Intn(16), 9, 2+rng.Intn(23), 70, 8, 0, false,
				rng.Intn(23), rng.Intn(3), byte(rng.Intn(256)))
		}
	}
	for i, got := range check.LeanRows("godiff-flate-match-at-end", len(rows), &input) {
		r := rows[i]
		want := fmt.Sprintf("%d %d %d %d %d %d %d %t", r.Length, r.Offset, r.Index, r.Tokens, r.Literals, r.Inserted, r.Block, r.Failed)
		if got != want {
			return fmt.Errorf("row %d %+v: Lean %q, want %q", i, r, got, want)
		}
	}
	f, err := os.CreateTemp("", "golean-match-at-end-*")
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
	if err := os.Setenv("GOLEAN_MATCH_AT_END", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("compress/flate", "TestGoLeanMatchAtEnd",
		"difftest/compress/flate/match-at-end/testdata/match_test.go")
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
