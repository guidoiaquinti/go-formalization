package main

import (
	"bufio"
	"bytes"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"
	"strconv"
	"unicode"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func graphicSpace(r rune) bool {
	return r <= 0xffff && uint16(r) != ' ' && unicode.Is(unicode.Zs, rune(uint16(r)))
}

func main() {
	runes := make([]rune, 0, unicode.MaxRune+1+2*65536+60003)
	for r := rune(0); r <= unicode.MaxRune; r++ {
		runes = append(runes, r)
	}
	for residue := range 65536 {
		runes = append(runes, rune(residue)-65536, math.MinInt32+rune(residue))
	}
	runes = append(runes, unicode.MaxRune+1, unicode.MaxRune+2, math.MaxInt32)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 20_000 {
			runes = append(runes, rune(random.Uint32()))
		}
	}

	var input bytes.Buffer
	for _, r := range runes {
		fmt.Fprintln(&input, r)
	}
	file, err := os.CreateTemp("", "golean-strconv-graphic-list")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	writer := bufio.NewWriter(file)
	negativeExceptions := 0
	for i, lean := range check.LeanRows("godiff-strconv-print-classification", len(runes), &input) {
		r := runes[i]
		printable := unicode.IsPrint(r)
		listed := graphicSpace(r)
		graphic := unicode.IsGraphic(r)
		if r < 0 && listed {
			// Replay the pinned divergence while retaining the Unicode
			// expectation in the standalone public contract probe.
			graphic = true
			negativeExceptions++
		}
		want := fmt.Sprintf("%t %t %t", printable, graphic, listed)
		if strconv.IsPrint(r) != printable || strconv.IsGraphic(r) != graphic || lean != want {
			log.Fatalf("rune %d: Go print/graphic %t/%t, Lean %q, want %q",
				r, strconv.IsPrint(r), strconv.IsGraphic(r), lean, want)
		}
		_, err := fmt.Fprintln(writer, r, listed)
		must(err)
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_STRCONV_GRAPHIC_ROWS", file.Name()))
	must(check.TestInPackage("strconv", "TestGoLeanGraphicList",
		"difftest/strconv/print-classification/testdata/export_test.go",
		"difftest/strconv/print-classification/testdata/graphic_test.go"))
	fmt.Printf("%d runes agree with the pinned oracle, including %d negative rows replaying the Unicode discrepancy; seeds 17, 2718, 65537\n",
		len(runes), negativeExceptions)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
