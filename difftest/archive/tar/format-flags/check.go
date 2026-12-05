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

func modelString(flags uint) string {
	names := [...]string{"V7", "USTAR", "PAX", "GNU", "STAR"}
	var selected []string
	for i, name := range names {
		if flags>>i&1 == 1 {
			selected = append(selected, name)
		}
	}
	switch len(selected) {
	case 0:
		return "<unknown>"
	case 1:
		return selected[0]
	default:
		return "(" + strings.Join(selected, " | ") + ")"
	}
}

func run() error {
	var input, profiles strings.Builder
	var rows []string
	add := func(flags, mask uint, bytes []byte) {
		var row strings.Builder
		fmt.Fprintf(&row, "%d %d %d", strconv.IntSize, flags, mask)
		ascii := true
		for _, b := range bytes {
			ascii = ascii && b >= 1 && b <= 127
			fmt.Fprintf(&row, " %d", b)
		}
		fmt.Fprintln(&input, row.String())
		intersection := flags & mask
		want := fmt.Sprintf("%s | %t | %d %d %d | %t", modelString(flags), intersection != 0,
			flags+mask-intersection, intersection, flags-intersection, ascii)
		fmt.Fprintf(&profiles, "%s\t%s\n", row.String(), want)
		rows = append(rows, want)
	}
	add(0, 0, nil)
	for first := range 256 {
		add(uint(first), 31, []byte{byte(first)})
		for second := range 256 {
			add(uint(first), uint(second), []byte{byte(first), byte(second)})
		}
	}
	for _, f := range []uint{0, 1, 2, 4, 8, 16, 31, 32, ^uint(0)} {
		for _, m := range []uint{0, 1, 2, 4, 8, 16, 31, 32, ^uint(0)} {
			add(f, m, []byte("tar"))
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, uint64(strconv.IntSize)))
		for i := range 16800 {
			buf := make([]byte, random.IntN(33))
			for j := range buf {
				if i%2 == 0 {
					buf[j] = byte(random.IntN(127) + 1)
				} else {
					buf[j] = byte(random.Uint32())
				}
			}
			add(uint(random.Uint64()), uint(random.Uint64()), buf)
		}
	}
	dir, err := os.MkdirTemp("", "golean-tar-flags-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "profiles")
	if err := os.WriteFile(path, []byte(profiles.String()), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_TAR_FLAGS_INPUT", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_TAR_FLAGS_INPUT")
	if err := check.TestInPackage("archive/tar", "TestGoLeanFormatFlags", "difftest/archive/tar/format-flags/testdata/flags_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-tar-format-flags", len(rows), strings.NewReader(input.String())) {
		if want := rows[i]; got != want {
			return fmt.Errorf("profile %d: Lean=%q, want %q", i, got, want)
		}
	}
	fmt.Printf("%d tar flags and ASCII profiles matched in Go and Lean\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
