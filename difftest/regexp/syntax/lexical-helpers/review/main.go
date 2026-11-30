package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Rune      rune
	Raw, Want string
}

func main() {
	rows := []fixture{
		{'_', "", "false|-1|false|ok|65533:|0::false|0:0::false"},
		{'F', "1_", "true|15|true|ok|49:95|1:95:true|0:0::false"},
		{'f', "01", "true|15|true|ok|48:49|0::false|0:0::false"},
		{'g', "�x", "true|-1|false|ok|65533:120|0::false|0:0::false"},
		{'é', "a\xffx", "false|-1|false|error:255,120|97:255,120|0::false|0:0::false"},
		{'9', "\xffx", "true|9|false|error:255,120|error:255,120|0::false|0:0::false"},
		{'A', "{2,}", "true|10|false|ok|123:50,44,125|0::false|2:-1::true"},
		{'Z', "{2", "true|-1|false|ok|123:50|0::false|2:0::false"},
		{'0', "1000000000z", "true|0|true|ok|49:48,48,48,48,48,48,48,48,48,122|-1:122:true|0:0::false"},
	}
	f, err := os.CreateTemp("", "golean-lexical-review-")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, r := range rows {
		must(enc.Encode(r))
		fmt.Fprint(&input, r.Rune)
		for i := range len(r.Raw) {
			fmt.Fprint(&input, " ", r.Raw[i])
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	wrong := [7]string{"true", "-1", "false", "ok", "65533:", "0::false", "0:0::false"}
	var rejected [7]int
	for i, got := range check.LeanRows("godiff-regexp-lexical-helpers", len(rows), &input) {
		if got != rows[i].Want {
			log.Fatalf("row %d: Lean %q, expected %q", i, got, rows[i].Want)
		}
		for j, field := range strings.Split(got, "|") {
			if field != wrong[j] {
				rejected[j]++
			}
		}
	}
	if want := [7]int{2, 5, 3, 2, 8, 2, 2}; rejected != want {
		log.Fatalf("mutation counts %v, expected %v", rejected, want)
	}
	must(os.Setenv("GOLEAN_REGEXP_LEXICAL_HELPERS_ROWS", f.Name()))
	must(check.TestInPackage("regexp/syntax", "TestGoLeanLexicalHelpers", "difftest/regexp/syntax/lexical-helpers/testdata/helpers_test.go"))
	fmt.Printf("regexp lexical review: %d Go/Lean rows, mutation rejections %v\n", len(rows), rejected)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
