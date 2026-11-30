package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Pos, Next, Type, Value, Flags int
	Name, Want                    string
}

func main() {
	cases := []fixture{
		{0, 1, 0, 0, 0, "", "0::0:0:0/0/0::0:0:0/0:0:0/1::0:0:0"},
		{1, 2, 2, 1, 65535, "a\x00\xff", "1:97,0,255:0:0:0/1/1:97,0,255:2:1:65535/2:1:65535/2:97,0,255:2:1:65535"},
		{2, 1, 1, 2, 32768, "É", "2:195,137:0:0:0/2/2:195,137:1:2:32768/1:2:32768/1:195,137:1:2:32768"},
		{3, 0, 0, 2, 1, "a b", "3:97,32,98:0:0:0/3/3:97,32,98:0:2:1/0:2:1/0:97,32,98:0:2:1"},
	}
	file, err := os.CreateTemp("", "syntax-name-meta-review-*")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input strings.Builder
	for _, c := range cases {
		must(enc.Encode(c))
		fmt.Fprintf(&input, "%d %d %d %d %d", c.Pos, c.Next, c.Type, c.Value, c.Flags)
		for _, b := range []byte(c.Name) {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_COMPILER_SYNTAX_NAME_META", file.Name()))
	must(check.TestInPackage("cmd/compile/internal/syntax", "TestGoLeanSyntaxNameMetadata",
		"difftest/cmd/compile/internal/syntax/name-meta/testdata/meta_test.go"))
	rows := check.LeanRows("godiff-compiler-syntax-name-meta", len(cases), strings.NewReader(input.String()))
	for i, got := range rows {
		if got != cases[i].Want {
			log.Fatalf("fixture %d: got %q want %q", i, got, cases[i].Want)
		}
	}
	for _, m := range []struct {
		row, column int
		wrong       string
	}{
		{1, 0, "1:97:0:0:0"}, {1, 0, "1:97,0,255:2:1:65535"}, {2, 1, "1"},
		{1, 2, "1:97,0,255:1:2:65535"}, {2, 3, "1:2:0"}, {1, 4, "1:97,0,255:2:1:65535"},
		{3, 4, "0:97,32,98:0:0:0"},
	} {
		if strings.Split(rows[m.row], "/")[m.column] == m.wrong {
			log.Fatalf("fixture %d accepted incorrect metadata in column %d", m.row, m.column)
		}
	}
	fmt.Println("Four pinned Go and Lean syntax Name fixtures reject seven incorrect observations")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
