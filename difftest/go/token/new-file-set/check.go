package main

import (
	"fmt"
	"go/token"
	"log"
	"math"
	"math/rand/v2"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func checkEmpty(set *token.FileSet) {
	if set == nil || set.Base() != 1 || set.File(1) != nil || set.File(token.NoPos) != nil {
		log.Fatal("expected an initialized empty file set")
	}
	set.Iterate(func(file *token.File) bool {
		log.Fatalf("empty file set contains %q", file.Name())
		return false
	})
}

func main() {
	first, second := token.NewFileSet(), token.NewFileSet()
	checkEmpty(first)
	checkEmpty(second)
	if first == second {
		log.Fatal("NewFileSet returned a shared instance")
	}
	file := first.AddFile("one.go", -1, 0)
	if first.File(1) != file {
		log.Fatal("first file not registered in its file set")
	}
	checkEmpty(second)

	var input strings.Builder
	input.WriteString("1 0 0\n")
	expected := []string{"1 true true"}
	appendCase := func(set *token.FileSet, want, populated int) {
		if got := set.Base(); got != want {
			log.Fatalf("Base returned %d, want %d", got, want)
		}
		fmt.Fprintf(&input, "0 %d %d\n", want, populated)
		expected = append(expected, strconv.Itoa(want))
	}
	appendCase(new(token.FileSet), 0, 0)
	add := func(base, size int, remove bool) {
		set := token.NewFileSet()
		file := set.AddFile("fixture.go", base, size)
		want := base + size + 1
		appendCase(set, want, 1)
		if remove {
			set.RemoveFile(file)
			appendCase(set, want, 0)
		}
	}

	for _, base := range []int{1, 2, 255, math.MaxInt - 2} {
		for _, size := range []int{0, 1} {
			add(base, size, true)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			size := random.IntN(1 << 20)
			add(1+random.IntN(math.MaxInt-size-1), size, false)
		}
	}
	for i, got := range check.LeanRows("godiff-go-token-new-file-set", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("NewFileSet initial state and %d FileSet.Base profiles agreed in Go and Lean\n", len(expected)-1)
}
