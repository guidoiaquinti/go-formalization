package main

import (
	"bytes"
	"fmt"
	"log"
	"math/rand/v2"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	var input bytes.Buffer
	var want []string
	add := func(op, kind int, value int64) {
		fmt.Fprintf(&input, "%d %d %d\n", op, kind, value)
		state := "2 1 2 1 true 255 1 2"
		if kind != 0 && op == 0 {
			state = "0 0 0 0 false 0 1 0"
		}
		token, repanic := int64(2), "-"
		switch kind {
		case 1:
			token = value
		case 2:
			repanic = fmt.Sprintf("tabwriter: panic during %s (%d)", [...]string{"Flush", "Write", "Other"}[op], value)
		}
		want = append(want, fmt.Sprintf("%s|%d|%s", state, token, repanic))
	}
	for op := range 3 {
		add(op, 0, 0)
		add(op, 1, 0)
		add(op, 1, 1)
		add(op, 2, -1)
		add(op, 2, 0)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			op, kind, value := random.IntN(3), random.IntN(3), int64(random.Uint64())
			if kind == 1 {
				value &= 1
			}
			add(op, kind, value)
		}
	}
	for i, got := range check.LeanRows("godiff-tabwriter-handle-panic", len(want), &input) {
		if got != want[i] {
			log.Fatalf("case %d: Lean returned %q, want %q", i, got, want[i])
		}
	}
	const fixture = "difftest/text/tabwriter/handle-panic/testdata/handle_panic_test.go"
	if err := check.TestInPackage("text/tabwriter", "TestGoLeanHandlePanic", fixture); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Go and Lean matched handlePanic on %d cases\n", len(want))
}
