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
)

func modelExported(id *ast.Ident) bool {
	for _, r := range id.Name {
		return unicode.Is(unicode.Lu, r)
	}
	return false
}

func filterIdentObservation(list []*ast.Ident) (out []*ast.Ident, panicked bool) {
	defer func() { panicked = recover() != nil }()
	out = filterIdentList(list)
	return
}

func updateIdentObservation(list []*ast.Ident) (out bool, panicked bool) {
	defer func() { panicked = recover() != nil }()
	out = updateIdentList(list)
	return
}

func encodeIdBacking(backing []*ast.Ident, identities map[*ast.Ident]int) string {
	if backing == nil {
		return "nil"
	}
	cells := make([]string, len(backing))
	for i, cell := range backing {
		id, found := identities[cell]
		if !found {
			return "unexpected identifier"
		}
		cells[i] = strconv.Itoa(id)
	}
	return strings.Join(cells, ",")
}

func TestGoLeanIdentList(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_DOC_IDENT_LIST_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	emit := func(input []*ast.Ident, length int) {
		t.Helper()
		ids := map[*ast.Ident]int{nil: -1, underscore: 0}
		for _, id := range input {
			if _, seen := ids[id]; !seen {
				ids[id] = len(ids) - 1
			}
		}

		// Freeze the source cells before calculating both mutations.
		filterWant, updateWant := slices.Clone(input), slices.Clone(input)
		kept := make([]*ast.Ident, 0, length)
		hitNil := false
		for i, id := range input[:length] {
			if id == nil {
				hitNil = true
				break
			}
			if modelExported(id) {
				kept = append(kept, id)
			} else {
				updateWant[i] = underscore
			}
		}
		copy(filterWant, kept)
		filterCount, updateFlag := strconv.Itoa(len(kept)), strconv.FormatBool(len(kept) != 0)
		if hitNil {
			filterCount, updateFlag = "panic", "panic"
		}
		filtered, updated := slices.Clone(input), slices.Clone(input)
		got, filterPanic := filterIdentObservation(filtered[:length:len(filtered)])
		if filterPanic != hitNil || !slices.Equal(filtered, filterWant) {
			t.Fatalf("filterIdentList backing %s, panic %t, want %s %t",
				encodeIdBacking(filtered, ids), filterPanic, encodeIdBacking(filterWant, ids), hitNil)
		}
		if !hitNil {
			if len(got) != len(kept) || cap(got) != len(filtered) || (got == nil) != (input == nil) ||
				!slices.Equal(got, kept) {
				t.Fatal("filterIdentList returned the wrong view")
			}
			if cap(got) > 0 && &got[:cap(got)][0] != &filtered[0] {
				t.Fatal("filterIdentList did not return the original backing")
			}
		}
		flag, updatePanic := updateIdentObservation(updated[:length:len(updated)])
		if updatePanic != hitNil || !hitNil && flag != (len(kept) != 0) || !slices.Equal(updated, updateWant) {
			t.Fatalf("updateIdentList backing %s, flag %t, panic %t, want %s %s",
				encodeIdBacking(updated, ids), flag, updatePanic, encodeIdBacking(updateWant, ids), updateFlag)
		}

		kind := 1
		if input == nil {
			kind = 0
		}
		fmt.Fprintf(out, "%d %d", kind, length)
		for _, id := range input {
			if id == nil {
				fmt.Fprint(out, " -1")
				continue
			}
			fmt.Fprintf(out, " %d %d", ids[id], len(id.Name))
			for j := range len(id.Name) {
				fmt.Fprintf(out, " %d", id.Name[j])
			}
		}
		fmt.Fprintf(out, "~%s:%s | %s:%s\n", filterCount, encodeIdBacking(filterWant, ids),
			updateFlag, encodeIdBacking(updateWant, ids))
	}

	emit(nil, 0)
	alphabet := []*ast.Ident{nil, ast.NewIdent("private"), ast.NewIdent("Å")}
	for size := range 6 {
		cells := make([]*ast.Ident, size)
		var walk func(int)
		walk = func(i int) {
			if i == size {
				emit(cells, size)
				return
			}
			for _, id := range alphabet {
				cells[i] = id
				walk(i + 1)
			}
		}
		walk(0)
	}
	for _, name := range []string{"", "_", "α", "Ä", "ǅ", "\xffA", "A\xff", "𐐀",
		"K", "zA", "a", "Ω", "\x00A", "１", "Ａ", "é"} {
		cells := []*ast.Ident{ast.NewIdent("lower"), ast.NewIdent(name), ast.NewIdent("Exported"), nil, ast.NewIdent("Spare")}
		emit(cells, 4)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			length := rng.IntN(13)
			cells := make([]*ast.Ident, length+rng.IntN(5))
			for j := range cells {
				b := make([]byte, rng.IntN(7))
				for i := range b {
					b[i] = byte(rng.Uint32())
				}
				switch rng.IntN(6) {
				case 0:
					continue
				case 1:
					cells[j] = alphabet[1]
				case 2:
					cells[j] = alphabet[2]
				case 3:
					cells[j] = ast.NewIdent(string(rune(rng.IntN(unicode.MaxRune+1))) + string(b))
				default:
					cells[j] = ast.NewIdent(string(b))
				}
			}
			emit(cells, length)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
