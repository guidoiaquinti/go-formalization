package main

import (
	"fmt"
	"log"
	"math/rand/v2"
	"path"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type parts struct {
	dir, file, base, ext string
}

func lastByte(raw string, delimiter byte) int {
	last := -1
	for i := range len(raw) {
		if raw[i] == delimiter {
			last = i
		}
	}
	return last
}

func contract(raw string) parts {
	slash := lastByte(raw, '/')
	dir, file := raw[:slash+1], raw[slash+1:]
	base := "."
	if raw != "" {
		trimmed := strings.TrimRight(raw, "/")
		base = trimmed[lastByte(trimmed, '/')+1:]
		if base == "" {
			base = "/"
		}
	}
	ext := ""
	if dot := lastByte(file, '.'); dot >= 0 {
		ext = file[dot:]
	}
	return parts{dir, file, base, ext}
}

func main() {
	var input strings.Builder
	var expected []string
	add := func(raw string) {
		want := contract(raw)
		dir, file := path.Split(raw)
		got := parts{dir, file, path.Base(raw), path.Ext(raw)}
		if got != want {
			log.Fatalf("path %q: Go = %+q, want %+q", raw, got, want)
		}
		input.WriteByte('0')
		for i := range len(raw) {
			fmt.Fprintf(&input, " %d", raw[i])
		}
		input.WriteByte('\n')
		expected = append(expected, fmt.Sprintf("%x|%x|%x|%x", want.dir, want.file, want.base, want.ext))
	}
	add("")
	for first := range 256 {
		add(string([]byte{byte(first)}))
		for second := range 256 {
			add(string([]byte{byte(first), byte(second)}))
		}
	}
	for _, raw := range []string{"///", "/.hidden", "a.ext///", "a.b/c", "x/y.z", "x/../y", "x//..", "C:x\\y.ext", "\xff./\xc0.\x80"} {
		add(raw)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			raw := make([]byte, 3+random.IntN(126))
			for j := range raw {
				switch random.IntN(8) {
				case 0:
					raw[j] = '/'
				case 1:
					raw[j] = '.'
				default:
					raw[j] = byte(random.Uint32())
				}
			}
			add(string(raw))
		}
	}
	for i, got := range check.LeanRows("godiff-path-parts", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean = %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("path.Split, path.Base, path.Ext: %d raw-byte profiles per declaration agreed\n", len(expected))
}
