package main

import (
	"fmt"
	"log"
	"math/rand/v2"
	"reflect"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var kindNames = []string{
	"zero", "bool", "int", "int8", "int16", "int32", "int64", "uint",
	"uint8", "uint16", "uint32", "uint64", "uintptr", "float32", "float64",
	"complex64", "complex128", "array", "chan", "func", "interface", "map",
	"ptr", "slice", "string", "struct", "unsafe.Pointer",
}

func specification(method string, kind uint) string {
	name := "kind" + strconv.Itoa(int(kind))
	if kind < uint(len(kindNames)) {
		name = kindNames[kind]
	}
	return fmt.Sprintf("reflect: call of %s on %s Value", method, name)
}

func encoded(text string) string {
	fields := make([]string, len(text))
	for i := 0; i < len(text); i++ {
		fields[i] = strconv.Itoa(int(text[i]))
	}
	return strings.Join(fields, ".")
}

func run() error {
	var input strings.Builder
	var wants []string
	add := func(method string, kind uint) error {
		want := specification(method, kind)
		fixture := reflect.ValueError{Method: method, Kind: reflect.Kind(kind)}
		if got := fixture.Error(); got != want {
			return fmt.Errorf("method %q kind %d: Go returned %q, want %q", method, kind, got, want)
		}
		fmt.Fprintf(&input, "%d %d", strconv.IntSize, kind)
		for _, point := range method {
			fmt.Fprintf(&input, " %d", point)
		}
		input.WriteByte('\n')
		wants = append(wants, encoded(want))
		return nil
	}

	methods := []string{"", "reflect.Value.Bool", "reflect.Value.Elem", "Ω.方法🙂", "\x00\n\r", " on invalid Value "}
	for _, method := range methods {
		for kind := range uint(32) {
			if err := add(method, kind); err != nil {
				return err
			}
		}
		sign := uint(1) << (strconv.IntSize - 1)
		for _, kind := range []uint{sign - 1, sign, sign + 1, ^uint(0) - 1, ^uint(0)} {
			if err := add(method, kind); err != nil {
				return err
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 512))
		const alphabet = "A.Z09 Ω🙂\x00\n"
		points := []rune(alphabet)
		for range 17000 {
			method := make([]rune, random.IntN(21))
			for i := range method {
				method[i] = points[random.IntN(len(points))]
			}
			kind := uint(random.Uint64())
			if random.IntN(2) == 0 {
				kind = uint(random.IntN(32))
			}
			if err := add(string(method), kind); err != nil {
				return err
			}
		}
	}
	for i, got := range check.LeanRows("godiff-reflect-value-error", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			return fmt.Errorf("case %d: Lean bytes %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d ValueError.Error messages.\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
