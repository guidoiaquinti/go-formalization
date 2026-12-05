package doc

import (
	"fmt"
	"go/ast"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

var specNameValues = []string{"", "a", "Z", "_", "É", "𝔘", "\x00", "\xff"}

type specNamesInput struct {
	kind  int
	names []int
}

func observeSpecNames(specs []ast.Spec) (names []string, failed bool) {
	defer func() { failed = recover() != nil }()
	return specNames(specs), false
}

func TestGoLeanSpecNames(t *testing.T) {
	fixed := [][]specNamesInput{
		nil, {},
		{{kind: 0}},
		{{kind: 0, names: []int{0, 7, 0}}, {kind: 0}, {kind: 0, names: []int{4, 6}}},
		{{kind: 1}},
		{{kind: 2}},
		{{kind: 3}},
		{{kind: 0, names: []int{1, -1, 2}}},
		{{kind: 0, names: []int{1}}, {kind: 2}, {kind: 0, names: []int{3}}},
		{{kind: 0, names: []int{5, 6, 7, 0}}},
	}
	var rows strings.Builder
	check := func(label string, profile []specNamesInput) {
		t.Helper()
		var specs []ast.Spec
		if profile != nil {
			specs = make([]ast.Spec, 0, len(profile))
		}
		input := []string{"0"}
		want := make([]string, 0)
		var wantIDs []string
		wantPanic := false
		for _, spec := range profile {
			if spec.kind != 0 {
				switch spec.kind {
				case 1:
					specs = append(specs, nil)
				case 2:
					specs = append(specs, (*ast.ValueSpec)(nil))
				case 3:
					specs = append(specs, &ast.TypeSpec{})
				}
				input = append(input, "-3")
				wantPanic = true
				continue
			}
			value := &ast.ValueSpec{}
			for _, name := range spec.names {
				id := strconv.Itoa(name)
				input = append(input, id)
				if name < 0 {
					value.Names = append(value.Names, nil)
					wantPanic = true
				} else {
					text := specNameValues[name]
					value.Names = append(value.Names, ast.NewIdent(text))
					want = append(want, text)
					wantIDs = append(wantIDs, id)
				}
			}
			input = append(input, "-2")
			specs = append(specs, value)
		}
		got, panicked := observeSpecNames(specs)
		if panicked != wantPanic || (!panicked && (got == nil || !slices.Equal(got, want))) {
			t.Fatalf("%s %v: specNames = %q, panic %t, want %q, panic %t", label, profile, got, panicked, want, wantPanic)
		}
		result := "ok:" + strings.Join(wantIDs, ",")
		if wantPanic {
			result = "panic"
		}
		fmt.Fprintf(&rows, "%s~%s\n", strings.Join(input, " "), result)
	}
	for i, profile := range fixed {
		check(fmt.Sprintf("fixed %d", i), profile)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for trial := range 17000 {
			profile := make([]specNamesInput, random.IntN(10))
			for i := range profile {
				if random.IntN(20) == 0 {
					profile[i].kind = 1 + random.IntN(3)
					continue
				}
				profile[i].names = make([]int, random.IntN(10))
				for j := range profile[i].names {
					if random.IntN(24) == 0 {
						profile[i].names[j] = -1
					} else {
						profile[i].names[j] = random.IntN(len(specNameValues))
					}
				}
			}
			check(fmt.Sprintf("seed %d trial %d", seed, trial), profile)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_DOC_SPEC_NAMES_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
