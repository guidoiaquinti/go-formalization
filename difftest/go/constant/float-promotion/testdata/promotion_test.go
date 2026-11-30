package constant

import (
	"encoding/gob"
	"errors"
	"io"
	"math/big"
	"os"
	"testing"
)

func TestGoLeanFloatPromotion(t *testing.T) {
	type row struct {
		Integer, Numerator, Denominator, Want string
	}
	file, err := os.Open(os.Getenv("GOLEAN_CONSTANT_FLOAT_PROMOTION"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	parse := func(raw string) *big.Int {
		n, ok := new(big.Int).SetString(raw, 10)
		if !ok {
			t.Fatalf("invalid integer %q", raw)
		}
		return n
	}
	observe := func(value floatVal) string {
		f := value.val
		if f.Prec() != 512 || f.Mode() != big.ToNearestEven || f.Sign() == 0 && f.Signbit() {
			t.Fatalf("wrong precision, mode, or zero sign: %v", f)
		}
		r, _ := f.Rat(nil)
		return r.Num().String() + "/" + r.Denom().String()
	}
	for i := 0; ; i++ {
		var c row
		if err := decoder.Decode(&c); errors.Is(err, io.EOF) {
			t.Logf("itof and rtof matched %d rows", i)
			break
		} else if err != nil {
			t.Fatal(err)
		}
		integer := parse(c.Integer)
		rational := new(big.Rat).SetFrac(parse(c.Numerator), parse(c.Denominator))
		got := observe(itof(intVal{integer})) + "|" + observe(rtof(ratVal{rational}))
		if got != c.Want {
			t.Fatalf("row %d: Go got %s, Lean got %s", i, got, c.Want)
		}
		if integer.String() != c.Integer || rational.Num().String() != c.Numerator ||
			rational.Denom().String() != c.Denominator {
			t.Fatalf("row %d: conversion mutated its input", i)
		}
	}
}
