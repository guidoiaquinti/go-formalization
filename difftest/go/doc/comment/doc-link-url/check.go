package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mode                   int
	HasLink                bool
	Base, Path, Recv, Name []byte
}

type outcome struct {
	Calls    int
	Panicked bool
	URL      []byte
}

func expected(f fixture) outcome {
	switch f.Mode {
	case 0:
		return outcome{Panicked: true}
	case 2:
		return outcome{Calls: 1}
	case 3:
		if !f.HasLink {
			return outcome{Calls: 1, URL: []byte("N")}
		}
		return outcome{Calls: 1, URL: []byte(strings.Join([]string{"L" + string(f.Path), string(f.Recv), string(f.Name)}, "\x00"))}
	case 4:
		return outcome{Calls: 1, Panicked: true}
	}
	if !f.HasLink {
		return outcome{Panicked: true}
	}

	var result string
	if len(f.Path) != 0 {
		base := string(f.Base)
		if strings.HasSuffix(base, "/") {
			result = base + string(f.Path) + "/"
		} else {
			result = base + "/" + string(f.Path)
		}
	}
	if len(f.Path) == 0 || len(f.Name) != 0 {
		result += "#"
		if len(f.Recv) != 0 {
			result += string(f.Recv) + "."
		}
		result += string(f.Name)
	}
	return outcome{URL: []byte(result)}
}

func render(out outcome) string {
	prefix := "skip"
	if out.Calls == 1 {
		prefix = "call"
	}
	if out.Panicked {
		return prefix + " panic"
	}
	var row strings.Builder
	row.WriteString(prefix + " ok")
	for _, b := range out.URL {
		fmt.Fprintf(&row, " %d", b)
	}
	return row.String()
}

func randomField(r *rand.Rand) []byte {
	switch r.IntN(5) {
	case 0:
		return nil
	case 1:
		return []byte("/")
	default:
		b := make([]byte, 1+r.IntN(16))
		for i := range b {
			b[i] = byte(r.Uint32())
		}
		return b
	}
}

func run() error {
	type checked struct {
		Fixture fixture
		Want    outcome
	}
	var cases []checked
	var input strings.Builder
	add := func(f fixture) {
		cases = append(cases, checked{f, expected(f)})
		hasLink := 0
		if f.HasLink {
			hasLink = 1
		}
		fmt.Fprintf(&input, "%d %d %d %d %d", f.Mode, hasLink, len(f.Base), len(f.Path), len(f.Recv))
		for _, field := range [][]byte{f.Base, f.Path, f.Recv, f.Name} {
			for _, b := range field {
				fmt.Fprintf(&input, " %d", b)
			}
		}
		input.WriteByte('\n')
	}

	for mode := range 5 {
		for _, hasLink := range []bool{false, true} {
			for _, base := range []string{"", "/", "/pkg", "/pkg/", "\xff/"} {
				for _, path := range []string{"", "math", "\x00\xff"} {
					for _, recv := range []string{"", "T"} {
						for _, name := range []string{"", "M", "\x00\xff"} {
							add(fixture{mode, hasLink, []byte(base), []byte(path), []byte(recv), []byte(name)})
						}
					}
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			add(fixture{random.IntN(5), random.IntN(2) == 1, randomField(random), randomField(random), randomField(random), randomField(random)})
		}
	}

	dir, err := os.MkdirTemp("", "golean-doc-link-url-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "cases")
	data, err := json.Marshal(cases)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_DOC_LINK_URL_CASES", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_DOC_LINK_URL_CASES")
	const test = "difftest/go/doc/comment/doc-link-url/testdata/doc_link_url_test.go"
	if err := check.TestInPackage("go/doc/comment", "TestGoLeanDocLinkURL", test); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-doc-comment-doc-link-url", len(cases), strings.NewReader(input.String())) {
		if want := render(cases[i].Want); got != want {
			return fmt.Errorf("case %d (%+v): Lean = %q, want %q", i, cases[i].Fixture, got, want)
		}
	}
	fmt.Printf("go/doc/comment.Printer.docLinkURL: %d profiles agreed\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
