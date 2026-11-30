package jsontext

import (
	"math/rand"
	"strconv"
	"testing"
)

func TestGoLeanValueFormatInternal(t *testing.T) {
	t.Run("helper", func(t *testing.T) {
		checkValueFormat(t, 4, (*Value).format)
	})
	t.Run("public", func(t *testing.T) {
		checkValueFormat(t, 1, func(v *Value, first, _ []Options) error {
			return v.Format(first...)
		})
	})
}

func checkValueFormat(t *testing.T, secondCount int, format func(*Value, []Options, []Options) error) {
	t.Helper()
	firstOptions := [][]Options{nil, {Multiline(true)}, {Multiline(true), SpaceAfterColon(false)}, {SpaceAfterColon(true)}}
	secondOptions := [][]Options{nil, {Multiline(true)}, {Multiline(false)}, {SpaceAfterColon(false)}}
	check := func(first, second int, input, expected string, fail bool) {
		t.Helper()
		value := Value(make([]byte, 0, max(len(input), len(expected))))
		value = append(value, input...)
		ptr := &value[0]
		err := format(&value, firstOptions[first], secondOptions[second])
		if (err != nil) != fail || string(value) != expected || &value[0] != ptr {
			t.Fatalf("first %d second %d input %q: got %q, %v, want %q (error=%t)", first, second, input, value, err, expected, fail)
		}
	}
	render := func(first, second int, number string) string {
		multi := second == 1 || second != 2 && (first == 1 || first == 2)
		colon := ":"
		if second != 3 && (first == 1 || first == 3) {
			colon = ": "
		}
		if !multi {
			return "{\"x\"" + colon + number + "}"
		}
		indent := ""
		if first == 1 || first == 2 {
			indent = "\t"
		}
		return "{\n" + indent + "\"x\"" + colon + number + "\n}"
	}
	for first := range firstOptions {
		for second := range secondCount {
			check(first, second, "1", "1", false)
			check(first, second, ` { "x" : 1 } `, render(first, second, "1"), false)
			check(first, second, ` { "x" : } `, ` { "x" : } `, true)
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 20_000 {
			first, second := rng.Intn(4), rng.Intn(secondCount)
			n := strconv.Itoa(rng.Intn(10_000_000))
			check(first, second, " { \"x\" : "+n+" } ", render(first, second, n), false)
		}
	}
}
