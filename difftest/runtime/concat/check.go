package main

import (
	"bufio"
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
	Mode, Buffer int
	Args         []string
	Want         string
}

func expected(r fixture) string {
	text := strings.Join(r.Args, "")
	nonempty := 0
	for _, a := range r.Args {
		if a != "" {
			nonempty++
		}
	}
	storage := 3
	cleared := false
	switch {
	case text == "":
		storage = 0
	case r.Mode < 5 && nonempty == 1:
		storage = 1
	case r.Buffer != 0 && len(text) <= 32:
		storage = 2
		cleared = r.Mode >= 5
	}
	values := make([]string, len(text))
	for i := range len(text) {
		values[i] = strconv.Itoa(int(text[i]))
	}
	return fmt.Sprintf("%d|%t|%s", storage, cleared, strings.Join(values, ","))
}

func main() {
	file, err := os.CreateTemp("", "golean-concat-*.gob")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for i := range rows {
			r := &rows[i]
			r.Want = expected(*r)
			must(enc.Encode(r))
			fmt.Fprint(&input, r.Mode, " ", r.Buffer, " ", len(r.Args))
			for _, s := range r.Args {
				fmt.Fprint(&input, " ", len(s))
				for j := range len(s) {
					fmt.Fprint(&input, " ", s[j])
				}
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-runtime-concat", len(rows), &input) {
			if r := rows[i]; got != r.Want {
				log.Fatalf("%s row %d: Lean %q, want %q", label, i, got, r.Want)
			}
		}
		fmt.Printf("%s: %d Lean concatenation receipts\n", label, len(rows))
	}
	pool := []string{"", "A", "\xff\x00", strings.Repeat("a", 15), strings.Repeat("b", 16), strings.Repeat("c", 17), strings.Repeat("d", 32), strings.Repeat("e", 33)}
	for mode := range 10 {
		n := mode%5 + 1
		if n == 1 {
			n = 6
		}
		var fixed []fixture
		for buffer := range 2 {
			fixed = append(fixed, fixture{mode, buffer, make([]string, n), ""})
			for _, a := range pool {
				for _, b := range pool {
					args := make([]string, n)
					args[0], args[n-1] = a, b
					fixed = append(fixed, fixture{mode, buffer, args, ""})
				}
			}
			if n == 6 {
				fixed = append(fixed, fixture{mode, buffer, nil, ""})
			}
		}
		compare(fmt.Sprintf("mode=%d boundary", mode), fixed)
		for _, seed := range []int64{17, 2718, 65537} {
			rng := rand.New(rand.NewSource(seed))
			for block := range 4 {
				rows := make([]fixture, 5000)
				for i := range rows {
					width := n
					if n == 6 {
						width = rng.Intn(9)
					}
					args := make([]string, width)
					for j := range args {
						if (i+j)%4 == 0 {
							continue
						}
						data := make([]byte, rng.Intn(24))
						_, _ = rng.Read(data)
						args[j] = string(data)
					}
					rows[i] = fixture{mode, rng.Intn(2), args, ""}
				}
				compare(fmt.Sprintf("mode=%d seed=%d block=%d", mode, seed, block), rows)
			}
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_RUNTIME_CONCAT", file.Name()))
	const data = "difftest/runtime/concat/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanConcat", data+"export_test.go", data+"concat_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
