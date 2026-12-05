package main

import (
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func fieldText(bytes []byte, tooLong bool) string {
	s := make([]string, len(bytes))
	for i, b := range bytes {
		s[i] = strconv.Itoa(int(b))
	}
	return fmt.Sprintf("%t:%s", tooLong, strings.Join(s, ","))
}

func octalField(width int, x int64) ([]byte, bool) {
	tooLong := x < 0 || (width < 22 && uint64(x) >= uint64(1)<<(3*(width-1)))
	if tooLong {
		x = 0
	}
	digits := strconv.FormatInt(x, 8)
	digits = strings.Repeat("0", max(0, width-1-len(digits))) + digits
	buf := make([]byte, width)
	copy(buf, digits)
	return buf, tooLong
}

func binaryField(width int, x int64) []byte {
	buf := make([]byte, width)
	raw := uint64(x)
	for i := range buf {
		index := width - i - 1
		if index < 8 {
			buf[i] = byte(raw >> (8 * index))
		} else if x < 0 {
			buf[i] = 255
		}
	}
	buf[0] |= 128
	return buf
}

func numericField(width int, x int64) ([]byte, bool) {
	oct, rejects := octalField(width, x)
	if !rejects {
		return oct, false
	}
	if width < 9 {
		bound := int64(1) << (8 * (width - 1))
		if x < -bound || x >= bound {
			return oct, true
		}
	}
	return binaryField(width, x), false
}

func run() error {
	var input, profiles strings.Builder
	var rows []string
	add := func(width int, x int64, unsigned uint64, style int) {
		manualOctal := []byte(strconv.FormatUint(unsigned, 8))
		var manualNumeric []byte
		manualValue := x
		switch style % 4 {
		case 0:
			manualOctal = append([]byte{0, ' '}, manualOctal...)
		case 1:
			manualOctal = append(manualOctal, ' ', 0)
		case 2:
			manualOctal = append(manualOctal, 0, '0', '7')
		case 3:
			manualOctal, unsigned = []byte{0, ' ', 0}, 0
		}
		if style%2 == 0 {
			manualNumeric = binaryField(9+style%8, x)
		} else {
			manualNumeric, manualValue = manualOctal, int64(unsigned)
		}
		oct, octRejects := octalField(width, x)
		num, numRejects := numericField(width, x)
		octValue, numValue := x, x
		if octRejects {
			octValue = 0
		}
		if numRejects {
			numValue = 0
		}
		var row strings.Builder
		fmt.Fprintf(&row, "%d %d %d %d", strconv.IntSize, width, x, len(manualOctal))
		for _, data := range [][]byte{manualOctal, manualNumeric} {
			for _, b := range data {
				fmt.Fprintf(&row, " %d", b)
			}
		}
		fmt.Fprintln(&input, row.String())
		want := fmt.Sprintf("%s | %s | %d | %d | %d | %d", fieldText(oct, octRejects),
			fieldText(num, numRejects), int64(unsigned), manualValue, octValue, numValue)
		fmt.Fprintf(&profiles, "%s\t%s\n", row.String(), want)
		rows = append(rows, want)
	}
	for width := 1; width <= 32; width++ {
		values := []int64{math.MinInt64, -1, 0, 1, 7, 8, 63, 64, 255, 256, math.MaxInt64}
		if width < 9 {
			bound := int64(1) << (8 * (width - 1))
			values = append(values, -bound-1, -bound, -bound+1, bound-1, bound, bound+1)
		}
		if width < 22 {
			bound := int64(1) << (3 * (width - 1))
			values = append(values, bound-1, bound, bound+1)
		}
		for i, value := range values {
			add(width, value, uint64(value), i)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, uint64(strconv.IntSize)))
		for i := range 16800 {
			x := int64(random.Uint64())
			if i%2 == 0 {
				x = int64(random.IntN(1<<24) - (1 << 23))
			}
			if i%8 == 0 {
				x = int64(random.IntN(512) - 256)
			}
			add(random.IntN(32)+1, x, random.Uint64(), i)
		}
	}
	dir, err := os.MkdirTemp("", "golean-tar-numeric-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "profiles")
	if err := os.WriteFile(path, []byte(profiles.String()), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_TAR_NUMERIC_INPUT", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_TAR_NUMERIC_INPUT")
	if err := check.TestInPackage("archive/tar", "TestGoLeanNumericFields", "difftest/archive/tar/numeric-fields/testdata/numeric_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-tar-numeric-fields", len(rows), strings.NewReader(input.String())) {
		if want := rows[i]; got != want {
			return fmt.Errorf("profile %d: Lean=%q, want %q", i, got, want)
		}
	}
	fmt.Printf("%d tar numeric profiles matched in Go and Lean\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
