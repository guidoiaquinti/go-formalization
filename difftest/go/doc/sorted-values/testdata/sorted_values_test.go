package doc

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/token"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type sortedValueSample struct {
	id    int
	token token.Token
	order int
	shape int
	name  string
}

func makeSortedValue(sample sortedValueSample) *Value {
	if sample.id == 0 {
		return nil
	}
	value := &Value{Names: []string{"ignored Value.Names"}, order: sample.order}
	if sample.shape == 0 {
		return value
	}
	decl := &ast.GenDecl{Tok: sample.token}
	switch sample.shape {
	case 1:
		decl.Specs = []ast.Spec{&ast.ValueSpec{Names: []*ast.Ident{ast.NewIdent(sample.name), nil}}}
	case 2:
		decl.Specs = []ast.Spec{&ast.ImportSpec{}, (*ast.ValueSpec)(nil)}
	case 3:
		decl.Specs = []ast.Spec{&ast.ImportSpec{}}
	case 4:
		decl.Specs = []ast.Spec{&ast.ValueSpec{}}
	case 5:
		decl.Specs = []ast.Spec{&ast.ValueSpec{Names: []*ast.Ident{nil}}}
	case 6:
		decl.Specs = []ast.Spec{(*ast.ValueSpec)(nil)}
	}
	value.Decl = decl
	return value
}

func observedSortedValues(input []*Value, tok token.Token) (result []*Value, panicked bool) {
	defer func() { panicked = recover() != nil }()
	return sortedValues(input, tok), false
}

func TestGoLeanSortedValues(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_DOC_SORTED_VALUES_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	out := bufio.NewWriter(file)
	emit := func(input []sortedValueSample, tok token.Token) {
		t.Helper()
		var values []*Value
		if input != nil {
			values = make([]*Value, len(input))
		}
		refs := map[int]*Value{}
		samples := map[*Value]sortedValueSample{}
		var selected []*Value
		projectionPanic := false
		keyPanic := false
		for i, entry := range input {
			if prior, ok := refs[entry.id]; ok {
				values[i] = prior
			} else {
				values[i] = makeSortedValue(entry)
				refs[entry.id] = values[i]
				samples[values[i]] = entry
			}
			if entry.id == 0 || entry.shape == 0 {
				projectionPanic = true
			} else if entry.token == tok {
				selected = append(selected, values[i])
				keyPanic = keyPanic || entry.shape >= 4
			}
		}
		wantPanic := projectionPanic || (keyPanic && len(selected) > 1)
		initial := slices.Clone(values)
		got, panicked := observedSortedValues(values, tok)
		if panicked != wantPanic || !slices.Equal(initial, values) {
			t.Fatalf("profile %+v: panic %t, want %t; input mutated %t",
				input, panicked, wantPanic, !slices.Equal(initial, values))
		}
		if !panicked {
			if got == nil || cap(got) != len(input) || len(got) != len(selected) {
				t.Fatalf("profile %+v: wrong output slice nilness, length or capacity", input)
			}
			if cap(got) > 0 && &got[:cap(got)][0] == &values[0] {
				t.Fatal("result shares input backing")
			}
			for _, spare := range got[:cap(got)][len(got):] {
				if spare != nil {
					t.Fatal("nonzero spare backing entry")
				}
			}
			counts := make(map[*Value]int)
			for _, value := range selected {
				counts[value]++
			}
			for i, value := range got {
				if counts[value] <= 0 {
					t.Fatalf("result contains unselected or excess pointer at %d", i)
				}
				counts[value]--
				if i == 0 {
					continue
				}
				key := func(v *Value) string {
					s := samples[v]
					if s.shape == 1 {
						return s.name
					}
					return ""
				}
				prev := got[i-1]
				if a, b := key(prev), key(value); a > b || (a == b && prev.order > value.order) {
					t.Fatalf("profile %+v: comparator keys out of order", input)
				}
			}
		}
		fmt.Fprintf(out, "%d %d", strconv.IntSize, tok)
		for _, entry := range input {
			if entry.id == 0 {
				fmt.Fprint(out, " -9 0")
				continue
			}
			fmt.Fprintf(out, " -9 %d %d %d %d", entry.id, entry.token, entry.order, entry.shape)
			for i := range len(entry.name) {
				fmt.Fprintf(out, " %d", entry.name[i])
			}
		}
		if panicked {
			fmt.Fprintln(out, "~panic")
			return
		}
		ids := make([]string, len(got))
		for i, value := range got {
			ids[i] = strconv.Itoa(samples[value].id)
		}
		fmt.Fprintf(out, "~%d:%s\n", cap(got), strings.Join(ids, ","))
	}
	a := sortedValueSample{1, token.CONST, 5, 1, "same"}
	b := sortedValueSample{2, token.CONST, -5, 1, "same"}
	c := sortedValueSample{3, token.VAR, 0, 4, ""}
	d := sortedValueSample{4, token.CONST, 1, 2, "ignored"}
	e := sortedValueSample{5, token.CONST, 0, 5, ""}
	f := sortedValueSample{6, token.CONST, 5, 1, "same"}
	maxOrder := int(^uint(0) >> 1)
	for _, fixture := range []struct {
		input []sortedValueSample
		tok   token.Token
	}{
		{nil, token.CONST}, {[]sortedValueSample{}, token.VAR},
		{[]sortedValueSample{c}, token.CONST}, {[]sortedValueSample{c}, token.VAR},
		{[]sortedValueSample{a, b, c, d, f}, token.CONST}, {[]sortedValueSample{d}, token.CONST},
		{[]sortedValueSample{a, e}, token.CONST}, {[]sortedValueSample{{1, token.CONST, 0, 6, ""}, a}, token.CONST},
		{[]sortedValueSample{{0, token.CONST, 0, 1, ""}, a}, token.CONST},
		{[]sortedValueSample{{1, token.VAR, 0, 0, ""}}, token.CONST},
		{[]sortedValueSample{f, b, a, a, c}, token.CONST},
		{[]sortedValueSample{{1, token.CONST, -1, 1, "\xff"}, {2, token.CONST, 0, 1, "\x00"}}, token.CONST},
		{[]sortedValueSample{{1, token.TYPE, 0, 3, ""}, d}, token.TYPE},
		{[]sortedValueSample{d, a, {7, token.CONST, 0, 1, ""}, b}, token.CONST},
		{[]sortedValueSample{{1, token.CONST, maxOrder, 1, "same"}, {2, token.CONST, -maxOrder - 1, 1, "same"}}, token.CONST},
	} {
		emit(fixture.input, fixture.tok)
	}
	names := []string{"x", "a", "", "ab", "α", "\x00", "\xff", "longer", "å"}
	for _, seed := range []uint64{17, 2718, 65537} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			want := []token.Token{token.CONST, token.VAR, token.TYPE}[random.IntN(3)]
			list := make([]sortedValueSample, random.IntN(32))
			for i := range list {
				if i > 0 && random.IntN(12) == 0 {
					list[i] = list[random.IntN(i)]
					continue
				}
				if random.IntN(70) == 0 {
					continue
				}
				tok := want
				if random.IntN(4) == 0 {
					tok = []token.Token{token.VAR, token.CONST, token.ILLEGAL}[random.IntN(3)]
				}
				shape := 1
				if n := random.IntN(100); n < 21 {
					shape = 2 + n%2
				} else if n < 25 {
					shape = []int{0, 4, 5, 6}[n-21]
				}
				list[i] = sortedValueSample{i + 1, tok, random.IntN(9) - 4, shape, names[random.IntN(len(names))]}
			}
			emit(list, want)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
}
