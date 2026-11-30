package main

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"encoding/json/jsontext"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Source, Prefix, Indent, Want string
	Valid                        bool
}

func run() error {
	var wire bytes.Buffer
	var want []string
	var fixtures []fixture
	add := func(source, prefix, indent, output string, valid bool) {
		p, d := prefix, indent
		if strings.Trim(prefix+indent, " \t") != "" {
			p, d = strings.Repeat(" ", len(p)), strings.Repeat(" ", len(d))
		}
		body, err := jsontext.AppendFormat(nil, []byte(source),
			json.ReportErrorsWithLegacySemantics(true), jsontext.AllowDuplicateNames(true),
			jsontext.AllowInvalidUTF8(true), jsontext.PreserveRawStrings(true),
			jsontext.Multiline(true), jsontext.WithIndentPrefix(p), jsontext.WithIndent(d))
		if (err == nil) != valid {
			log.Fatalf("source %q: formatter error %v, valid %t", source, err, valid)
		}
		status, flag := "error", 0
		if valid {
			status, flag = "ok", 1
		}
		fmt.Fprint(&wire, flag, " ", len(source), " ", len(prefix), " ", len(indent))
		for _, b := range []byte(source + prefix + indent + string(body)) {
			fmt.Fprint(&wire, " ", b)
		}
		fmt.Fprintln(&wire)
		expected := "P\n " + output
		fields := make([]string, len(expected))
		for i, b := range []byte(expected) {
			fields[i] = strconv.Itoa(int(b))
		}
		want = append(want, status+" "+strings.Join(fields, ","))
		fixtures = append(fixtures, fixture{source, prefix, indent, expected, valid})
	}
	add("[1]\n ", ">", "-", "[\n>-1\n>]\n>", true)
	add("null\n    ", ">", "ab", "null\n>aba", true)
	add(" [1,] ", ">", "ab", "", false)
	add(" []\r\n\t", " ", "\t", "[]\r\n\t", true)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 20_000 {
			v := strconv.FormatInt(int64(rng.Uint64()), 10)
			p := []string{"", " ", ">", "é"}[rng.Intn(4)]
			d := []string{" ", "\t", "--", "\n!"}[rng.Intn(4)]
			trail := []string{"", " ", "\r\n\t"}[rng.Intn(3)]
			switch rng.Intn(4) {
			case 0:
				add(" ["+v+"]"+trail, p, d, "[\n"+p+d+v+"\n"+p+"]"+trail, true)
			case 1:
				add(" "+v+trail, p, d, v+trail, true)
			case 2:
				add(" ["+v+",]"+trail, p, d, "", false)
			case 3:
				add(" [["+v+"]]"+trail, p, d,
					"[\n"+p+d+"[\n"+p+d+d+v+"\n"+p+d+"]\n"+p+"]"+trail, true)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-json-append-indent", len(want), &wire) {
		if got != want[i] {
			return fmt.Errorf("fixture %d (%+v): Lean %q, want %q", i, fixtures[i], got, want[i])
		}
	}
	file, err := os.CreateTemp("", "golean-append-indent-")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	encodeErr := gob.NewEncoder(file).Encode(fixtures)
	if err := file.Close(); err != nil {
		return err
	}
	if encodeErr != nil {
		return encodeErr
	}
	if err := os.Setenv("GOLEAN_APPEND_INDENT", file.Name()); err != nil {
		return err
	}
	if err := check.TestInPackage("encoding/json", "TestGoLeanAppendIndent",
		"difftest/encoding/json/append-indent/testdata/indent_test.go"); err != nil {
		return err
	}
	fmt.Printf("%d appendIndent cases passed\n", len(want))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
