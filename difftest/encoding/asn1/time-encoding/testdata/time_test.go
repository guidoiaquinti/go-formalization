package asn1

import (
	"bytes"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
	"time"
)

func timeInitial(mode int) []byte {
	switch mode {
	case 1:
		return []byte("guard-")
	case 2:
		dst := make([]byte, 6, 40)
		copy(dst, "guard-")
		return dst
	default:
		return nil
	}
}

func checkTimeAppend(t *testing.T, mode int, dst, got []byte, want string) {
	t.Helper()
	if string(got) != want || (mode != 0 && (&got[0] == &dst[0]) != (mode == 2)) {
		t.Fatalf("appended %q, want %q and expected buffer identity", got, want)
	}
}

func compareTimeAppend(t *testing.T, rows *strings.Builder, value time.Time, mode int) {
	t.Helper()
	year, month, day := value.Date()
	hour, minute, second := value.Clock()
	_, offset := value.Zone()
	local := value.Format("0102150405")
	minutes := offset / 60
	if minutes == 0 {
		local += "Z"
	} else {
		sign := "+"
		if minutes < 0 {
			minutes = -minutes
			sign = "-"
		}
		local += fmt.Sprintf("%s%02d%02d", sign, minutes/60, minutes%60)
	}
	outside := outsideUTCRange(value)
	if outside != (year < 1950 || year >= 2050) {
		t.Fatalf("outsideUTCRange(%d)=%t", year, outside)
	}
	d := timeInitial(mode)
	common := appendTimeCommon(d, value)
	checkTimeAppend(t, mode, d, common, string(d)+local)
	checker := func(method func([]byte, time.Time) ([]byte, error), valid bool, payload, msg string) string {
		prefix := timeInitial(mode)
		initial := bytes.Clone(prefix[:cap(prefix)])
		output, err := method(prefix, value)
		if !valid {
			var structural StructuralError
			if output != nil || !errors.As(err, &structural) || structural.Msg != msg ||
				!bytes.Equal(prefix[:cap(prefix)], initial) {
				t.Fatalf("time %v: got %q, %v, want StructuralError{%q}", value, output, err, msg)
			}
			return structural.Msg
		}
		if err != nil {
			t.Fatalf("time %v: unexpected error: %v", value, err)
		}
		checkTimeAppend(t, mode, prefix, output, string(prefix)+payload)
		return string(output)
	}
	utc := checker(appendUTCTime, !outside, fmt.Sprintf("%02d", year%100)+local, "cannot represent time as UTCTime")
	general := checker(appendGeneralizedTime, 0 <= year && year <= 9999, fmt.Sprintf("%04d", year)+local, "cannot represent time as GeneralizedTime")
	flag := 0
	if outside {
		flag = 1
	}
	fmt.Fprintf(rows, "1 %d %d %d %d %d %d %d %d|%d|%s|%s|%s\n", mode, year, month, day, hour, minute, second, offset, flag, common, utc, general)
}

func TestGoLeanASN1TimeEncoding(t *testing.T) {
	var rows strings.Builder
	for n := range 10_000 {
		for mode := range 3 {
			d := timeInitial(mode)
			two := appendTwoDigits(d, n)
			checkTimeAppend(t, mode, d, two, fmt.Sprintf("%s%02d", d, n%100))
			d = timeInitial(mode)
			four := appendFourDigits(d, n)
			checkTimeAppend(t, mode, d, four, fmt.Sprintf("%s%04d", d, n))
			fmt.Fprintf(&rows, "0 %d %d|%s|%s\n", mode, n, two, four)
		}
	}
	boundaries := 0
	for _, year := range []int{-1, 0, 1, 1899, 1949, 1950, 1999, 2000, 2049, 2050, 9999, 10000} {
		for _, offset := range []int{-86340, -50400, -19830, -61, -60, -59, 0, 59, 60, 61, 19830, 86340} {
			for mode := range 3 {
				clock := time.Date(year, time.December, 31, 23, 59, 58, 999999999, time.FixedZone("fixture", offset))
				compareTimeAppend(t, &rows, clock, mode)
				boundaries++
			}
		}
	}
	for mode := range 3 {
		compareTimeAppend(t, &rows, time.Date(2000, time.February, 29, 0, 0, 0, 11, time.UTC), mode)
		boundaries++
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			year := rng.IntN(10_000)
			if rng.IntN(2) == 0 {
				year = 1948 + rng.IntN(105)
			}
			offset := rng.IntN(100801) - 50400
			if rng.IntN(3) == 0 {
				offset = 0
			}
			value := time.Date(year, time.Month(1+rng.IntN(12)), 1+rng.IntN(28), rng.IntN(24), rng.IntN(60),
				rng.IntN(60), rng.IntN(1000000000), time.FixedZone("fixture", offset))
			compareTimeAppend(t, &rows, value, rng.IntN(3))
		}
	}
	t.Logf("30,000 decimal profiles, %d time boundaries and 51,000 seeded date/time profiles", boundaries)
	if err := os.WriteFile(os.Getenv("GOLEAN_ASN1_TIME_ENCODING"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
