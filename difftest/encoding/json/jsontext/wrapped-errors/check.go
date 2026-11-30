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
	Present             bool
	Mode, Kind          int
	Action, Value, Text string
	Want                string
}

func expected(c fixture) string {
	isIO := c.Kind == 1 || c.Kind == 2
	if !c.Present {
		return fmt.Sprintf("panic panic panic panic panic %t", isIO)
	}
	formatIO, formatNum := "panic", "panic"
	if c.Mode == 1 || c.Mode == 3 {
		formatIO = fmt.Sprintf("x%x", "jsontext: "+c.Action+" error: "+c.Text)
		formatNum = fmt.Sprintf("x%x", "jsontext.Token("+c.Value+")."+c.Action+" error: "+c.Text)
	}
	identity := strconv.Itoa(c.Mode)
	return fmt.Sprintf("%s %s %s %s %s %t", formatIO, formatNum, identity, identity, identity, isIO)
}

func main() {
	var cases []fixture
	for _, present := range []bool{false, true} {
		for mode := range 5 {
			for kind := range 5 {
				for _, action := range []string{"", "read", "Uint", "raw\x00\xff\n"} {
					for _, value := range []string{"", "1e1000", "ü\xff"} {
						cases = append(cases, fixture{Present: present, Mode: mode, Kind: kind,
							Action: action, Value: value, Text: action + value})
					}
				}
			}
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		text := func() string {
			raw := make([]byte, random.Intn(15))
			random.Read(raw)
			return string(raw)
		}
		for range 20_000 {
			cases = append(cases, fixture{Present: random.Intn(4) != 0, Mode: random.Intn(5), Kind: random.Intn(5),
				Action: text(), Value: text(), Text: text()})
		}
	}

	var input bytes.Buffer
	for _, c := range cases {
		present := 0
		if c.Present {
			present = 1
		}
		fmt.Fprint(&input, present, " ", c.Mode, " ", c.Kind, " ", len(c.Action), " ", len(c.Value))
		for _, field := range []string{c.Action, c.Value, c.Text} {
			for i := range len(field) {
				fmt.Fprint(&input, " ", field[i])
			}
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-jsontext-wrapped-errors")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-jsontext-wrapped-errors", len(cases), &input) {
		c := cases[i]
		c.Want = expected(c)
		if lean != c.Want {
			log.Fatalf("case %+v: Lean got %q", c, lean)
		}
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_JSONTEXT_WRAPPED_ERRORS", file.Name()))
	must(check.TestInPackage("encoding/json/jsontext", "TestGoLeanWrappedErrors",
		"difftest/encoding/json/jsontext/wrapped-errors/testdata/wrapped_errors_test.go"))
	fmt.Printf("%d wrapped-error cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
