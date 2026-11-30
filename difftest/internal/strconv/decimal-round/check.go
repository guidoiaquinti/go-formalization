package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/big"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Digits     string
	Point, Cut int
	Truncated  bool
	Value      uint64
	Want       string
}

type snapshot struct {
	digits []byte
	count  int
	point  int
}

func (s snapshot) String() string {
	return fmt.Sprintf("%d:%d:x%x", s.count, s.point, s.digits)
}

func trim(s snapshot) snapshot {
	s.count = len(strings.TrimRight(string(s.digits[:s.count]), "0"))
	if s.count == 0 {
		s.point = 0
	}
	return s
}

func shouldRound(digits string, cut int, truncated bool) bool {
	if cut < 0 || cut >= len(digits) {
		return false
	}
	lastKept := byte('0')
	if cut > 0 {
		lastKept = digits[cut-1]
	}
	tail := digits[cut:]
	switch {
	case tail == "5":
		return truncated || lastKept%2 == 1
	default:
		return tail[0] >= '5'
	}
}

func expected(c fixture) string {
	const fill = 165
	original := snapshot{digits: bytes.Repeat([]byte{fill}, max(20, len(c.Digits))), count: len(c.Digits), point: c.Point}
	copy(original.digits, c.Digits)
	assigned := snapshot{digits: bytes.Clone(original.digits)}
	if c.Value != 0 {
		decimal := strconv.FormatUint(c.Value, 10)
		copy(assigned.digits, decimal)
		assigned.count, assigned.point = len(decimal), len(decimal)
		assigned = trim(assigned)
	}

	rise := shouldRound(c.Digits, c.Cut, c.Truncated)
	down, up := original, original
	if 0 <= c.Cut && c.Cut < len(c.Digits) {
		down.count = c.Cut
		down = trim(down)
		up.digits = bytes.Clone(original.digits)
		increment := strings.LastIndexFunc(c.Digits[:c.Cut], func(r rune) bool { return r != '9' })
		if increment < 0 {
			up.digits[0], up.count, up.point = '1', 1, c.Point+1
		} else {
			up.digits[increment]++
			up.count = increment + 1
		}
	}
	rounded := down
	if rise {
		rounded = up
	}
	return fmt.Sprintf("%v %t %v %v %v %d", assigned, rise, down, up, rounded, integerOracle(c))
}

func integerOracle(c fixture) uint64 {
	if c.Point > 20 {
		return math.MaxUint64
	}
	digits := c.Digits[:min(len(c.Digits), max(0, c.Point))]
	digits += strings.Repeat("0", max(0, c.Point-len(digits)))
	integer := new(big.Int)
	if digits != "" {
		if _, ok := integer.SetString(digits, 10); !ok {
			panic("nondecimal fixture")
		}
	}
	if shouldRound(c.Digits, c.Point, c.Truncated) {
		integer.Add(integer, big.NewInt(1))
	}
	return integer.And(integer, new(big.Int).SetUint64(math.MaxUint64)).Uint64()
}

func main() {
	var cases []fixture
	for _, digits := range []string{"", "0", "5", "15", "25", "35", "250", "995", "900", "18446744073709551615", "18446744073709551616", strings.Repeat("9", 800)} {
		for _, point := range []int{-1000, -1, 0, 1, 2, 19, 20, 21, 1000} {
			for _, cut := range []int{-1, 0, 1, 2, len(digits) - 1, len(digits), len(digits) + 1} {
				for _, truncated := range []bool{false, true} {
					value := []uint64{0, 10, 10100, math.MaxUint64}[len(cases)%4]
					cases = append(cases, fixture{digits, point, cut, truncated, value, ""})
				}
			}
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			digits := make([]byte, random.Intn(35))
			for j := range digits {
				digits[j] = '0' + byte(random.Intn(10))
			}
			cut := random.Intn(len(digits)+4) - 2
			if i%4 == 0 && 0 <= cut && cut < len(digits) {
				digits[cut] = '5'
				digits = digits[:cut+1]
			}
			cases = append(cases, fixture{string(digits), random.Intn(35) - 4, cut, i%2 == 0, random.Uint64(), ""})
		}
	}

	var input bytes.Buffer
	for _, c := range cases {
		truncated := 0
		if c.Truncated {
			truncated = 1
		}
		fmt.Fprint(&input, c.Point, " ", c.Cut, " ", truncated, " ", c.Value)
		for i := range len(c.Digits) {
			fmt.Fprint(&input, " ", c.Digits[i])
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-strconv-decimal-round")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-internal-strconv-decimal-round", len(cases), &input) {
		c := cases[i]
		c.Want = expected(c)
		if lean != c.Want {
			log.Fatalf("case %+v: Lean got %q", c, lean)
		}
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_STRCONV_DECIMAL_ROUND", file.Name()))
	must(check.TestInPackage("internal/strconv", "TestGoLeanDecimalRound",
		"difftest/internal/strconv/decimal-round/testdata/export_test.go",
		"difftest/internal/strconv/decimal-round/testdata/decimal_round_test.go"))
	fmt.Printf("%d decimal-operation cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
