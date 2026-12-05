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

func compareTimeValues(t *testing.T, rows *strings.Builder, value time.Time, op int) {
	t.Helper()
	year, month, day := value.Date()
	hour, minute, second := value.Clock()
	_, offset := value.Zone()
	if op < 2 {
		var got encoder
		var err error
		var want, errorText string
		var valid bool
		if op == 0 {
			got, err = makeUTCTime(value)
			want = value.Format("060102150405Z0700")
			valid = 1950 <= year && year < 2050
			errorText = "cannot represent time as UTCTime"
		} else {
			got, err = makeGeneralizedTime(value)
			want = value.Format("20060102150405Z0700")
			valid = 0 <= year && year <= 9999
			errorText = "cannot represent time as GeneralizedTime"
		}
		fmt.Fprintf(rows, "%d %d %d %d %d %d %d %d|", op, year, month, day, hour, minute, second, offset)
		if !valid {
			var structural StructuralError
			if got != nil || !errors.As(err, &structural) || structural.Msg != errorText {
				t.Fatalf("time constructor %d (%v) = %v,%v, want StructuralError{%q}", op, value, got, err, errorText)
			}
			fmt.Fprintln(rows, structural.Msg)
			return
		}
		if err != nil || got == nil || got.Len() != len(want) {
			t.Fatalf("time constructor %d (%v) = %v,%v, want length %d", op, value, got, err, len(want))
		}
		storage := bytes.Repeat([]byte{0xfa}, got.Len()+2)
		dst := storage[1 : len(storage)-1]
		got.Encode(dst)
		if string(dst) != want || storage[0] != 0xfa || storage[len(storage)-1] != 0xfa {
			t.Fatalf("time constructor %d (%v) encoded %x, want guarded %q", op, value, storage, want)
		}
		fmt.Fprintf(rows, "%d:%s\n", got.Len(), dst)
		return
	}

	expected := value
	var input string
	var parsed time.Time
	var err error
	if op == 2 {
		input = value.Format("060102150405Z0700")
		parsed, err = parseUTCTime([]byte(input))
		expected = value.Truncate(time.Second)
	} else {
		input = value.Format("20060102150405.999999999Z0700")
		parsed, err = parseGeneralizedTime([]byte(input))
	}
	y, m, d := parsed.Date()
	h, min, s := parsed.Clock()
	_, parsedOffset := parsed.Zone()
	if err != nil || !parsed.Equal(expected) || y != year || m != month || d != day ||
		h != hour || min != minute || s != second || parsedOffset != offset {
		t.Fatalf("time parser %d (%q) = %v,%v, want %v", op, input, parsed, err, expected)
	}
	fmt.Fprint(rows, op)
	for i := range len(input) {
		fmt.Fprintf(rows, " %d", input[i])
	}
	fmt.Fprintf(rows, "|%d %d %d %d %d %d %d %d\n", y, m, d, h, min, s, parsed.Nanosecond(), parsedOffset)
}

func TestGoLeanASN1TimeValues(t *testing.T) {
	// Give the normalized comparison a stable time.Local. The separate replay
	// covers a location whose numeric offset changes across the UTC year pivot.
	local := time.Local
	time.Local = time.UTC
	defer func() { time.Local = local }()

	var rows strings.Builder
	var counts [4]int
	add := func(t0 time.Time, op int) { compareTimeValues(t, &rows, t0, op); counts[op]++ }
	for _, year := range []int{-1, 0, 1, 1900, 1949, 1950, 1952, 1968, 1969, 1999, 2000, 2049, 2050, 9999, 10000} {
		for _, offset := range []int{0, -50400, -19800, -60, 60, 19800, 50400} {
			v := time.Date(year, time.December, 31, 23, 59, 58, 125000000, time.FixedZone("fixture", offset))
			add(v, 0)
			add(v, 1)
			if 1950 <= year && year < 2050 {
				add(v, 2)
			}
			if 0 <= year && year <= 9999 {
				add(v, 3)
			}
		}
	}
	for _, year := range []int{1952, 2000} {
		for op := range 4 {
			add(time.Date(year, time.February, 29, 0, 0, 0, 1, time.UTC), op)
		}
	}
	t.Logf("boundary profiles in UTC make, generalized make, UTC parse, generalized parse order: %v", counts)
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			for op := range 4 {
				year := rng.IntN(10_000)
				if op == 0 || op == 2 {
					year = 1950 + rng.IntN(100)
				}
				offset := (rng.IntN(1681) - 840) * 60
				if rng.IntN(3) == 0 {
					offset = 0
				}
				nano := rng.IntN(1000000000)
				if rng.IntN(3) == 0 {
					nano = 0
				}
				add(time.Date(year, time.Month(1+rng.IntN(12)), 1+rng.IntN(28), rng.IntN(24), rng.IntN(60),
					rng.IntN(60), nano, time.FixedZone("fixture", offset)), op)
			}
		}
	}
	t.Logf("all profiles: %v", counts)
	if err := os.WriteFile(os.Getenv("GOLEAN_ASN1_TIME_VALUES"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
