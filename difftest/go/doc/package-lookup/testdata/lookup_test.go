package doc

import (
	"fmt"
	"math/rand/v2"
	"os"
	"sort"
	"strings"
	"testing"
)

type lookupProfile struct {
	query, recv, sym string
	isSelf           bool
	importMode       int
	symbolMode       int
}

func writeField(out *strings.Builder, value string) {
	fmt.Fprintf(out, " %d", len(value))
	for _, b := range []byte(value) {
		fmt.Fprintf(out, " %d", b)
	}
}

func panicObserved(call func()) (yes bool) {
	defer func() { yes = recover() != nil }()
	call()
	return
}

func compareProfile(t *testing.T, rows *strings.Builder, input lookupProfile) {
	t.Helper()
	pkg := new(Package)
	pkg.Name = input.query + "\x00"
	if input.isSelf {
		pkg.Name = input.query
	}
	path, wantPath, wantOK := "example.test/"+input.query, "", input.isSelf
	switch input.importMode {
	case 0:
	case 1:
		pkg.importByName = make(map[string]string)
	case 2:
		pkg.importByName = map[string]string{input.query + ".": "unrelated"}
	case 3:
		pkg.importByName = map[string]string{input.query: path, input.query + ".": "unrelated"}
		wantPath, wantOK = path, true
	case 4:
		pkg.importByName = map[string]string{input.query: "", input.query + ".": "unrelated"}
		wantOK = false
	}

	parts := []string{input.sym}
	if input.recv != "" {
		parts = []string{input.recv, input.sym}
	}
	key := strings.Join(parts, ".")
	wantSym := input.symbolMode == 3
	switch input.symbolMode {
	case 0:
	case 1:
		pkg.syms = make(map[string]bool)
	case 2:
		pkg.syms = map[string]bool{key + ".": true}
	case 3, 4:
		pkg.syms = map[string]bool{key: wantSym, key + ".": !wantSym}
	}

	gotPath, gotOK := pkg.lookupPackage(input.query)
	gotSym := pkg.lookupSym(input.recv, input.sym)
	if gotPath != wantPath || gotOK != wantOK || gotSym != wantSym {
		t.Fatalf("profile %+v: package=(%q,%t), symbol=%t, want (%q,%t), %t",
			input, gotPath, gotOK, gotSym, wantPath, wantOK, wantSym)
	}

	fmt.Fprintf(rows, "1 %d %d", len(pkg.importByName), len(pkg.syms))
	for _, field := range []string{pkg.Name, input.query, input.recv, input.sym} {
		writeField(rows, field)
	}
	importKeys := make([]string, 0, len(pkg.importByName))
	for k := range pkg.importByName {
		importKeys = append(importKeys, k)
	}
	sort.Strings(importKeys)
	for _, k := range importKeys {
		writeField(rows, k)
		writeField(rows, pkg.importByName[k])
	}
	symbolKeys := make([]string, 0, len(pkg.syms))
	for k := range pkg.syms {
		symbolKeys = append(symbolKeys, k)
	}
	sort.Strings(symbolKeys)
	for _, k := range symbolKeys {
		writeField(rows, k)
		flag := 0
		if pkg.syms[k] {
			flag = 1
		}
		fmt.Fprintf(rows, " %d", flag)
	}
	fmt.Fprintf(rows, "|%t:", gotOK)
	for i, b := range []byte(gotPath) {
		if i != 0 {
			rows.WriteByte(',')
		}
		fmt.Fprint(rows, b)
	}
	fmt.Fprintf(rows, " | %t\n", gotSym)
}

func randomName(random *rand.Rand) string {
	name := make([]byte, random.IntN(13))
	for i := range name {
		switch random.IntN(4) {
		case 0:
			name[i] = '.'
		default:
			name[i] = byte(random.Uint32())
		}
	}
	return string(name)
}

func TestGoLeanPackageLookup(t *testing.T) {
	var rows strings.Builder
	var absent *Package
	for _, recv := range []string{"", "T"} {
		if !panicObserved(func() { absent.lookupPackage("x") }) ||
			!panicObserved(func() { absent.lookupSym(recv, "M") }) {
			t.Fatalf("nil package did not panic for receiver name %q", recv)
		}
		fmt.Fprint(&rows, "0 0 0")
		for _, field := range []string{"", "x", recv, "M"} {
			writeField(&rows, field)
		}
		fmt.Fprintln(&rows, "|panic | panic")
	}
	cases := []lookupProfile{
		{"", "", "", true, 0, 0},
		{"x", "", "M", false, 1, 1},
		{"x", "", "T.M", true, 2, 3},
		{"x", "T", "M", true, 3, 3},
		{"x", "T", "M", true, 4, 4},
		{"x", "T", "M", false, 3, 2},
		{"x", "T.", "", false, 4, 3},
		{"\xff", "", ".", false, 0, 3},
		{"\x00.", ".", "\xff", true, 3, 4},
		{"", ".", "", true, 4, 2},
		{"", "T", "", false, 2, 4},
	}
	for _, input := range cases {
		compareProfile(t, &rows, input)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			compareProfile(t, &rows, lookupProfile{
				query: randomName(random), recv: randomName(random), sym: randomName(random),
				isSelf: random.IntN(2) == 0, importMode: random.IntN(5), symbolMode: random.IntN(5),
			})
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_DOC_PACKAGE_LOOKUP_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
