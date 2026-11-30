package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Present, Mask, Index, Key, Stop int
	Want                            string
}

func (c fixture) expected() string {
	if c.Present == 0 {
		return "panic|panic|panic|panic|panic"
	}
	names := []string{"M", "Z", "a", "a", "a"}
	var ids []string
	var body strings.Builder
	found := "nil"
	for i, name := range names {
		if c.Mask&(1<<i) != 0 {
			id := strconv.Itoa(i + 1)
			ids = append(ids, id)
			fmt.Fprintf(&body, "\tmethod (T) %s()\n", name)
			if c.Key == i {
				found = id
			}
		}
	}
	indexed := "panic"
	if c.Index >= 0 && c.Index < len(ids) {
		indexed = ids[c.Index]
	}
	text := "MethodSet {}"
	if len(ids) > 0 {
		text = "MethodSet {\n" + body.String() + "}\n"
	}
	codes := make([]string, 0, len(text))
	for _, ch := range text {
		codes = append(codes, strconv.Itoa(int(ch)))
	}
	return fmt.Sprintf("%d|%s|%s|%s|%s", len(ids), indexed, found,
		strings.Join(ids[:min(len(ids), c.Stop+1)], ","), strings.Join(codes, ","))
}

func main() {
	f, err := os.CreateTemp("", "golean-methodset-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	var input bytes.Buffer
	var wants []string
	add := func(c fixture) {
		c.Want = c.expected()
		wants = append(wants, c.Want)
		must(enc.Encode(c))
		fmt.Fprintln(&input, c.Present, c.Mask, c.Index, c.Key, c.Stop)
	}
	add(fixture{})
	for mask := range 32 {
		for index := -1; index <= 5; index++ {
			for key := range 7 {
				for stop := range 6 {
					add(fixture{Present: 1, Mask: mask, Index: index, Key: key, Stop: stop})
				}
			}
		}
	}
	must(writer.Flush())
	must(f.Close())
	for i, got := range check.LeanRows("godiff-go-types-methodset-views", len(wants), &input) {
		if got != wants[i] {
			log.Fatalf("row %d: Lean %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("%d exhaustive Lean method-set cases\n", len(wants))
	must(os.Setenv("GOLEAN_METHODSET_VIEWS", f.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanMethodSetViews", "difftest/go/types/methodset-views/testdata/methodset_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
