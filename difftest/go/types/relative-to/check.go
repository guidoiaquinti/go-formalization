package main

import (
	"fmt"
	"go/types"
	"log"
	"math/rand/v2"
	"runtime"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	pkg  *types.Package
	id   int
	path string
}

func makeFixture(id int, path, name string) fixture {
	return fixture{types.NewPackage(path, name), id, path}
}

func pathOutput(path string) string {
	digits := make([]string, len(path))
	for i := range len(path) {
		digits[i] = strconv.Itoa(int(path[i]))
	}
	return "path:" + strings.Join(digits, ",")
}

func observe(qualify types.Qualifier, pkg *types.Package) (out string) {
	if qualify == nil {
		return "no qualifier"
	}
	defer func() {
		if raised := recover(); raised != nil {
			if _, ok := raised.(runtime.Error); ok {
				out = "nil package panic"
			} else {
				out = fmt.Sprintf("unexpected panic: %v", raised)
			}
		}
	}()
	return pathOutput(qualify(pkg))
}

func main() {
	var input strings.Builder
	var rows []string
	add := func(qualify types.Qualifier, host, candidate fixture) {
		want := "no qualifier"
		if host.id != 0 {
			switch {
			case candidate.id == 0:
				want = "nil package panic"
			case candidate.id == host.id:
				want = "path:"
			default:
				want = pathOutput(candidate.path)
			}
		}
		if got := observe(qualify, candidate.pkg); got != want {
			log.Fatalf("host %d path %q, candidate %d path %q: got %q, want %q",
				host.id, host.path, candidate.id, candidate.path, got, want)
		}
		fmt.Fprintf(&input, "%d %d", host.id, candidate.id)
		for i := range len(candidate.path) {
			fmt.Fprintf(&input, " %d", candidate.path[i])
		}
		fmt.Fprintln(&input)
		rows = append(rows, want)
	}
	catalog := []fixture{
		{},
		makeFixture(1, "example.org/shared", "shared"),
		makeFixture(2, "example.org/shared", "shared"),
		makeFixture(3, "example.org/shared", "other"),
		makeFixture(4, "example.org/other", "shared"),
		makeFixture(5, "", "empty"),
		{pkg: new(types.Package), id: 6},
		makeFixture(7, "例/パッケージ", "unicode"),
		makeFixture(8, "raw/\x00\xff", "raw"),
	}
	for _, host := range catalog {
		qualify := types.RelativeTo(host.pkg)
		for _, candidate := range catalog {
			add(qualify, host, candidate)
		}
	}

	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		randomPath := func() string {
			path := make([]byte, random.IntN(21))
			for i := range path {
				path[i] = byte(random.Uint64())
			}
			return string(path)
		}
		for i := range 20000 {
			host := makeFixture(1, randomPath(), "fixture")
			var candidate fixture
			switch i % 5 {
			case 0:
				host, candidate = fixture{}, host
			case 1:
				// Leave the candidate nil.
			case 2:
				candidate = host
			case 3:
				candidate = makeFixture(2, host.path, "fixture")
			case 4:
				candidate = makeFixture(2, randomPath(), "fixture")
			}
			add(types.RelativeTo(host.pkg), host, candidate)
		}
	}
	for i, got := range check.LeanRows("godiff-go-types-relative-to", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			log.Fatalf("profile %d: Lean got %q, want %q", i, got, rows[i])
		}
	}
	fmt.Printf("%d go/types.RelativeTo profiles agreed in Go and Lean\n", len(rows))
}
