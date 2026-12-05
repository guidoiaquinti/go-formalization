package main

import (
	"bytes"
	"errors"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	var input bytes.Buffer
	count := 0
	parse := func(text string, size int) (uint64, int) {
		value, err := strconv.ParseFloat(text, size)
		switch {
		case errors.Is(err, strconv.ErrSyntax):
			return 0, 1
		case errors.Is(err, strconv.ErrRange):
			return 0, 2
		case err != nil:
			panic(err)
		default:
			return math.Float64bits(value), 0
		}
	}
	add := func(size int, text string) {
		full, fullStatus := parse(text, size)
		short, _, _ := strings.Cut(text, "p")
		half, shortStatus := parse(short, size)
		fmt.Fprintf(&input, "%d %d %d %d %d %d", strconv.IntSize, size, full, fullStatus, half, shortStatus)
		for _, b := range []byte(text) {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
		count++
	}
	mantissas := []string{"1", "-0", "1.25", "0x1.f", "+0X2", "1_2", "1e90",
		"1e9999", "1e-320", "NaN", "+Inf", "", "?", "\xff"}
	exponents := []string{"", "p", "P2", "p+4", "p-4", "p-1075", "p1024", "p1_0", "p?",
		"p9223372036854775807", "p9223372036854775808", "px", "p2p3"}
	for _, size := range []int{32, 64} {
		for _, mantissa := range mantissas {
			for _, exponent := range exponents {
				add(size, mantissa+exponent)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			size := 32 + 32*random.IntN(2)
			if random.IntN(4) == 0 {
				add(size, mantissas[random.IntN(len(mantissas))]+exponents[random.IntN(len(exponents))])
			} else {
				value := math.Float64frombits(random.Uint64())
				text := strconv.FormatFloat(value, 'g', -1, 64)
				switch random.IntN(3) {
				case 0:
					text += "p" + strconv.Itoa(random.IntN(4097)-2048)
				case 1:
					text = strconv.FormatFloat(value, 'x', -1, 64)
				}
				add(size, text)
			}
		}
	}
	output := check.LeanRows("godiff-fmt-convert-float", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-fmt-convert-float-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	for i, row := range bytes.Split(bytes.TrimSuffix(input.Bytes(), []byte("\n")), []byte("\n")) {
		if _, err := fmt.Fprintf(file, "%s|%s\n", row, output[i]); err != nil {
			file.Close()
			return err
		}
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_FMT_CONVERT_FLOAT_CASES", file.Name()); err != nil {
		return err
	}
	const dir = "difftest/fmt/convert-float/testdata/"
	if err := check.TestInPackage("fmt", "TestGoLeanFmtConvertFloat", dir+"export_test.go", dir+"float_test.go"); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched fmt float conversion on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
