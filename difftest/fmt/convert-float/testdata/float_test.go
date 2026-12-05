package fmt_test

import (
	"bufio"
	"errors"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"
)

func expectedConvertFloat(text string, size int) string {
	parseText, exponent, hasExponent := strings.Cut(text, "p")
	mixed := hasExponent && !strings.ContainsAny(text, "xX")
	if !mixed {
		parseText = text
	}
	value, err := strconv.ParseFloat(parseText, size)
	name := "ParseFloat"
	if err == nil && mixed {
		var n int
		n, err = strconv.Atoi(exponent)
		name = "Atoi"
		if err == nil {
			value = math.Ldexp(value, n)
		}
	}
	if err != nil {
		status := 1
		if errors.Is(err, strconv.ErrRange) {
			status = 2
		}
		return fmt.Sprintf("%s,%d,%x", name, status, text)
	}
	return strconv.FormatUint(math.Float64bits(value), 10)
}

func TestGoLeanFmtConvertFloat(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FMT_CONVERT_FLOAT_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for i := 1; scanner.Scan(); i++ {
		input, output, found := strings.Cut(scanner.Text(), "|")
		if !found {
			t.Fatalf("case %d: missing Lean output", i)
		}
		fields := strings.Fields(input)
		size, err := strconv.Atoi(fields[1])
		if err != nil {
			t.Fatal(err)
		}
		data := make([]byte, len(fields)-6)
		for j := range data {
			b, err := strconv.ParseUint(fields[j+6], 10, 8)
			if err != nil {
				t.Fatal(err)
			}
			data[j] = byte(b)
		}
		text := string(data)
		want := expectedConvertFloat(text, size)
		if got := fmt.GoLeanFmtConvertFloat(text, size); got != want || output != want {
			t.Fatalf("case %d (%q, %d): Go %s, Lean %s, expected %s", i, text, size, got, output, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
