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

type codec struct {
	name                  int
	magic                 []byte
	decode, config, fails bool
}

func numbers(xs []byte) string {
	s := make([]string, len(xs))
	for i, x := range xs {
		s[i] = strconv.Itoa(int(x))
	}
	return strings.Join(s, ",")
}

func matches(magic, data []byte) bool {
	if len(magic) != len(data) {
		return false
	}
	for i, b := range magic {
		if b != '?' && b != data[i] {
			return false
		}
	}
	return true
}

func run() error {
	var input, profiles strings.Builder
	var rows []string
	add := func(peek bool, failure int, codecs []codec, magic, payload []byte, testSize int) {
		var row strings.Builder
		fmt.Fprintf(&row, "%d %d %d %d %d", boolInt(peek), failure, len(codecs), len(magic), testSize)
		appendBytes := func(bytes []byte) {
			for _, b := range bytes {
				fmt.Fprintf(&row, " %d", b)
			}
		}
		names := make([]string, len(codecs))
		var trace []string
		var selected codec
		for i, c := range codecs {
			names[i] = strconv.Itoa(c.name)
			fmt.Fprintf(&row, " %d %d %d %d %d", c.name, boolInt(c.decode), boolInt(c.config), boolInt(c.fails), len(c.magic))
			appendBytes(c.magic)
			if selected.name != 0 {
				continue
			}
			n := len(c.magic)
			trace = append(trace, strconv.Itoa(n))
			if n <= len(payload) && (!peek || n != failure) && matches(c.magic, payload[:n]) {
				selected = c
			}
		}
		appendBytes(magic)
		appendBytes(payload)
		outcome := func(enabled bool) string {
			if !enabled {
				return "0:0:"
			}
			status := 1
			if selected.fails {
				status = 2
			}
			return fmt.Sprintf("%d:%d:%s", selected.name, status, numbers(payload))
		}
		want := fmt.Sprintf("%s | %t | %t | %s:%d | %s | %s", strings.Join(names, ","), peek,
			matches(magic, payload[:testSize]), strings.Join(trace, ","), selected.name,
			outcome(selected.decode), outcome(selected.config))
		fmt.Fprintln(&input, row.String())
		fmt.Fprintf(&profiles, "%s\t%s\n", row.String(), want)
		rows = append(rows, want)
	}

	for _, peek := range []bool{false, true} {
		for _, fail := range []int{-1, 0, 1, 2, 3} {
			for _, data := range [][]byte{nil, {'a'}, {'a', 'b'}, {'a', 0}, {0, 255}, {'a', 'b', 'c'}} {
				for _, modes := range [][2]bool{{false, false}, {true, false}, {false, true}, {true, true}} {
					for _, magic := range [][]byte{nil, {'a', '?'}, {'?'}, {255}, {'x', 'y', 'z'}} {
						registered := []codec{{1, []byte{'a', 'b', '?'}, true, true, true},
							{2, []byte{'a', '?'}, modes[0], modes[1], false}, {3, []byte{'a', '?'}, true, true, false}}
						add(peek, fail, registered, magic, data, len(data))
					}
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 17))
		alphabet := []byte{0, '?', 'a', 'b', 128, 255}
		sample := func(n int) []byte {
			b := make([]byte, n)
			for i := range b {
				b[i] = alphabet[random.IntN(len(alphabet))]
			}
			return b
		}
		for i := range 16800 {
			var codecs []codec
			for j := range random.IntN(5) {
				codecs = append(codecs, codec{j + 1, sample(random.IntN(5)), random.IntN(3) != 0,
					random.IntN(3) != 0, random.IntN(3) == 0})
			}
			payload := sample(random.IntN(8))
			add(i%2 == 0, random.IntN(6)-1, codecs, sample(random.IntN(6)), payload, random.IntN(len(payload)+1))
		}
	}
	dir, err := os.MkdirTemp("", "golean-image-dispatch-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "profiles")
	if err := os.WriteFile(path, []byte(profiles.String()), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_IMAGE_DISPATCH_INPUT", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_IMAGE_DISPATCH_INPUT")
	if err := check.TestInPackage("image", "TestGoLeanFormatDispatch", "difftest/image/format-dispatch/testdata/format_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-image-format-dispatch", len(rows), strings.NewReader(input.String())) {
		if want := rows[i]; got != want {
			return fmt.Errorf("profile %d: Lean=%q, want %q", i, got, want)
		}
	}
	fmt.Printf("%d synthetic format profiles matched in Go and Lean\n", len(rows))
	return nil
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
