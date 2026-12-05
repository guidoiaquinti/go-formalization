package main

import (
	"fmt"
	"go/doc/comment"
	"log"
	"math/rand/v2"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	present bool
	base    string
	path    string
	recv    string
	name    string
}

func reference(f fixture) (string, bool) {
	if !f.present {
		return "", true
	}

	var anchor string
	if f.path == "" || f.name != "" {
		anchor = "#" + f.name
		if f.recv != "" {
			anchor = strings.Join([]string{"#" + f.recv, f.name}, ".")
		}
	}
	if f.path == "" {
		return anchor, false
	}

	if len(f.base) != 0 && f.base[len(f.base)-1] == '/' {
		return strings.Join([]string{f.base, f.path, "/", anchor}, ""), false
	}
	return strings.Join([]string{f.base, "/", f.path, anchor}, ""), false
}

func observe(f fixture) (url string, panicked bool) {
	var link *comment.DocLink
	if f.present {
		link = &comment.DocLink{
			Text:       []comment.Text{comment.Plain("ignored display text")},
			ImportPath: f.path,
			Recv:       f.recv,
			Name:       f.name,
		}
	}
	defer func() {
		if recover() != nil {
			panicked = true
		}
	}()
	return link.DefaultURL(f.base), false
}

func randomBytes(random *rand.Rand) string {
	switch random.IntN(5) {
	case 0:
		return ""
	case 1:
		return "/"
	default:
		b := make([]byte, 1+random.IntN(24))
		for i := range b {
			b[i] = byte(random.Uint32())
		}
		if random.IntN(3) == 0 {
			b[len(b)-1] = '/'
		}
		return string(b)
	}
}

func main() {
	var input strings.Builder
	var expected []string
	add := func(f fixture) {
		want, panicExpected := reference(f)
		if got, panicked := observe(f); panicked != panicExpected || got != want {
			log.Fatalf("input %#v: Go = (%q, panic %t), want (%q, panic %t)", f, got, panicked, want, panicExpected)
		}
		flag := 0
		if f.present {
			flag = 1
		}
		fmt.Fprintf(&input, "%d %d %d %d", flag, len(f.base), len(f.path), len(f.recv))
		for _, field := range []string{f.base, f.path, f.recv, f.name} {
			for i := range len(field) {
				fmt.Fprintf(&input, " %d", field[i])
			}
		}
		input.WriteByte('\n')
		if panicExpected {
			expected = append(expected, "panic")
		} else {
			var output strings.Builder
			output.WriteString("ok")
			for i := range len(want) {
				fmt.Fprintf(&output, " %d", want[i])
			}
			expected = append(expected, output.String())
		}
	}
	for _, base := range []string{"", "/", "/pkg", "/pkg/", "//", "a#q?x", string([]byte{0xff, '/'})} {
		for _, path := range []string{"", "math", "/a/", string([]byte{0, 0x80})} {
			for _, recv := range []string{"", "T", string([]byte{0xfe, '.'})} {
				for _, name := range []string{"", "Name", string([]byte{0, '#', 0x81})} {
					add(fixture{true, base, path, recv, name})
				}
			}
		}
	}
	add(fixture{})
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			add(fixture{true, randomBytes(random), randomBytes(random), randomBytes(random), randomBytes(random)})
		}
	}
	for i, got := range check.LeanRows("godiff-doc-comment-default-url", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("case %d: Lean = %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("go/doc/comment.DocLink.DefaultURL: %d raw-byte profiles agreed\n", len(expected))
}
