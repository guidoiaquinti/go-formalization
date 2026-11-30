package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mode, Size, Issue int
	Input, Output     string
}

func run() error {
	var rows []fixture
	var input bytes.Buffer
	add := func(mode int, src, output string, size, issue int) {
		rows = append(rows, fixture{mode, size, issue, src, "#" + output})
		fmt.Fprint(&input, mode)
		for _, b := range []byte(src) {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
	}
	for mode := range 4 {
		add(mode, "", "", 0, 1)
		add(mode, " true", "", 0, 2)
		add(mode, "]", "", 0, 2)
		add(mode, "nul", "", 3, 1)
		add(mode, "trXe", "", 2, 2)
		add(mode, "false!", "false", 5, 0)
		add(mode, "true null", "true", 4, 0)
		add(mode, "{} junk", "{}", 2, 0)
		add(mode, "[] junk", "[]", 2, 0)
		escaped, html := `"a"`, `"<"`
		if mode == 1 {
			escaped = `"\u0061"`
		}
		if mode == 3 {
			html = `"\u003c"`
		}
		add(mode, `"\u0061"x`, escaped, 8, 0)
		add(mode, `"<"!`, html, 3, 0)
		number := "1.00e0"
		if mode == 2 {
			number = "1"
		}
		add(mode, "1.00e0!", number, 6, 0)
	}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 20_000 {
			mode := rng.Intn(4)
			literal := []string{"null", "false", "true"}[rng.Intn(3)]
			switch rng.Intn(5) {
			case 0:
				add(mode, literal+"!", literal, len(literal), 0)
			case 1:
				n := rng.Intn(len(literal)-1) + 1
				add(mode, literal[:n], "", n, 1)
			case 2:
				n := rng.Intn(len(literal)-1) + 1
				add(mode, literal[:n]+"X"+literal[n+1:], "", n, 2)
			case 3:
				n := strconv.Itoa(rng.Intn(1_000_000))
				add(mode, n+"!", n, len(n), 0)
			case 4:
				raw := strconv.Quote("text " + strconv.Itoa(rng.Intn(100_000)))
				add(mode, raw+"!", raw, len(raw), 0)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-jsontext-reformat-value", len(rows), &input) {
		r := rows[i]
		octets := make([]string, len(r.Output))
		for j, b := range []byte(r.Output) {
			octets[j] = strconv.Itoa(int(b))
		}
		if want := fmt.Sprintf("%d %d|%s", r.Size, r.Issue, strings.Join(octets, ",")); want != got {
			return fmt.Errorf("row %d %+v: Lean %q, want %q", i, r, got, want)
		}
	}
	f, err := os.CreateTemp("", "golean-reformat-value-*")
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
	if err := os.Setenv("GOLEAN_REFORMAT_VALUE", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/jsontext", "TestGoLeanReformatValue",
		"difftest/encoding/json/jsontext/reformat-value/testdata/reformat_test.go")
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
