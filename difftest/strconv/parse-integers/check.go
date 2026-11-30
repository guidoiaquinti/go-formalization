package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/big"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Input      string
	Base, Bits int
	Want       string
}

type result struct {
	value  *big.Int
	status string
}

func failure(status string) result { return result{new(big.Int), status} }

func digit(c byte) int {
	index := strings.IndexByte("0123456789abcdefghijklmnopqrstuvwxyz", c)
	if index == -1 && 'A' <= c && c <= 'Z' {
		index = int(c-'A') + 10
	}
	return index
}

func prefix(input string) int {
	if len(input) < 2 || input[0] != '0' {
		return 0
	}
	switch input[1] {
	case 'b', 'B':
		return 2
	case 'o', 'O':
		return 8
	case 'x', 'X':
		return 16
	}
	return 0
}

func separators(input string) bool {
	if len(input) > 0 && (input[0] == '-' || input[0] == '+') {
		input = input[1:]
	}
	base := prefix(input)
	threshold := 10
	if base == 16 {
		threshold = 16
	}
	for at := range len(input) {
		if input[at] != '_' {
			continue
		}
		if at == 0 || at == len(input)-1 {
			return false
		}
		right := digit(input[at+1])
		if right < 0 || right >= threshold {
			return false
		}
		left := digit(input[at-1])
		if (left < 0 || left >= threshold) && !(base != 0 && at == 2) {
			return false
		}
	}
	return true
}

func power(width int) *big.Int { return new(big.Int).Lsh(big.NewInt(1), uint(width)) }

func unsigned(input string, base, width int) result {
	if input == "" {
		return failure("syntax")
	}
	if base != 0 && (base < 2 || base > 36) {
		return failure("base")
	}
	if width < 0 || width > 64 {
		return failure("size")
	}
	if width == 0 {
		width = strconv.IntSize
	}
	digits := input
	inferred := base == 0
	if inferred {
		base = 10
		if input[0] == '0' {
			base = 8
			digits = input[1:]
			if explicit := prefix(input); len(input) > 2 && explicit != 0 {
				base = explicit
				digits = input[2:]
			}
		}
	}

	// Range errors stop scanning at the first mathematical overflow.
	limit := power(width)
	var value, d big.Int
	radix := big.NewInt(int64(base))
	for i := range len(digits) {
		c := digits[i]
		if inferred && c == '_' {
			continue
		}
		code := digit(c)
		if code < 0 || code >= base {
			return failure("syntax")
		}
		value.Mul(&value, radix).Add(&value, d.SetInt64(int64(code)))
		if value.Cmp(limit) >= 0 {
			return result{limit.Sub(limit, big.NewInt(1)), "range"}
		}
	}
	if inferred && !separators(input) {
		return failure("syntax")
	}
	return result{&value, "ok"}
}

func signed(input string, base, width int) result {
	negative := strings.HasPrefix(input, "-")
	digits := input
	if negative || strings.HasPrefix(input, "+") {
		digits = input[1:]
	}
	parsed := unsigned(digits, base, width)
	if parsed.status != "ok" && parsed.status != "range" {
		return parsed
	}
	if width == 0 {
		width = strconv.IntSize
	}
	threshold := power(width - 1)
	if negative {
		if parsed.value.Cmp(threshold) > 0 {
			return result{threshold.Neg(threshold), "range"}
		}
		return result{parsed.value.Neg(parsed.value), "ok"}
	}
	if parsed.value.Cmp(threshold) >= 0 {
		return result{threshold.Sub(threshold, big.NewInt(1)), "range"}
	}
	return result{parsed.value, "ok"}
}

func byteWire(input string) string {
	fields := make([]string, len(input))
	for i := range len(input) {
		fields[i] = strconv.Itoa(int(input[i]))
	}
	return strings.Join(fields, ",")
}

func wrapped(fn, input string, base, width int, parsed result) string {
	if parsed.status == "ok" {
		return parsed.value.String() + ":ok"
	}
	message, cause := "", parsed.status
	switch parsed.status {
	case "syntax":
		message = "invalid syntax"
	case "range":
		message = "value out of range"
	case "base":
		message = fmt.Sprintf("invalid base %d", base)
		cause = byteWire(message)
	case "size":
		message = fmt.Sprintf("invalid bit size %d", width)
		cause = byteWire(message)
	}
	full := fmt.Sprintf("strconv.%s: parsing %s: %s", fn, strconv.Quote(input), message)
	return fmt.Sprintf("%v:%s:%s:%s:%s", parsed.value, byteWire(fn), byteWire(input), cause, byteWire(full))
}

func expected(row fixture) string {
	s, b, w := row.Input, row.Base, row.Bits
	u, i, a := unsigned(s, b, w), signed(s, b, w), signed(s, 10, 0)
	return strings.Join([]string{strconv.FormatBool(separators(s)),
		fmt.Sprintf("%v:%s", u.value, u.status), fmt.Sprintf("%v:%s", i.value, i.status), fmt.Sprintf("%v:%s", a.value, a.status),
		wrapped("ParseUint", s, b, w, u), wrapped("ParseInt", s, b, w, i), wrapped("Atoi", s, 0, 0, a)}, "|")
}

func main() {
	var rows []fixture
	bases := []int{-1, 0, 1, 2, 8, 10, 16, 36, 37}
	widths := []int{-1, 0, 1, 2, 8, 16, 32, 63, 64, 65}
	for _, input := range []string{"", "+", "-", "0", "0x", "-0x_1", "+0o_7", "0b_", "0_7", "_0", "0__0",
		"0x_A0_b", "12_e+1", "0129", "09", "００", "18446744073709551616!", "1844674407370955161!",
		"9223372036854775808", "-9223372036854775808", "-9223372036854775809", "-3", "00_2", "0_", "0n0"} {
		for _, base := range bases {
			for _, width := range widths {
				rows = append(rows, fixture{Input: input, Base: base, Bits: width})
			}
		}
	}
	for a := range 256 {
		for b := range 256 {
			rows = append(rows, fixture{Input: string([]byte{byte(a), byte(b)}), Base: bases[(a+b)%len(bases)], Bits: widths[(a+3*b)%len(widths)]})
		}
	}
	for radix := 2; radix <= 36; radix++ {
		for width := 1; width <= 64; width++ {
			for _, edge := range []int{width - 1, width} {
				for _, offset := range []int64{-1, 0, 1} {
					magnitude := power(edge)
					magnitude.Add(magnitude, big.NewInt(offset))
					input := magnitude.Text(radix)
					for _, sign := range []string{"", "-"} {
						rows = append(rows, fixture{Input: sign + input, Base: radix, Bits: width})
					}
				}
			}
		}
	}
	boundaries := len(rows)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			input := make([]byte, random.Intn(60))
			const alphabet = "00123456789abcdefABCDEF__boxBOX+-\x00\xff"
			for j := range input {
				input[j] = alphabet[random.Intn(len(alphabet))]
			}
			b, w := random.Intn(39)-1, random.Intn(67)-1
			switch i % 4 {
			case 0:
				b = 0
			case 1:
				b = 10
				input = strconv.AppendUint(input[:0], random.Uint64(), 10)
			case 2:
				b = 0
				input = append([]byte("0x_"), strconv.FormatUint(random.Uint64(), 16)...)
			}
			rows = append(rows, fixture{Input: string(input), Base: b, Bits: w})
		}
	}
	var input bytes.Buffer
	for _, r := range rows {
		fmt.Fprint(&input, strconv.IntSize, " ", r.Base, " ", r.Bits)
		for i := range len(r.Input) {
			fmt.Fprint(&input, " ", r.Input[i])
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-strconv-parse-integers")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	enc := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-strconv-parse-integers", len(rows), &input) {
		row := rows[i]
		row.Want = expected(row)
		if lean != row.Want {
			log.Fatalf("row %d %+v: Lean %q", i, row, lean)
		}
		must(enc.Encode(row))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_STRCONV_INTEGER_PARSE", file.Name()))
	must(check.TestInPackage("internal/strconv", "TestGoLeanParseIntegers",
		"difftest/strconv/parse-integers/testdata/export_test.go",
		"difftest/strconv/parse-integers/testdata/parse_integers_test.go"))
	fmt.Printf("%d integer parser cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(rows), boundaries)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
