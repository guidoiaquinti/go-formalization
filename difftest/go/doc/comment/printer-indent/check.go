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

func randomBytes(r *rand.Rand) []byte {
	switch r.IntN(5) {
	case 0:
		return nil
	case 1:
		return []byte{'\n'}
	default:
		line := make([]byte, 1+r.IntN(18))
		alphabet := []byte{' ', '\t', '\r', '\n', 'x', 0x80, 0, 'y'}
		for i := range line {
			line[i] = alphabet[r.IntN(len(alphabet))]
		}
		if r.IntN(3) == 0 {
			line = append(line, byte(r.Uint32()))
		}
		return line
	}
}

func run() error {
	inputs := boundaries()
	for _, seed := range []uint64{17, 103, 2027} {
		r := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			inputs = append(inputs, randomInput(r))
		}
	}
	type checked struct {
		Input fixture
		Want  string
	}
	cases := make([]checked, 0, len(inputs))
	var rows strings.Builder
	for _, f := range inputs {
		cases = append(cases, checked{f, expected(f)})
		writeRow(&rows, f)
		rows.WriteByte('\n')
	}
	dir, err := os.MkdirTemp("", "golean-printer-indent-")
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
	if err := os.Setenv("GOLEAN_DOC_INDENT_CASES", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_DOC_INDENT_CASES")
	const overlay = "difftest/go/doc/comment/printer-indent/testdata/fixture_test.go"
	if err := check.TestInPackage("go/doc/comment", "TestGoLeanIndent", overlay); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-doc-comment-printer-indent", len(cases), strings.NewReader(rows.String())) {
		if got != cases[i].Want {
			return fmt.Errorf("case %d %+v: Lean = %q, want %q", i, cases[i].Input, got, cases[i].Want)
		}
	}
	fmt.Printf("go/doc/comment.commentPrinter.indent: %d profiles agreed\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

type fixture struct {
	Receiver, Buffer, CanUnread bool
	Content, Padding, Text      []byte
}

func flag(ok bool) int {
	if ok {
		return 1
	}
	return 0
}

func expected(f fixture) string {
	if !f.Buffer {
		if len(f.Text) == 0 {
			return "nil"
		}
		return "panic"
	}
	var out strings.Builder
	fmt.Fprintf(&out, "buffer %d", flag(len(f.Text) == 0 && f.CanUnread))
	text := strings.ReplaceAll(string(f.Text), "\n", "\n"+string(f.Padding))
	for _, part := range []string{string(f.Content), text} {
		for i := range len(part) {
			fmt.Fprintf(&out, " %d", part[i])
		}
	}
	return out.String()
}

func writeRow(row *strings.Builder, f fixture) {
	fmt.Fprintf(row, "%d %d %d %d %d", flag(f.Receiver), flag(f.Buffer), flag(f.CanUnread), len(f.Content), len(f.Padding))
	for _, part := range [][]byte{f.Content, f.Padding, f.Text} {
		for _, b := range part {
			fmt.Fprintf(row, " %d", b)
		}
	}
}

func boundaries() []fixture {
	var out []fixture
	for flags := range 8 {
		for _, c := range []string{"", "prefix", "\x00\xff"} {
			for _, p := range []string{"", " ", "\t", "\n\xff"} {
				for _, s := range []string{"", "\n", "\n\n", "\r\n", "\nx\n", "x", "x\n", "\x00\xff"} {
					out = append(out, fixture{flags&1 != 0, flags&2 != 0, flags&4 != 0, []byte(c), []byte(p), []byte(s)})
				}
			}
		}
	}
	return out
}

func randomInput(r *rand.Rand) fixture {
	return fixture{r.IntN(2) == 0, r.IntN(2) == 0, r.IntN(2) == 0, randomBytes(r), randomBytes(r), randomBytes(r)}
}
