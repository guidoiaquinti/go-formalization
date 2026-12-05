package main

import (
	"fmt"
	"go/token"
	"log"
	"math"
	"math/rand/v2"
	"runtime"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func nilFile(call func(*token.File)) (raised any) {
	defer func() { raised = recover() }()
	call(nil)
	return nil
}

func main() {
	for _, method := range []struct {
		name string
		call func(*token.File)
	}{
		{"Base", func(file *token.File) { file.Base() }},
		{"Size", func(file *token.File) { file.Size() }},
		{"Name", func(file *token.File) { file.Name() }},
	} {
		if raised := nilFile(method.call); raised == nil {
			log.Fatalf("nil File.%s unexpectedly returned", method.name)
		} else if _, ok := raised.(runtime.Error); !ok {
			log.Fatalf("nil File.%s panic was %T, want runtime.Error", method.name, raised)
		}
	}

	var input strings.Builder
	input.WriteString("0 0 0\n")
	expected := []string{"panic panic [panic]"}
	appendCase := func(file *token.File, name string, base, size int) {
		if got := file.Base(); got != base {
			log.Fatalf("file %q size=%d: Go returned base %d, want %d", name, size, got, base)
		}
		if got := file.Size(); got != size {
			log.Fatalf("file %q base=%d: Go returned size %d, want %d", name, base, got, size)
		}
		if got := file.Name(); got != name {
			log.Fatalf("file base=%d size=%d: Go returned name %q, want %q", base, size, got, name)
		}
		fmt.Fprintf(&input, "1 %d %d", base, size)
		var bytes []string
		for i := range len(name) {
			fmt.Fprintf(&input, " %d", name[i])
			bytes = append(bytes, strconv.Itoa(int(name[i])))
		}
		input.WriteByte('\n')
		expected = append(expected, fmt.Sprintf("%d %d [%s]", base, size, strings.Join(bytes, ",")))
	}
	appendCase(new(token.File), "", 0, 0)

	add := func(name string, base, size int) {
		appendCase(token.NewFileSet().AddFile(name, base, size), name, base, size)
	}
	for _, name := range []string{"", "fixture.go"} {
		for _, base := range []int{1, 2, 255, math.MaxInt - 2} {
			for _, size := range []int{0, 1} {
				add(name, base, size)
			}
		}
	}
	for _, name := range []string{" a.go", "bad\xff.go", "é.go", "a\x00b.go"} {
		add(name, 5, 0)
	}
	files := token.NewFileSet()
	appendCase(files.AddFile("", -1, 3), "", 1, 3)
	appendCase(files.AddFile("fixture.go", -1, 7), "fixture.go", 5, 7)
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			size := random.IntN(1 << 20)
			named := random.IntN(2)
			base := 1 + random.IntN(math.MaxInt-size-1)
			name := ""
			if named != 0 {
				name = string([]byte{byte(base), byte(size), byte(size >> 8)})
			}
			add(name, base, size)
		}
	}
	for i, got := range check.LeanRows("godiff-go-token-file-base", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d file metadata profiles agreed in Go and Lean\n", len(expected))
}
