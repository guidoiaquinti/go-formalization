package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"
	"unicode"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	Tag  string
	Want bool
}

func run() error {
	var wire bytes.Buffer
	var cases []testCase
	record := func(tag string) {
		fmt.Fprint(&wire, 0)
		want := tag != ""
		for _, r := range tag {
			letterOrDigit := unicode.In(r, unicode.L, unicode.Nd)
			classified := 2 * r
			if letterOrDigit {
				classified++
			}
			fmt.Fprint(&wire, " ", classified)
			switch {
			case r == '_', r == '.', letterOrDigit:
			default:
				want = false
			}
		}
		fmt.Fprintln(&wire)
		cases = append(cases, testCase{tag, want})
	}
	for _, tag := range []string{"", ".", "_", "go1.27", "日本語٣", "𐐀", "a²", "á", "a-b", "a b", "a\x00", "\xff", "\uFFFD"} {
		record(tag)
	}
	for b := range 256 {
		record(string([]byte{byte(b)}))
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			b := make([]byte, random.Intn(32))
			random.Read(b)
			switch i % 3 {
			case 0:
				record(string(b))
			case 1:
				record("a_" + string(rune(random.Intn(unicode.MaxRune+1))) + ".9")
			case 2:
				runes := []rune("abcXYZ012._日本٣")
				tag := make([]rune, len(b))
				for j, index := range b {
					tag[j] = runes[int(index)%len(runes)]
				}
				record(string(tag))
			}
		}
	}

	file, err := os.CreateTemp("", "golean-valid-tag-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	encodeErr := gob.NewEncoder(file).Encode(cases)
	closeErr := file.Close()
	if encodeErr != nil {
		return encodeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_VALID_TAG_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/go/build/constraint/is-valid-tag/testdata/tag_test.go"
	if err := check.TestInPackage("go/build/constraint", "TestGoLeanIsValidTag", fixture); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-constraint-is-valid-tag", len(cases), &wire) {
		if got != strconv.FormatBool(cases[i].Want) {
			return fmt.Errorf("tag %q: Lean %q, want %t", cases[i].Tag, got, cases[i].Want)
		}
	}
	fmt.Printf("%d Go and Lean tag validation cases matched\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
