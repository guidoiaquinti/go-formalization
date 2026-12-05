package unicode_test

import (
	"math"
	"testing"
	"unicode"
)

func TestGoLeanReviewCaseConversion(t *testing.T) {
	manual := unicode.CaseRange{Lo: 'B', Hi: 'C', Delta: [3]rune{-1, 0, 7}}
	alternating := unicode.CaseRange{
		Lo: 0x401, Hi: 0x404,
		Delta: [3]rune{unicode.UpperLower, unicode.UpperLower, unicode.UpperLower},
	}
	table := unicode.SpecialCase{
		{Lo: 'A', Hi: 'A'},
		manual,
		{Lo: 'a', Hi: 'a'},
		alternating,
	}
	t.Run("SpecialCase", func(t *testing.T) {
		for _, test := range []struct {
			r    rune
			want [3]rune
		}{
			{'A', [3]rune{'A', 'A', 'A'}},
			{'a', [3]rune{'a', 'a', 'a'}},
			{'B', [3]rune{'A', 'B', 'I'}},
			{'Z', [3]rune{'Z', 'z', 'Z'}},

			{'z', [3]rune{'Z', 'z', 'Z'}},
			{0x404, [3]rune{0x403, 0x404, 0x403}},
		} {
			got := [3]rune{table.ToUpper(test.r), table.ToLower(test.r), table.ToTitle(test.r)}
			if got != test.want {
				t.Fatalf("SpecialCase(%#x) = %U, want %U", test.r, got, test.want)
			}
		}
	})
	t.Run("lookup and to", func(t *testing.T) {
		for _, test := range []struct {
			r        rune
			selector int
			index    int
			mapped   rune
			found    bool
		}{
			{'A', unicode.LowerCase, 0, 'A', true},
			{'B', unicode.UpperCase, 1, 'A', true},
			{'C', unicode.TitleCase, 1, 'J', true},
			{'D', unicode.UpperCase, -1, 'D', false},
			{0x401, unicode.LowerCase, 3, 0x402, true},
			{0x404, unicode.TitleCase, 3, 0x403, true},
			{0x405, unicode.TitleCase, -1, 0x405, false},
			{'A', math.MinInt, 0, unicode.ReplacementChar, false},
			{'z', math.MaxInt, -1, unicode.ReplacementChar, false},
		} {
			index, _, _, mapped, found := unicode.GoLeanCustomCase(test.selector, test.r, table)
			if index != test.index || mapped != test.mapped || found != test.found {
				t.Fatalf("case (%d, %U) gave entry %d, mapping %U %t", test.selector, test.r, index, mapped, found)
			}
		}
	})
	t.Run("convertCase", func(t *testing.T) {
		for _, test := range []struct {
			selector int
			r, want  rune
			span     *unicode.CaseRange
			panic    bool
		}{
			{unicode.UpperCase, 'C', 'B', &manual, false},
			{unicode.TitleCase, 'B', 'I', &manual, false},
			{unicode.LowerCase, 0x403, 0x404, &alternating, false},
			{unicode.TitleCase, 0x404, 0x403, &alternating, false},
			{unicode.UpperCase, 0x400, 0x3ff, &alternating, false},
			{unicode.LowerCase, 0x400, 0x400, &alternating, false},
			{unicode.UpperCase, 'A', 0, nil, true},
			{math.MinInt, 'A', 0, &manual, true},
			{math.MaxInt, 'A', 0, &manual, true},
		} {
			if got, panicked := unicode.GoLeanReviewConvertCase(test.selector, test.r, test.span); panicked != test.panic || !panicked && got != test.want {
				t.Fatalf("convertCase(%d, %U, %v) = %U (panic=%t), want %U (panic=%t)",
					test.selector, test.r, test.span, got, panicked, test.want, test.panic)
			}
		}
	})
	t.Run("To", func(t *testing.T) {
		for _, test := range []struct {
			r    rune
			want [3]rune
		}{
			{'ǅ', [3]rune{'Ǆ', 'ǆ', 'ǅ'}},
			{'\U00010428', [3]rune{'\U00010400', '\U00010428', '\U00010400'}},
			{-1, [3]rune{-1, -1, -1}},
			{math.MaxInt32, [3]rune{math.MaxInt32, math.MaxInt32, math.MaxInt32}},
		} {
			for selector, want := range test.want {
				if got := unicode.To(selector, test.r); got != want {
					t.Fatalf("To(%d, %U) = %U, want %U", selector, test.r, got, want)
				}
			}
		}
		for _, invalid := range []int{math.MinInt, math.MaxInt} {
			if got := unicode.To(invalid, 'ǅ'); got != unicode.ReplacementChar {
				t.Fatalf("To(%d, 'ǅ') = %U, want replacement", invalid, got)
			}
		}
	})
}
