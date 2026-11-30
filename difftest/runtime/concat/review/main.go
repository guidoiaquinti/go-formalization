package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mode, Buffer int
	Args         []string
	Want         string
}

type alternative struct {
	fixture
	wrong string
}

func receipt(storage int, cleared bool, text string) string {
	octets := make([]string, len(text))
	for i, b := range []byte(text) {
		octets[i] = strconv.Itoa(int(b))
	}
	return fmt.Sprintf("%d|%t|%s", storage, cleared, strings.Join(octets, ","))
}

func cases() []alternative {
	var rows []alternative
	for mode := range 10 {
		arity := mode%5 + 1
		if arity == 1 {
			arity = 6
		}
		byteMode := mode >= 5
		add := func(buffer int, args []string, want, wrong string) {
			rows = append(rows, alternative{fixture{mode, buffer, args, want}, wrong})
		}
		add(1, make([]string, arity), "0|false|", "2|false|")
		single := make([]string, arity)
		single[arity-1] = "\xff\x00"
		if byteMode {
			add(1, single, "2|true|255,0", "1|false|255,0")
		} else {
			add(1, single, "1|false|255,0", "2|false|255,0")
		}
		width32 := make([]string, arity)
		width32[0], width32[arity-1] = "A", strings.Repeat("b", 30)+"\xff"
		text32 := "A" + strings.Repeat("b", 30) + "\xff"
		add(1, width32, receipt(2, byteMode, text32), receipt(3, false, text32))
		width33 := make([]string, arity)
		width33[0], width33[arity-1] = "A", strings.Repeat("b", 31)+"\xff"
		text33 := "A" + strings.Repeat("b", 31) + "\xff"
		add(1, width33, receipt(3, false, text33), receipt(2, byteMode, text33))
		ordered := []string{"A", "B", "C", "D", "E", "F"}[:arity]
		text := "ABCDEF"[:arity]
		add(0, ordered, receipt(3, false, text), receipt(3, false, "B"+text[1:]))
		add(1, ordered, receipt(2, byteMode, text), receipt(2, !byteMode, text))
	}
	return rows
}

func main() {
	rows := cases()
	file, err := os.CreateTemp("", "golean-runtime-concat-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input bytes.Buffer
	for _, r := range rows {
		must(enc.Encode(r.fixture))
		fmt.Fprint(&input, r.Mode, " ", r.Buffer, " ", len(r.Args))
		for _, arg := range r.Args {
			fmt.Fprint(&input, " ", len(arg))
			for _, value := range []byte(arg) {
				fmt.Fprint(&input, " ", value)
			}
		}
		fmt.Fprintln(&input)
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_RUNTIME_CONCAT", file.Name()))
	const data = "difftest/runtime/concat/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanConcat", data+"export_test.go", data+"concat_test.go"))
	for i, got := range check.LeanRows("godiff-runtime-concat", len(rows), &input) {
		if got != rows[i].Want || got == rows[i].wrong {
			log.Fatalf("row %d: got %q, want %q, alternative %q", i, got, rows[i].Want, rows[i].wrong)
		}
	}
	log.Printf("%d independent Go and Lean controls rejected %d altered outcomes", len(rows), len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
