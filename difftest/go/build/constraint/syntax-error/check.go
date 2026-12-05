package main

import (
	"bytes"
	"fmt"
	"go/build/constraint"
	"log"
	"math"
	"math/rand"
	"runtime"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func call(receiver *constraint.SyntaxError) (message string, raised any) {
	defer func() { raised = recover() }()
	return receiver.Error(), nil
}

func main() {
	var wire bytes.Buffer
	var expected []string
	record := func(receiver *constraint.SyntaxError) {
		got, raised := call(receiver)
		if receiver == nil {
			if _, ok := raised.(runtime.Error); !ok {
				log.Fatalf("nil receiver: expected runtime panic, got %v", raised)
			}
			fmt.Fprintln(&wire, "0 0")
			expected = append(expected, "panic")
			return
		}
		if raised != nil || got != receiver.Err {
			log.Fatalf("offset %d: got %q with panic %v, want %q", receiver.Offset, got, raised, receiver.Err)
		}
		fmt.Fprint(&wire, "1 ", receiver.Offset)
		var encoded strings.Builder
		encoded.WriteString("ok")
		for _, b := range []byte(receiver.Err) {
			fmt.Fprint(&wire, " ", b)
			fmt.Fprint(&encoded, " ", b)
		}
		fmt.Fprintln(&wire)
		expected = append(expected, encoded.String())
	}

	record(nil)
	for _, offset := range []int{math.MinInt, -1, 0, 1, math.MaxInt} {
		for _, message := range []string{"", "unexpected token", "\x00\xff", "日本語", "\n\r\t"} {
			record(&constraint.SyntaxError{Offset: offset, Err: message})
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			message := make([]byte, random.Intn(80))
			random.Read(message)
			record(&constraint.SyntaxError{Offset: int(random.Uint64()), Err: string(message)})
		}
	}
	for i, got := range check.LeanRows("godiff-constraint-syntax-error", len(expected), &wire) {
		if got != expected[i] {
			log.Fatalf("row %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean syntax-error cases matched\n", len(expected))
}
