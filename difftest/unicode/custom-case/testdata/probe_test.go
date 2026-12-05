package unicode_test

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

func TestGoLeanCustomCase(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_UNICODE_CUSTOM_CASE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		row := strings.SplitN(scanner.Text(), "|", 2)
		fields := strings.Fields(row[1])
		values := make([]int, len(fields))
		for i, field := range fields {
			values[i], err = strconv.Atoi(field)
			if err != nil {
				t.Fatal(err)
			}
		}
		selector, r := values[0], rune(values[1])
		var ranges []unicode.CaseRange
		for i := 2; i < len(values); i += 5 {
			ranges = append(ranges, unicode.CaseRange{
				Lo: uint32(values[i]), Hi: uint32(values[i+1]),
				Delta: [unicode.MaxCase]rune{rune(values[i+2]), rune(values[i+3]), rune(values[i+4])},
			})
		}
		index, converted, panicked, mapped, hadMapping := unicode.GoLeanCustomCase(selector, r, ranges)
		found := "nil"
		if index >= 0 {
			s := ranges[index]
			found = fmt.Sprintf("%d:%d:%d:%d:%d", s.Lo, s.Hi, s.Delta[0], s.Delta[1], s.Delta[2])
		}
		result := strconv.Itoa(int(converted))
		if panicked {
			result = "panic"
		}
		special := unicode.SpecialCase(ranges)
		got := fmt.Sprintf("%s %s %d %t %d %d %d", found, result, mapped, hadMapping,
			special.ToUpper(r), special.ToLower(r), special.ToTitle(r))
		if got != row[0] {
			t.Fatalf("case %s: Go %q, want %q", row[1], got, row[0])
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
