package main

import (
	"encoding/json"
	"fmt"
	"go/doc/comment"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Text, Before, After     string
	PackageMode, SymbolMode int
}

type outcome struct {
	Call, Key, Symbol        string
	Status, Path, Recv, Name string
}

func exportedName(name string) bool {
	first, _ := utf8.DecodeRuneInString(name)
	if !unicode.Is(unicode.Lu, first) {
		return false
	}
	for _, ch := range name {
		if !unicode.IsLetter(ch) && ch != '_' && (ch < '0' || ch > '9') {
			return false
		}
	}
	return true
}

func fullPath(name string) bool {
	if strings.HasPrefix(name, "-") {
		return false
	}
	for component := range strings.SplitSeq(name, "/") {
		if component == "" || strings.HasPrefix(component, ".") || strings.HasSuffix(component, ".") {
			return false
		}
		for _, ch := range component {
			if !(ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' ||
				ch >= '0' && ch <= '9' || strings.ContainsRune("-.~_+", ch)) {
				return false
			}
		}
	}
	return true
}

func expected(f fixture) outcome {
	validNeighbor := func(r rune) bool {
		return strings.ContainsRune(" \t\n", r) || unicode.Is(unicode.P, r)
	}
	first, _ := utf8.DecodeRuneInString(f.After)
	last, _ := utf8.DecodeLastRuneInString(f.Before)
	if (f.Before != "" && !validNeighbor(last)) || (f.After != "" && !validNeighbor(first)) {
		return outcome{Call: "skip", Status: "miss"}
	}

	parts := strings.Split(strings.TrimPrefix(f.Text, "*"), ".")
	popName := func() string {
		last := parts[len(parts)-1]
		if !exportedName(last) {
			return ""
		}
		parts = parts[:len(parts)-1]
		return last
	}
	name, recv := popName(), ""
	if name != "" && len(parts) != 0 {
		recv = popName()
	}
	pkg := strings.Join(parts, ".")
	out := outcome{Call: "skip", Status: "miss"}
	success := func(path string) outcome {
		out.Status, out.Path, out.Recv, out.Name = "ok", path, recv, name
		return out
	}
	if pkg == "" {
		if f.PackageMode == 0 || f.SymbolMode == 0 {
			out.Status = "panic"
			return out
		}
		out.Call, out.Key, out.Symbol = "sym", recv, name
		switch f.SymbolMode {
		case 2:
			return success("")
		case 3:
			out.Status = "panic"
		}
		return out
	}
	if strings.ContainsRune(pkg, '/') {
		if fullPath(pkg) {
			return success(pkg)
		}
		return out
	}
	if f.PackageMode <= 1 {
		out.Status = "panic"
		return out
	}
	if f.PackageMode >= 3 {
		out.Call, out.Key = "pkg", pkg
		switch f.PackageMode {
		case 4:
			return success("example.org/doc")
		case 5:
			return success("")
		case 6:
			out.Status = "panic"
			return out
		}
	}
	if path, ok := comment.DefaultLookupPackage(pkg); ok {
		return success(path)
	}
	return out
}

func wire(value string) string {
	parts := make([]string, len(value))
	for i := range len(value) {
		parts[i] = strconv.Itoa(int(value[i]))
	}
	return strings.Join(parts, ".")
}

func render(out outcome) string {
	call := out.Call
	if call == "pkg" || call == "sym" {
		call += ":" + wire(out.Key)
		if out.Call == "sym" {
			call += ":" + wire(out.Symbol)
		}
	}
	result := out.Status
	if result == "ok" {
		result += ":" + wire(out.Path) + ":" + wire(out.Recv) + ":" + wire(out.Name)
	}
	return call + " " + result
}

func compare() error {
	type row struct {
		Fixture fixture
		Want    outcome
	}
	var cases []row
	var lean strings.Builder
	add := func(f fixture) {
		cases = append(cases, row{f, expected(f)})
		fmt.Fprintf(&lean, "%d %d %d", strconv.IntSize, f.PackageMode, f.SymbolMode)
		for _, field := range []string{f.Text, f.Before, f.After} {
			fmt.Fprintf(&lean, " %d", len(field))
			for i := range len(field) {
				fmt.Fprintf(&lean, " %d", field[i])
			}
		}
		lean.WriteByte('\n')
	}
	for _, f := range []fixture{
		{"", "", "", 2, 2},
		{"*Name", "", "", 4, 2},
		{"**Name", "", "", 2, 2},
		{"*Type.Method", "«", "»", 2, 2},
		{"math.Sin", "line\n", "\ttext", 3, 0},
		{"math.Sin", "", "", 5, 3},
		{"math.Sin", "", "", 6, 3},
		{"math.Sin", "word", "!", 6, 3},
		{"math.Sin", "(", "\r", 6, 3},
		{"math.Sin", "😀", "!", 6, 3},
		{"math.Sin", "(", "\u00a0", 6, 3},
		{"example.org/pkg.Type.Method", "", "", 0, 0},
		{"example.org/pkg.Type.Method", "", "", 1, 3},
		{"example.org/pkg", "", "", 6, 3},
		{"pkg//sub.Name", "", "", 6, 3},
		{"Name", "", "", 1, 2},
		{"Name", "", "", 0, 2},
		{"Name", "", "", 2, 0},
		{"Name", "", "", 2, 3},
		{"missing.Name", "", "", 3, 2},
		{"pkg.Élan", "", "", 4, 2},
		{"pkg.Type.ǅ", "", "", 4, 2},
		{"Doc.Ω２", "\t", "\n", 1, 3},
		{".Type.Name", "", "", 2, 2},
	} {
		add(f)
	}

	texts := []string{"", "Name", "Name2", "Type.Method", "Type.Method_2", "pkg.Type.Name",
		"math.Sin", "math", "fmt", "alias", "example.org/doc", "example.org/doc.Type.Name",
		"example.org/doc/extra", "example.org/.hidden", "example.org/doc/", "-pkg/doc",
		"example.org/doc//extra", "Doc.Élan", "Doc.ǅ", "Éclair", "ΑβΓ", "Éclair.Μεθοδος",
		"Doc.Ω２", "lower", "Type.lower", ".Name", "Doc..Name", "go/ast.Ident"}
	neighbors := []string{"", " ", "\t", "\n", "\r", "\u00a0", "word", ".", "，", "«", "—", "😀"}
	seeds := []uint64{17, 2718, 65537}
	for _, seed := range seeds {
		random := rand.New(rand.NewPCG(seed, 0))
		for i := range 20000 {
			text := texts[random.IntN(len(texts))]
			text = strings.Repeat("*", random.IntN(3)) + text
			before := neighbors[random.IntN(len(neighbors))]
			after := neighbors[random.IntN(len(neighbors))]
			if i%2 == 0 {
				before, after = "neighbor"+before, after+"neighbor"
			}
			add(fixture{text, before, after, random.IntN(7), random.IntN(4)})
		}
	}

	dir, err := os.MkdirTemp("", "golean-doc-comment-doc-link-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "cases.json")
	rows, err := json.Marshal(cases)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, rows, 0600); err != nil {
		return err
	}
	const casesEnv = "GOLEAN_DOC_COMMENT_DOC_LINK_CASES"
	if err := os.Setenv(casesEnv, path); err != nil {
		return err
	}
	defer os.Unsetenv(casesEnv)
	const fixture = "difftest/go/doc/comment/doc-link/testdata/doc_link_test.go"
	if err := check.TestInPackage("go/doc/comment", "TestGoLeanDocCommentDocLink", fixture); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-doc-comment-doc-link", len(cases), strings.NewReader(lean.String())) {
		if want := render(cases[i].Want); got != want {
			return fmt.Errorf("case %d %+v: Lean returned %q, want %q", i, cases[i].Fixture, got, want)
		}
	}
	fmt.Printf("go/doc/comment.parseDoc.docLink: %d Go and Lean cases agree (PCG seeds %v, stream 0)\n", len(cases), seeds)
	return nil
}

func main() {
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}
