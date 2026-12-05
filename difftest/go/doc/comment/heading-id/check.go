package main

import (
	"fmt"
	"go/doc/comment"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func compare() error {
	var native, oracle strings.Builder
	var expected []string
	add := func(mode, present int, text, callback string) {
		fmt.Fprintf(&native, "%d\t%d\t%x\t%x\n", mode, present, text, callback)
		fmt.Fprintf(&oracle, "%d %d %d", mode, present, len(text))
		for _, data := range []string{text, callback} {
			for i := 0; i < len(data); i++ {
				fmt.Fprintf(&oracle, " %d", data[i])
			}
		}
		oracle.WriteByte('\n')
		switch mode {
		case 0:
			expected = append(expected, "0,panic")
		case 1:
			if present == 0 {
				expected = append(expected, "0,panic")
			} else {
				heading := comment.Heading{Text: []comment.Text{comment.Plain(text)}}
				expected = append(expected, result(0, heading.DefaultID()))
			}
		case 2:
			expected = append(expected, result(1, callback))
		case 3:
			expected = append(expected, "1,panic")
		}
	}
	fixed := []string{"", " ", " First Topic ", "Two  Spaces", "Δelta", "A/B", "Two\tParts", "Café"}
	for mode := range 4 {
		for present := range 2 {
			for i, text := range fixed {
				add(mode, present, text, fixed[len(fixed)-1-i])
			}
		}
	}
	seeds := []uint64{17, 103, 2027}
	alphabet := []rune("abCD09_ .:/\t\nΔé界\u2003")
	randomText := func(random *rand.Rand) string {
		runes := make([]rune, random.IntN(21))
		for i := range runes {
			runes[i] = alphabet[random.IntN(len(alphabet))]
		}
		return string(runes)
	}
	for _, seed := range seeds {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			add(random.IntN(4), random.IntN(2), randomText(random), randomText(random))
		}
	}

	dir, err := os.MkdirTemp("", "golean-doc-comment-heading-id-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "cases")
	if err := os.WriteFile(path, []byte(native.String()), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_DOC_COMMENT_HEADING_ID", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_DOC_COMMENT_HEADING_ID")
	const fixture = "difftest/go/doc/comment/heading-id/testdata/heading_id_test.go"
	if err := check.TestInPackage("go/doc/comment", "TestGoLeanPrinterHeadingID", fixture); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-doc-comment-heading-id", len(expected), strings.NewReader(oracle.String())) {
		if got != expected[i] {
			return fmt.Errorf("case %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("Printer.headingID: %s (%s/%s) and Lean agree on %d dispatch profiles (PCG seeds %v, stream 0)\n",
		runtime.Version(), runtime.GOOS, runtime.GOARCH, len(expected), seeds)
	return nil
}

func result(calls int, value string) string {
	fields := []string{strconv.Itoa(calls), "ok"}
	for i := 0; i < len(value); i++ {
		fields = append(fields, strconv.Itoa(int(value[i])))
	}
	return strings.Join(fields, ",")
}

func main() {
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}
