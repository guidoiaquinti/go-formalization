package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Input           string
	Duplicate, UTF8 bool
	Want            bool
}

func run() error {
	var input bytes.Buffer
	var outputs []string
	for value := range 3 {
		for next := range 3 {
			fmt.Fprintln(&input, value, next)
			outputs = append(outputs, strconv.FormatBool(value == 0 && next == 1))
		}
	}
	for i, got := range check.LeanRows("godiff-jsontext-value-is-valid", len(outputs), &input) {
		if got != outputs[i] {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, outputs[i])
		}
	}

	var rows []fixture
	add := func(mode int, a, b, whitespace string, duplicate, utf8 bool) {
		var value string
		var want bool
		switch mode {
		case 0:
			value, want = a, true
		case 1:
			value, want = "["+a+","+b+"]", true
		case 2:
			value, want = "{\"a\":"+a+",\"b\":"+b+"}", true
		case 3:
			value, want = "{\"a\":"+a+",\"\\u0061\":"+b+"}", duplicate
		case 4:
			value, want = "\"\xff\"", utf8
		case 5:
			value = a + " " + b
		case 6:
			value = a + " #"
		case 7:
			value = "[" + a + ",]"
		case 8:
			value = "{\"a\":"
		case 9:
			value = ""
		}
		rows = append(rows, fixture{whitespace + value + whitespace, duplicate, utf8, want})
	}
	for mode := range 10 {
		for flags := range 4 {
			add(mode, "null", "\"x\"", " \r\n\t", flags&1 != 0, flags&2 != 0)
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		atom := func() string {
			switch rng.Intn(5) {
			case 0:
				return strconv.FormatInt(int64(rng.Uint64()), 10)
			case 1:
				return strconv.Quote("text " + strconv.Itoa(rng.Intn(100000)))
			case 2:
				return strconv.FormatBool(rng.Intn(2) == 0)
			case 3:
				return "[null,{}]"
			default:
				return "null"
			}
		}
		spaces := []string{"", "\r\n", " \t"}
		for range 20_000 {
			add(rng.Intn(10), atom(), atom(), spaces[rng.Intn(len(spaces))], rng.Intn(2) == 0, rng.Intn(2) == 0)
		}
	}

	f, err := os.CreateTemp("", "golean-value-is-valid-*")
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
	if err := os.Setenv("GOLEAN_VALUE_IS_VALID", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/jsontext", "TestGoLeanValueIsValid",
		"difftest/encoding/json/jsontext/value-is-valid/testdata/valid_test.go")
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
