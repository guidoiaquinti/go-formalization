package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Subscript  bool
	Value      uint64
	Text, Want string
}

func octets(s string) string {
	fields := make([]string, len(s))
	for i, b := range []byte(s) {
		fields[i] = strconv.Itoa(int(b))
	}
	return strings.Join(fields, ",")
}
func main() {
	rows := []struct {
		fixture
		reject string
	}{
		{fixture{Text: "#x₀₉\u208a", Want: octets("#x\u208a")}, octets("x")},
		{fixture{Text: "\xff₀", Want: octets("�")}, octets("\xff")},
		{fixture{Text: "\xff\xfe₀", Want: octets("\xff\xfe₀")}, octets("��")},
		{fixture{Text: "\xff\xfe\xfd₁₂", Want: octets("\xff\xfe\xfd₁₂")}, octets("���")},
		{fixture{Text: "\xc0\xaf₀₉", Want: octets("��")}, octets("�")},
		{fixture{Subscript: true, Want: octets("₀")}, octets("")},
		{fixture{Subscript: true, Value: 1009, Want: octets("₁₀₀₉")}, octets("₉₀₀₁")},
		{fixture{Subscript: true, Value: math.MaxUint64, Want: octets("₁₈₄₄₆₇₄₄₀₇₃₇₀₉₅₅₁₆₁₅")}, octets("₈₄₄₆₇₄₄₀₇₃₇₀₉₅₅₁₆₁₅")},
	}
	f, err := os.CreateTemp("", "golean-annotation-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	must(enc.Encode(len(rows)))
	var input bytes.Buffer
	for _, r := range rows {
		must(enc.Encode(r.fixture))
		if r.Subscript {
			fmt.Fprintln(&input, 1, r.Value)
		} else {
			fmt.Fprint(&input, 0)
			for _, b := range []byte(r.Text) {
				fmt.Fprint(&input, " ", b)
			}
			fmt.Fprintln(&input)
		}
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_ANNOTATION_TEXT", f.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanAnnotationText", "difftest/go/types/annotation-text/testdata/annotation_test.go"))
	for i, got := range check.LeanRows("godiff-go-types-annotation-text", len(rows), &input) {
		r := rows[i]
		if got != r.Want || got == r.reject {
			log.Fatalf("row %d: Lean %q, want %q, reject %q", i, got, r.Want, r.reject)
		}
	}
	fmt.Printf("%d literal annotation controls rejected %d altered outcomes\n", len(rows), len(rows))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
