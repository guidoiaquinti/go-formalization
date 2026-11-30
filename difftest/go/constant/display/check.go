package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	A, B, C, Prefix []byte
	Want            string
}

func renderBytes(raw []byte) string {
	parts := make([]string, len(raw))
	for i, x := range raw {
		parts[i] = strconv.Itoa(int(x))
	}
	return strings.Join(parts, ",")
}

func renderRunes(raw string) string {
	var parts []string
	for _, x := range raw {
		parts = append(parts, strconv.Itoa(int(x)))
	}
	return strings.Join(parts, ",")
}

func short(s string) string {
	runes := []rune(s)
	if len(runes) <= 72 {
		return s
	}
	return string(runes[:69]) + "..."
}

func specification(f fixture, out *bytes.Buffer) string {
	raw := string(f.A) + string(f.B) + string(f.C)
	quote := strconv.Quote(raw)
	// Model an independent complex value whose real and imaginary
	// components have their own display and exact renderings.
	a, b := strconv.Quote(string(f.A)), strconv.Quote(string(f.B)+string(f.C))
	input := []string{renderBytes(f.A), renderBytes(f.B), renderBytes(f.C), renderBytes(f.Prefix),
		renderRunes(quote), renderRunes(short(a)), renderRunes(short(b)), renderRunes(a), renderRunes(b)}
	line := strings.Join(input, ",1114112,")
	fmt.Fprintln(out, strings.Join(strings.Fields(strings.ReplaceAll(line, ",", " ")), " "))
	ar, br, cr, pr := input[0], input[1], input[2], input[3]
	return strings.Join([]string{strings.Join([]string{cr, br, ar}, ";"), strings.Join([]string{pr, cr, br, ar}, ";"),
		renderRunes(short(quote)), renderRunes(quote), renderRunes("(" + short(a) + " + " + short(b) + "i)"), renderRunes("(" + a + " + " + b + "i)")}, "|")
}

func main() {
	file, err := os.CreateTemp("", "golean-constant-display-")
	must(err)
	defer os.Remove(file.Name())
	buffered := bufio.NewWriter(file)
	enc := json.NewEncoder(buffered)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for i := range rows {
			rows[i].Want = specification(rows[i], &input)
		}
		for i, c := range check.LeanRows("godiff-go-constant-display", len(rows), &input) {
			if c != rows[i].Want {
				log.Fatalf("%s row %d: Lean %q, want %q", label, i, c, rows[i].Want)
			}
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d observations\n", label, len(rows))
	}
	var fixed []fixture
	for _, word := range []string{"a", "é", "🙂", "\xff", "\n", "\"", "\\", "\x00"} {
		for n := 0; n <= 75; n++ {
			w := []byte(strings.Repeat(word, n))
			for _, i := range []int{0, len(w) / 2, len(w)} {
				fixed = append(fixed, fixture{w[:i], w[i:], []byte("!"), []byte{0xff}, ""})
			}
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		data := func() []byte { b := make([]byte, r.Intn(29)); r.Read(b); return b }
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				rows[i] = fixture{data(), data(), data(), data(), ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(buffered.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_CONSTANT_DISPLAY_ROWS", file.Name()))
	must(check.TestInPackage("go/constant", "TestGoLeanConstantDisplay", "difftest/go/constant/display/testdata/display_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
