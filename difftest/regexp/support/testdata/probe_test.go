package regexp

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp/syntax"
	"strconv"
	"strings"
	"testing"
)

func supportWords[T ~byte | ~int](xs []T) string {
	parts := make([]string, len(xs))
	for i, x := range xs {
		parts[i] = strconv.Itoa(int(x))
	}
	return "[" + strings.Join(parts, ",") + "]"
}

func TestGoLeanRegexpSupport(t *testing.T) {
	const meta = `\.+*?()|[]{}^$`
	for b := range 256 {
		if special(byte(b)) != strings.ContainsRune(meta, rune(b)) {
			t.Fatalf("special(%d) disagrees with literal metacharacter set", b)
		}
	}
	var want [16]byte
	for column := range want {
		for bit := range 8 {
			if strings.ContainsRune(meta, rune(column+16*bit)) {
				want[column] += 1 << bit
			}
		}
	}
	if specialBytes != want {
		t.Fatalf("initialized bitmap = %v, want %v", specialBytes, want)
	}
	dir := os.Getenv("GOLEAN_REGEXP_SUPPORT_DIR")
	input, err := os.ReadFile(filepath.Join(dir, "input"))
	if err != nil {
		t.Fatal(err)
	}
	var output strings.Builder
	bitmap := supportWords(specialBytes[:])
	for i, row := range strings.Split(strings.TrimSpace(string(input)), "\n") {
		fields := strings.Fields(row)
		number := func(n int) int {
			x, err := strconv.Atoi(fields[n])
			if err != nil {
				t.Fatalf("row %d: %v", i, err)
			}
			return x
		}
		b, before, after := byte(number(0)), rune(number(1)), rune(number(2))
		metaFlag := 0
		if special(b) {
			metaFlag = 1
		}
		flag := uint64(newLazyFlag(before, after))
		if rune(flag>>32) != before || rune(flag) != after {
			t.Fatalf("row %d: lazy flag failed to round-trip signed words", i)
		}
		captures, length := number(3), number(4)
		re := &Regexp{numSubexp: captures}
		var indices []int
		if length >= 0 {
			indices = make([]int, length, length+3)
			for i := range indices {
				indices[i] = i
			}
		}
		padded := re.pad(indices)
		matchOut := "nil"
		if indices != nil {
			if len(padded) != max(length, 2*(captures+1)) {
				t.Fatalf("row %d: wrong padded extent", i)
			}
			for j, p := range padded {
				want := -1
				if j < length {
					want = j
				}
				if p != want {
					t.Fatalf("row %d: wrong padded capture at %d", i, j)
				}
			}
			matchOut = supportWords(padded)
		} else if padded != nil {
			t.Fatalf("row %d: absent match was padded", i)
		}
		op, rep := syntax.Op(number(5)), number(6)
		runes := []rune{rune(number(7)), rune(number(8))}
		leaf := &syntax.Regexp{Op: syntax.OpLiteral, Rune: runes}
		second := &syntax.Regexp{Op: syntax.OpRepeat, Min: rep, Sub: []*syntax.Regexp{{Op: syntax.OpLiteral, Rune: []rune{rune(number(9))}}}}
		tree := &syntax.Regexp{Op: op, Rune: runes, Min: rep, Sub: []*syntax.Regexp{leaf, second}}
		minimum := minInputLen(tree)
		if op == syntax.OpAnyChar && minimum != 1 {
			t.Fatalf("row %d: any-rune lower bound differs", i)
		}
		fmt.Fprintf(&output, "%s | %d | %d | %s | %d\n", bitmap, metaFlag, flag, matchOut, minimum)
	}
	if err := os.WriteFile(filepath.Join(dir, "output"), []byte(output.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
