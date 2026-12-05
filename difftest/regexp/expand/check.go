package main

import (
	"bytes"
	"flag"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	var input bytes.Buffer
	cases := 0
	appendCase := func(template string, matches []int) {
		fmt.Fprint(&input, len(matches), " ", len(template))
		for _, x := range matches {
			fmt.Fprint(&input, " ", x)
		}
		for _, b := range []byte(template) {
			fmt.Fprint(&input, " ", b)
		}
		for _, r := range template {
			if r >= 128 && (unicode.IsLetter(r) || unicode.IsDigit(r)) {
				fmt.Fprint(&input, " ", r)
			}
		}
		input.WriteByte('\n')
		cases++
	}
	atoms := []string{"", "x", "n", "0", "01", "2", "4", "5", "_", "n1", "é", "٣", "中", "🙂", "\xff",
		"999999999", "1000000000", "${}", "$", "$$", "$n", "$01", "$0", "$5", "$1x", "$10", "$\x00", "${1}0",
		"pre-$n-$$-post", "${n", "${n}", "${01}", "${0}", "${é}", "${}", "${-}"}
	captureFixtures := [][]int{nil, {0, 8}, {0, 8, 0, 1, 1, 2, 2, 3, 7, 8}, {0, 8, -1, -1, 1, 2, -1, -1, 7, 8}}
	for _, capture := range captureFixtures {
		for _, atom := range atoms {
			appendCase(atom, capture)
			appendCase("{"+atom+"}", capture)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for i := range 20000 {
			var template strings.Builder
			if i%2 == 0 {
				for range random.IntN(10) {
					template.WriteString(atoms[random.IntN(len(atoms))])
				}
			} else {
				for range random.IntN(25) {
					template.WriteByte(byte(random.Uint32()))
				}
			}
			var matches []int
			for range random.IntN(7) {
				if random.IntN(3) == 0 {
					matches = append(matches, -1, -1)
					continue
				}
				start := random.IntN(9)
				matches = append(matches, start, start+random.IntN(9-start))
			}
			appendCase(template.String(), matches)
		}
	}
	tmp, err := os.MkdirTemp("", "golean-regexp-expand-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	probe, output := filepath.Join(tmp, "input"), filepath.Join(tmp, "output")
	if err := os.WriteFile(probe, input.Bytes(), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_REGEXP_EXPAND_DIR", tmp); err != nil {
		return err
	}
	if err := check.TestInPackage("regexp", "TestGoLeanRegexpExpand", "difftest/regexp/expand/testdata/probe_test.go"); err != nil {
		return err
	}
	goOutput, err := os.ReadFile(output)
	if err != nil {
		return err
	}
	expected := strings.Split(strings.TrimSuffix(string(goOutput), "\n"), "\n")
	if len(expected) != cases {
		return fmt.Errorf("Go returned %d rows, want %d", len(expected), cases)
	}
	fixtures := strings.Split(input.String(), "\n")
	for i, got := range check.LeanRows("godiff-regexp-expand", cases, bytes.NewReader(input.Bytes())) {
		if got != expected[i] {
			return fmt.Errorf("row %d (%s): Lean %q, Go %q", i, fixtures[i], got, expected[i])
		}
	}
	fmt.Printf("%d deterministic regexp expansion fixtures matched for all four declarations\n", cases)
	return nil
}

func main() {
	contract := flag.Bool("contract", false, "check whether leading-zero decimal capture names act as indices")
	flag.Parse()
	if *contract {
		re := regexp.MustCompile("(b)(?P<01>a)")
		text := "ba"
		template := "$01|$1|${01}|${1}"
		got := re.ExpandString(nil, template, text, re.FindStringSubmatchIndex(text))
		fmt.Printf("ExpandString(%q) = %q; want b|b|b|b for decimal indices\n", template, got)
		if string(got) != "b|b|b|b" {
			log.Fatal("leading-zero numeric names are interpreted as named captures")
		}
		return
	}
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
