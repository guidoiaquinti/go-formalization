package main

import (
	"errors"
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type plain struct{}

func (*plain) Error() string { panic("Unwrap must not call Error") }

type single struct {
	calls      *int
	result     error
	panicValue *int
}

func (*single) Error() string { panic("Unwrap must not call Error") }

func (s *single) Unwrap() error {
	(*s.calls)++
	if s.panicValue != nil {
		panic(s.panicValue)
	}
	return s.result
}

type multi struct{ calls *int }

func (*multi) Error() string { panic("Unwrap must not call Error") }

func (m *multi) Unwrap() []error {
	(*m.calls)++
	return []error{errors.New("child")}
}

func call(err error) (result error, panicValue any) {
	defer func() { panicValue = recover() }()
	return errors.Unwrap(err), nil
}

func main() {
	var input strings.Builder
	var expected []string
	var calls, panicValue int
	var typedPlain *plain
	var typedMulti *multi
	var typedSingle *single
	first, second := errors.New("same"), errors.New("same")
	identities := []error{nil, first, second, typedPlain, errors.Join(first, second), &single{}}
	add := func(err error, row, outcome string, wantCalls int, want error, checkPanic bool) {
		calls = 0
		result, observedPanic := call(err)
		nativePanic := observedPanic != nil
		if calls != wantCalls || result != want || nativePanic != checkPanic {
			log.Fatalf("Unwrap(%T), case %q: calls=%d, result type=%T, panic=%t", err, row, calls, result, nativePanic)
		}
		fmt.Fprintln(&input, row)
		expected = append(expected, fmt.Sprintf("%d %s", wantCalls, outcome))
	}
	for _, err := range []error{nil, first, typedPlain, typedMulti, &multi{&calls}, identities[4]} {
		add(err, "0", "nil", 0, nil, false)
	}
	// The selected typed-nil receiver attempts to access its fields and panics.
	// Its method body never reaches the instrumented counter.
	result, observedPanic := call(typedSingle)
	if result != nil || observedPanic == nil {
		log.Fatal("typed nil single-method receiver did not panic")
	}
	calls = 0
	delegate := &single{calls: &calls, panicValue: &panicValue}
	add(delegate, "1 0", "panic", 1, nil, true)
	if _, observedPanic := call(delegate); observedPanic != &panicValue {
		log.Fatal("delegate panic did not retain its payload")
	}
	add(&single{calls: &calls}, "1 1", "nil", 1, nil, false)
	for id, result := range identities[1:] {
		id++
		add(&single{calls: &calls, result: result}, fmt.Sprintf("1 2 %d", id), fmt.Sprintf("result %d", id), 1, result, false)
	}
	for i, got := range check.LeanRows("godiff-errors-unwrap", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("row %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d exact errors.Unwrap profiles and typed nil dispatch probe agreed\n", len(expected))
}
