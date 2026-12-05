package main

import (
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func wantWithoutInst(name string) string {
	open, close := -1, -1
	for i := range len(name) {
		switch name[i] {
		case '[':
			if open == -1 {
				open = i
			}
		case ']':
			close = i
		}
	}
	if open == -1 || close == -1 {
		return name
	}
	return name[:open] + name[close+1:]
}

func render(name string) string {
	parts := make([]string, len(name))
	for i := range parts {
		parts[i] = strconv.Itoa(int(name[i]))
	}
	return strings.Join(parts, ",")
}

func compare() error {
	var native, lean strings.Builder
	var expected []string
	add := func(name string) {
		star := strings.TrimPrefix(name, "*")
		plain := wantWithoutInst(name)
		fmt.Fprintf(&native, "x%x x%x x%x\n", name, star, plain)
		lean.WriteByte('0')
		for i := range len(name) {
			fmt.Fprintf(&lean, " %d", name[i])
		}
		lean.WriteByte('\n')
		expected = append(expected, render(star)+"|"+render(plain))
	}

	add("")
	for first := range 256 {
		add(string([]byte{byte(first)}))
		for second := range 256 {
			add(string([]byte{byte(first), byte(second)}))
		}
	}
	for _, name := range []string{
		"**T", "T*", "*\x00\xff", "T[A[B]]_ok", "]X[", "T[A",
		"T]A", "A[B]C[D]E", "T[\xff]名", "[]_suffix", "*T[A]", "[[]",
	} {
		add(name)
	}
	seeds := []uint64{17, 103, 2027}
	for _, seed := range seeds {
		random := rand.New(rand.NewPCG(seed, 0))
		for i := range 20000 {
			raw := make([]byte, 3+random.IntN(42))
			for j := range raw {
				raw[j] = byte(random.Uint32())
			}
			if i%2 == 0 {
				raw[0] = '*'
			}
			if i%3 != 0 {
				raw[1+random.IntN(len(raw)-1)] = '['
				raw[1+random.IntN(len(raw)-1)] = ']'
			}
			add(string(raw))
		}
	}

	dir, err := os.MkdirTemp("", "golean-doc-name-parts-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "cases")
	if err := os.WriteFile(path, []byte(native.String()), 0600); err != nil {
		return err
	}
	const casesEnv = "GOLEAN_DOC_NAME_PARTS_CASES"
	if err := os.Setenv(casesEnv, path); err != nil {
		return err
	}
	defer os.Unsetenv(casesEnv)
	const fixture = "difftest/go/doc/name-parts/testdata/name_parts_test.go"
	if err := check.TestInPackage("go/doc", "TestGoLeanDocNameParts", fixture); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-doc-name-parts", len(expected), strings.NewReader(lean.String())) {
		if got != expected[i] {
			return fmt.Errorf("case %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("go/doc.removeStar and nameWithoutInst: %d Go and Lean cases agree (PCG seeds %v, stream 0)\n", len(expected), seeds)
	return nil
}

func main() {
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}
