package cmplx

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"testing"
)

func TestGoLeanTangentHelpers(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_CMPLX_TAN_HELPERS_INPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for row := 0; scanner.Scan(); row++ {
		var series bool
		var re, im, want uint64
		if _, err := fmt.Sscan(scanner.Text(), &series, &re, &im, &want); err != nil {
			t.Fatal(err)
		}
		x, y := math.Float64frombits(re), math.Float64frombits(im)
		var got float64
		if series {
			got = tanSeries(complex(x, y))
			// Stable identity for the finite Taylor-domain denominator.
			s, h := math.Sin(0.5*reducePi(math.Abs(2*x))), math.Sinh(y)
			reference := 2 * (s*s + h*h)
			if math.IsNaN(got) || math.Abs(got-reference) > 3e-14*reference+2*math.SmallestNonzeroFloat64 {
				t.Fatalf("row %d: tanSeries(%#x,%#x)=%g, stable reference=%g", row, re, im, got, reference)
			}
		} else {
			got = reducePi(x)
			s, c := math.Sincos(x)
			rs, rc := math.Sincos(2 * got)
			if math.IsNaN(got) || math.Abs(got) > math.Pi/2+2e-15 ||
				math.Abs(rs-2*s*c) > 3e-14 || math.Abs(rc-(c*c-s*s)) > 3e-14 {
				t.Fatalf("row %d: reducePi(%#x)=%g violated range or modulo-pi trigonometric identities", row, re, got)
			}
		}
		if bits := math.Float64bits(got); bits != want {
			t.Fatalf("row %d, series=%t (%#x,%#x): Go=%#x, Lean=%#x", row, series, re, im, bits, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
