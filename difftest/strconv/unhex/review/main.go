package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	rows := check.LeanRows("godiff-strconv-unhex", 256, nil)
	for _, c := range []struct {
		input byte
		want  string
		wrong string
	}{
		{'0', "0 true", "0 false"},
		{'9', "9 true", "9 false"},
		{'A', "10 true", "0 false"},
		{'F', "15 true", "5 true"},
		{'a', "10 true", "0 true"},
		{'f', "15 true", "0 false"},
		{'G', "0 false", "16 true"},
		{0xff, "0 false", "15 true"},
	} {
		if got := rows[c.input]; got != c.want || got == c.wrong {
			log.Fatalf("unhex(%#02x) = %q, want %q and reject %q", c.input, got, c.want, c.wrong)
		}
	}
	if err := check.TestInPackage("strconv", "TestGoLeanUnhex", "difftest/strconv/unhex/testdata/export_test.go", "difftest/strconv/unhex/testdata/unhex_test.go"); err != nil {
		log.Fatal(err)
	}
	const digits = "0123456789abcdefABCDEF"
	mutations := []struct {
		name   string
		change func(byte, int) int
		want   int
	}{
		{"drop uppercase digits", func(b byte, value int) int {
			if b >= 'A' && b <= 'F' {
				return -1
			}
			return value
		}, 6},
		{"accept G", func(b byte, value int) int {
			if b == 'G' {
				return 16
			}
			return value
		}, 1},
		{"omit the letter offset", func(_ byte, value int) int {
			if value >= 10 {
				return value - 10
			}
			return value
		}, 12},
	}
	for _, mutation := range mutations {
		failures := 0
		for i, row := range rows {
			b := byte(i)
			value := strings.IndexByte(digits, b)
			if value >= 16 {
				value -= 6
			}
			value = mutation.change(b, value)
			want := "0 false"
			if value >= 0 {
				want = fmt.Sprintf("%d true", value)
			}
			if row != want {
				failures++
			}
		}
		if failures != mutation.want {
			log.Fatalf("%s mismatched %d inputs, want %d", mutation.name, failures, mutation.want)
		}
	}
	log.Print("Eight literal fixtures passed. Full byte-domain mutant failures: 6, 1, 12.")
}
