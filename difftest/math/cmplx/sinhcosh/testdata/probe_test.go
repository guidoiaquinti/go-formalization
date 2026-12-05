package cmplx

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"testing"
)

func TestGoLeanSinhcosh(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_CMPLX_SINHCOSH_INPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	observe := func(x float64) string {
		if math.IsNaN(x) {
			return "NaN"
		}
		return strconv.FormatUint(math.Float64bits(x), 10)
	}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var raw uint64
		var wantSinh, wantCosh string
		if _, err := fmt.Sscan(scanner.Text(), &raw, &wantSinh, &wantCosh); err != nil {
			t.Fatal(err)
		}
		s, c := sinhcosh(math.Float64frombits(raw))
		if observe(s) != wantSinh || observe(c) != wantCosh {
			t.Fatalf("word %#x: Go returned (%s, %s), want (%s, %s)", raw, observe(s), observe(c), wantSinh, wantCosh)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
