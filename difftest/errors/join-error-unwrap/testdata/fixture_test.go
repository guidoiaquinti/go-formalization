package errors_test

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
	"unsafe"
)

func TestGoLeanJoinErrorUnwrap(t *testing.T) {
	var rows strings.Builder
	returned := false
	func() {
		defer func() { recover() }()
		errors.GoLeanJoinErrorUnwrap(nil, true)
		returned = true
	}()
	if returned {
		t.Fatal("nil joinError receiver returned")
	}
	rows.WriteString("0|panic\n")
	if got := errors.GoLeanJoinErrorUnwrap(nil, false); got != nil {
		t.Fatal("nil stored slice returned as nonnil")
	}
	rows.WriteString("1|nil\n")

	first, second := errors.New("same message"), errors.New("same message")
	identities := [...]error{nil, first, second}
	add := func(capacity int, ids []int) {
		stored := make([]error, len(ids), capacity)
		fmt.Fprintf(&rows, "2 %d", capacity)
		for i, id := range ids {
			stored[i] = identities[id]
			fmt.Fprintf(&rows, " %d", id)
		}
		got := errors.GoLeanJoinErrorUnwrap(stored, false)
		if got == nil || cap(got) != capacity || len(got) != len(ids) {
			t.Fatalf("slice descriptor differs for cap=%d ids=%v", capacity, ids)
		}
		if capacity > 0 && unsafe.SliceData(got) != unsafe.SliceData(stored) {
			t.Fatalf("Unwrap detached the backing storage for cap=%d ids=%v", capacity, ids)
		}
		fmt.Fprintf(&rows, "|slice 1 %d", cap(got))
		for i, err := range got {
			if err != identities[ids[i]] {
				t.Fatalf("Unwrap changed entry %d for ids=%v", i, ids)
			}
			fmt.Fprintf(&rows, " %d", ids[i])
		}
		rows.WriteByte('\n')
	}
	add(0, nil)
	add(5, nil)
	add(3, []int{1, 0, 2})
	add(3, []int{2, 2, 1})
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			ids := make([]int, random.IntN(33))
			for i := range ids {
				ids[i] = random.IntN(len(identities))
			}
			add(len(ids)+random.IntN(9), ids)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_JOIN_ERROR_UNWRAP_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
