package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type command struct {
	Op, Pkg, Name, Arg int
}

type fixture struct {
	Initial  [3]bool
	Commands []command
	Want     string
}

var dictionary = []string{"", "a", "b", "x/y", "\xff\x00", "é", "x", "base"}

type record struct {
	pkg, name string
	captured  bool
	cell      int
}

func nameWire(v string) string {
	parts := make([]string, len(v))
	for i := range len(v) {
		parts[i] = strconv.Itoa(int(v[i]))
	}
	return "x" + strings.Join(parts, ",")
}

func stateWire(entries []record, cells [3]bool) string {
	var records []string
	for _, e := range entries {
		records = append(records, fmt.Sprintf("%s:%s:%t:%d", nameWire(e.pkg), nameWire(e.name), e.captured, e.cell))
	}
	return fmt.Sprintf("%t,%t,%t;%s", cells[0], cells[1], cells[2], strings.Join(records, "/"))
}

func expected(row fixture) string {
	var result []string
	cells := row.Initial
	var entries []record
	for _, cmd := range row.Commands {
		p, n := dictionary[cmd.Pkg], dictionary[cmd.Name]
		var packageRows []record
		var matched []record
		for _, entry := range entries {
			if entry.pkg == p {
				packageRows = append(packageRows, entry)
				if entry.name == n {
					matched = append(matched, entry)
				}
			}
		}
		value := "ok"
		switch cmd.Op {
		case 0:
			switch {
			case strings.Contains(p, "/"):
				value = "panic:impl: package name must not contain slashes"
			case cmd.Arg < 0:
				value = "panic:nil toggle"
			default:
				entries = append(entries, record{p, n, cells[cmd.Arg], cmd.Arg})
			}
		case 1:
			var pkgs []string
			for _, r := range entries {
				label := nameWire(r.pkg)
				if !slices.Contains(pkgs, label) {
					pkgs = append(pkgs, label)
				}
			}
			value = strings.Join(pkgs, "/")
		case 2:
			var names []string
			for _, r := range packageRows {
				names = append(names, nameWire(r.name))
			}
			value = strings.Join(names, "/")
		case 3:
			if len(matched) == 0 {
				value = "panic:unknown implementation"
			} else {
				value = strconv.FormatBool(matched[0].captured)
			}
		case 4:
			if n == "" {
				for _, r := range packageRows {
					cells[r.cell] = false
				}
				value = "true"
			} else if len(matched) == 0 {
				value = "panic:unknown implementation"
			} else if !matched[0].captured {
				value = "false"
			} else {
				toggles := make(map[int]bool)
				for _, r := range packageRows {
					toggles[r.cell] = r.name == n
				}
				for cell, on := range toggles {
					cells[cell] = on
				}
				value = "true"
			}
		case 5:
			if len(packageRows) != 0 {
				first := packageRows[0]
				cells[first.cell] = first.captured
			}
		case 6:
			cells[cmd.Arg] = cmd.Name != 0
		}
		result = append(result, value+"#"+stateWire(entries, cells))
	}
	return strings.Join(result, "|")
}

func main() {
	var rows []fixture
	for mask := range 8 {
		before := [3]bool{mask&1 != 0, mask&2 != 0, mask&4 != 0}
		for p := range dictionary {
			for n := range dictionary {
				for cell := -1; cell < 3; cell++ {
					rows = append(rows, fixture{Initial: before, Commands: []command{
						{1, 0, 0, 0}, {2, p, 0, 0}, {3, p, n, 0}, {4, p, 0, 0}, {5, p, 0, 0}, {0, p, n, cell}, {0, p, n, 1},
						{0, p, 6, 2}, {0, 2, 7, 1}, {1, 0, 0, 0}, {2, p, 0, 0}, {6, 0, 0, 1},
						{3, p, n, 0}, {4, p, n, 0}, {4, p, 0, 0}, {5, p, 0, 0}, {3, p, n, 0}, {2, 2, 0, 0},
					}})
				}
			}
		}
	}
	boundaries := len(rows)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			row := fixture{Initial: [3]bool{random.Intn(2) != 0, random.Intn(2) != 0, random.Intn(2) != 0}}
			pkg, name := random.Intn(len(dictionary)), random.Intn(len(dictionary))
			for range 6 + random.Intn(10) {
				op, p, n, arg := random.Intn(7), random.Intn(len(dictionary)), random.Intn(len(dictionary)), random.Intn(3)
				if i%2 == 0 {
					p, n = pkg, name
				}
				if op == 0 && random.Intn(6) == 0 {
					arg = -1
				}
				row.Commands = append(row.Commands, command{op, p, n, arg})
			}
			rows = append(rows, row)
		}
	}
	var input bytes.Buffer
	for _, r := range rows {
		for i, on := range r.Initial {
			if i > 0 {
				input.WriteByte(' ')
			}
			if on {
				input.WriteByte('1')
			} else {
				input.WriteByte('0')
			}
		}
		for _, c := range r.Commands {
			fmt.Fprintf(&input, " %d %d %d %d", c.Op, c.Pkg, c.Name, c.Arg)
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-crypto-impl")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-crypto-internal-impl-registry", len(rows), &input) {
		row := rows[i]
		row.Want = expected(row)
		if lean != row.Want {
			log.Fatalf("row %d %+v: Lean %q", i, row, lean)
		}
		must(encoder.Encode(row))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_CRYPTO_IMPL_REGISTRY", file.Name()))
	must(check.TestInPackage("crypto/internal/impl", "TestGoLeanImplementationRegistry",
		"difftest/crypto/internal/impl/registry/testdata/registry_test.go"))
	fmt.Printf("%d registry sequences agree, including %d boundaries and seeds 17, 2718, 65537\n", len(rows), boundaries)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
