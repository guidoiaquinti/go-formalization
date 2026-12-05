package doc

import (
	"bufio"
	"fmt"
	"go/ast"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

func observeSortedFuncs(methods methodSet, all bool) (list []*Func, panicked bool) {
	defer func() { panicked = recover() != nil }()
	return sortedFuncs(methods, all), false
}

func TestGoLeanSortedFuncs(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_DOC_SORTED_FUNCS_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	emit := func(input []*Func, all bool) {
		t.Helper()
		var methods methodSet
		if input != nil {
			methods = make(methodSet, len(input))
		}
		ids := map[*Func]int{}
		var expected []*Func
		wantPanic := false
		var row strings.Builder
		if all {
			row.WriteByte('1')
		} else {
			row.WriteByte('0')
		}
		for i, entry := range input {
			methods["key:"+strconv.Itoa(len(input)-i)] = entry
			row.WriteString(" -1000")
			if entry == nil {
				row.WriteString(" -1")
				wantPanic = true
				continue
			}
			ids[entry] = i + 1
			hasDecl := 0
			if entry.Decl != nil {
				hasDecl = 1
			}
			fmt.Fprintf(&row, " %d %d %d", entry.Level, hasDecl, len(entry.Name))
			for _, text := range []string{entry.Name, entry.Orig} {
				for j := range len(text) {
					fmt.Fprintf(&row, " %d", text[j])
				}
			}
			origin := strings.TrimPrefix(entry.Orig, "*")
			first, _ := utf8.DecodeRuneInString(origin)
			if entry.Decl != nil && (all || entry.Level == 0 || !unicode.Is(unicode.Lu, first)) {
				expected = append(expected, entry)
			}
		}
		slices.SortFunc(expected, func(a, b *Func) int {
			if a.Name < b.Name {
				return -1
			}
			if a.Name > b.Name {
				return 1
			}
			return 0
		})
		list, panicked := observeSortedFuncs(methods, all)
		if panicked != wantPanic || (!panicked && (list == nil || cap(list) != len(input) || !slices.Equal(list, expected))) {
			t.Fatalf("profile %s: panic %t/%t, results %v/%v, capacity %d/%d",
				row.String(), panicked, wantPanic, list, expected, cap(list), len(input))
		}
		for i, entry := range input {
			if got, ok := methods["key:"+strconv.Itoa(len(input)-i)]; !ok || got != entry {
				t.Fatal("sortedFuncs changed the original map")
			}
		}
		if wantPanic {
			fmt.Fprintf(out, "%s~panic\n", row.String())
			return
		}
		result := make([]string, len(expected))
		for i, entry := range expected {
			result[i] = strconv.Itoa(ids[entry])
		}
		fmt.Fprintf(out, "%s~%d:%s\n", row.String(), len(input), strings.Join(result, ","))
	}
	entry := func(name, origin string, level int) *Func {
		return &Func{Name: name, Orig: origin, Level: level, Decl: &ast.FuncDecl{}}
	}
	emit(nil, false)
	emit([]*Func{}, true)
	emit([]*Func{nil}, true)
	emit([]*Func{entry("x", "inner", 1), nil}, false)
	emit([]*Func{{Name: "conflict", Level: 0}}, true)
	emit([]*Func{entry("b", "*É", 1), entry("a", "**É", 1), entry("c", "ǅ", -1)}, false)
	emit([]*Func{entry("b", "*É", 1), entry("a", "**É", 1), entry("c", "ǅ", -1)}, true)
	emit([]*Func{entry("z", "Exported", 0), entry("\xff", "*\xff", 2), entry("", "", 3), entry("\x00", "*", 1)}, false)
	emit([]*Func{entry("a", "X", 1), entry("a\x00", "X", 1), entry("ab", "X", 1)}, true)
	emit([]*Func{entry("z", "É", 1), entry("x", "Ω", -1)}, false)
	special := []string{"", "*", "**X", "A", "*Z", "é", "É", "ǅ", "\xffX", "*\x00X", "*𐐀"}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		raw := func() string {
			data := make([]byte, rng.IntN(10))
			for i := range data {
				data[i] = byte(rng.Uint32())
			}
			return string(data)
		}
		for range 17_000 {
			entries := make([]*Func, rng.IntN(15))
			for i := range entries {
				if rng.IntN(40) == 0 {
					continue
				}
				// The zero byte and final index make names distinct within a map.
				name := raw() + string([]byte{0, byte(i)})
				origin := raw()
				if rng.IntN(2) == 0 {
					origin = special[rng.IntN(len(special))]
				}
				entries[i] = entry(name, origin, rng.IntN(5)-2)
				if rng.IntN(4) == 0 {
					entries[i].Decl = nil
				}
			}
			emit(entries, rng.IntN(2) != 0)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
