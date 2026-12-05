package main

import (
	"errors"
	"fmt"
	"log"
	"math/rand/v2"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type nilChild struct{}

func (*nilChild) Error() string { panic("Join must not call Error") }

func main() {
	var input strings.Builder
	var expected []string
	var typedNil *nilChild
	nested := errors.Join(errors.New("nested"))
	identities := [...]error{nil, errors.New("same"), errors.New("same"), typedNil, nested}
	add := func(ids []int) {
		fmt.Fprint(&input, "1")
		var wantIDs []int
		var supplied []error
		for _, id := range ids {
			supplied = append(supplied, identities[id])
			fmt.Fprintf(&input, " %d", id)
			if id != 0 {
				wantIDs = append(wantIDs, id)
			}
		}
		input.WriteByte('\n')
		got := errors.Join(supplied...)
		if len(wantIDs) == 0 {
			if got != nil {
				log.Fatalf("Join(%v) returned nonnil", ids)
			}
			expected = append(expected, "nil")
			return
		}
		wrapper, ok := got.(interface{ Unwrap() []error })
		if !ok {
			log.Fatalf("Join(%v) did not return a multi-wrapper", ids)
		}
		children := wrapper.Unwrap()
		if len(children) != len(wantIDs) || cap(children) != len(wantIDs) {
			log.Fatalf("Join(%v) returned len=%d cap=%d", ids, len(children), cap(children))
		}
		for i, child := range children {
			if child != identities[wantIDs[i]] {
				log.Fatalf("Join(%v) changed child %d", ids, i)
			}
		}
		for i := range supplied {
			if supplied[i] != identities[ids[i]] {
				log.Fatalf("Join(%v) changed the input at %d", ids, i)
			}
			supplied[i] = nil
		}
		var want strings.Builder
		fmt.Fprintf(&want, "join %d", len(wantIDs))
		for i, id := range wantIDs {
			if children[i] != identities[id] {
				log.Fatalf("Join(%v) aliased input storage", ids)
			}
			fmt.Fprintf(&want, " %d", id)
		}
		expected = append(expected, want.String())
	}
	for _, ids := range [][]int{nil, {}, {0}, {0, 0}, {1}, {3}, {4}, {0, 2, 1, 0, 2, 3, 4}} {
		add(ids)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			ids := make([]int, random.IntN(33))
			for i := range ids {
				ids[i] = random.IntN(len(identities))
			}
			add(ids)
		}
	}
	for i, got := range check.LeanRows("godiff-errors-join", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("row %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d exact errors.Join profiles agreed\n", len(expected))
}
