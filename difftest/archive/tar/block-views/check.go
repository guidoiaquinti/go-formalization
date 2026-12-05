package main

import (
	"bytes"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func numbers(data []byte) string {
	s := make([]string, len(data))
	for i, b := range data {
		s[i] = strconv.Itoa(int(b))
	}
	return strings.Join(s, ",")
}

func run() error {
	var input, profiles strings.Builder
	var rows []string
	add := func(offset, base, step, width, fill, prior int, source []byte) {
		var row strings.Builder
		fmt.Fprintf(&row, "%d %d %d %d %d %d", offset, base, step, width, fill, prior)
		for _, data := range source {
			fmt.Fprintf(&row, " %d", data)
		}
		fmt.Fprintln(&input, row.String())

		before := byte(base + offset*step)
		view := fmt.Sprintf("512 %d %d", before, ^before)
		views := strings.Repeat(view+" | ", 5)
		field := bytes.Repeat([]byte{byte(fill)}, width)
		copy(field, source)
		errorState := prior
		switch {
		case len(source) < width:
			field[len(source)] = 0
		case len(source) > width:
			errorState = 1
			if field[width-1] == '/' {
				end := width - 1
				for end > 0 && field[end-1] == '/' {
					end--
				}
				field[end] = 0
			}
		}
		parsed := source
		for i, b := range source {
			if b == 0 {
				parsed = source[:i]
				break
			}
		}
		want := fmt.Sprintf("%s512 0 | %d:%s | [%s]", views, errorState, numbers(field), numbers(parsed))
		fmt.Fprintf(&profiles, "%s\t%s\n", row.String(), want)
		rows = append(rows, want)
	}
	for offset := range 512 {
		for _, source := range [][]byte{nil, {'a'}, {'/', '/', '/', 'b'}, {'a', '/', '/', '/', 'b'}, {'a', 0, 'b'}, {0, 255}} {
			width := offset%5 + 1
			add(offset, offset%256, 7, width, 204, offset%3, source)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, uint64(strconv.IntSize)))
		for i := range 16800 {
			width := random.IntN(32) + 1
			source := make([]byte, random.IntN(40))
			const alphabet = "aBcd012/-."
			for j := range source {
				source[j] = alphabet[random.IntN(len(alphabet))]
			}
			if len(source) > width && i%4 == 0 {
				source[width-1] = '/'
				if width > 1 {
					source[width-2] = '/'
				}
			}
			if len(source) != 0 && i%8 == 1 {
				source[random.IntN(len(source))] = 0
			}
			add(random.IntN(512), random.IntN(256), random.IntN(256), width, random.IntN(256), i%3, source)
		}
	}
	dir, err := os.MkdirTemp("", "golean-tar-block-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "profiles")
	if err := os.WriteFile(path, []byte(profiles.String()), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_TAR_BLOCK_INPUT", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_TAR_BLOCK_INPUT")
	if err := check.TestInPackage("archive/tar", "TestGoLeanBlockViews", "difftest/archive/tar/block-views/testdata/block_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-tar-block-views", len(rows), strings.NewReader(input.String())) {
		if want := rows[i]; got != want {
			return fmt.Errorf("profile %d: Lean=%q, want %q", i, got, want)
		}
	}
	fmt.Printf("%d tar block and string profiles matched in Go and Lean\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
