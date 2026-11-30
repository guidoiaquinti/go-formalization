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
	Kind, Offset int
	Value, Want  string
}

func main() {
	f, err := os.CreateTemp("", "golean-civil-parse-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, r := range rows {
			fmt.Fprint(&input, strconv.IntSize, " ", r.Kind, " ", r.Offset)
			for _, b := range []byte(r.Value) {
				fmt.Fprint(&input, " ", b)
			}
			fmt.Fprintln(&input)
		}
		for i, want := range check.LeanRows("godiff-time-civil-parse", len(rows), &input) {
			r := rows[i]
			r.Want = want
			must(enc.Encode(r))
		}
		fmt.Printf("civil parse %s: %d rows\n", label, len(rows))
	}
	var fixed []fixture
	for _, d := range []string{"0000-02-29", "1900-02-29", "2000-02-29", "2020-12-31", "2020-00-01", "1999-12-00", "9999-12-31", "1970-01-01"} {
		for _, clk := range []string{"00:00:00", "12:00:00", "23:59:59.123456789123", "04:05:06,01", "24:00:00", "04:60:00", "04:05:60", "04:05:06."} {
			for _, off := range []int{-3600, 0, 3600} {
				for kind, value := range []string{d, clk, d + " " + clk, clk + " PM", d + " " + clk + " TST", d + " " + clk + " +01:00"} {
					fixed = append(fixed, fixture{Kind: kind, Offset: off, Value: value})
				}
			}
		}
	}
	for kind := range 6 {
		fixed = append(fixed, fixture{Kind: kind}, fixture{Kind: kind, Value: "x"})
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				kind := rng.Intn(6)
				date := fmt.Sprintf("%04d-%02d-%02d", rng.Intn(10000), rng.Intn(14), rng.Intn(33))
				hour := rng.Intn(25)
				if kind == 3 {
					hour = rng.Intn(13)
					if hour == 0 {
						hour = 1
					}
				}
				clk := fmt.Sprintf("%02d:%02d:%02d", hour, rng.Intn(61), rng.Intn(61))
				if i%3 == 0 {
					clk += fmt.Sprintf(".%012d", rng.Int63n(1000000000000))
				}
				if i%3 == 1 {
					clk += fmt.Sprintf(",%03d", rng.Intn(1000))
				}
				off := (rng.Intn(2879) - 1439) * 60
				numeric := "+"
				minutes := off / 60
				if minutes < 0 {
					numeric = "-"
					minutes = -minutes
				}
				numeric += fmt.Sprintf("%02d:%02d", minutes/60, minutes%60)
				value := []string{date, clk, date + " " + clk, clk + []string{" AM", " PM"}[rng.Intn(2)],
					date + " " + clk + []string{" UTC", " TST", " ABC"}[rng.Intn(3)], date + " " + clk + " " + numeric}[kind]
				if i%2 == 0 {
					off = (rng.Intn(2879) - 1439) * 60
				}
				rows[i] = fixture{Kind: kind, Offset: off, Value: value}
			}
			compare(fmt.Sprintf("%d/%d", seed, block), rows)
		}
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TIME_CIVIL_PARSE", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanCivilParse", "difftest/time/civil-parse/testdata/export_test.go", "difftest/time/civil-parse/testdata/civil_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
