package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Pos, Next, Type, Value, Flags int
	Name, Want                    string
}

func main() {
	inputs := []string{"", "ordinary", "Éclair", "contains space", "a\x00\xff"}
	f, err := os.CreateTemp("", "golean-syntax-name-meta-")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	var want []string
	for flags := range 1 << 16 {
		r := fixture{Pos: flags % 4, Next: (flags / 4) % 4, Type: (flags / 16) % 3, Value: (flags / 48) % 3,
			Flags: flags, Name: inputs[(flags/144)%len(inputs)]}
		var bytes []string
		for i := range len(r.Name) {
			bytes = append(bytes, strconv.Itoa(int(r.Name[i])))
		}
		name := strings.Join(bytes, ",")
		info := fmt.Sprintf("%d:%d:%d", r.Type, r.Value, r.Flags)
		r.Want = fmt.Sprintf("%d:%s:0:0:0/%d/%d:%s:%s/%s/%d:%s:%s", r.Pos, name, r.Pos, r.Pos, name, info, info, r.Next, name, info)
		must(enc.Encode(r))
		fmt.Fprint(&input, r.Pos, " ", r.Next, " ", r.Type, " ", r.Value, " ", r.Flags)
		for _, b := range bytes {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
		want = append(want, r.Want)
	}
	must(f.Close())
	for i, got := range check.LeanRows("godiff-compiler-syntax-name-meta", len(want), strings.NewReader(input.String())) {
		if got != want[i] {
			log.Fatalf("row %d gave %q, want %q", i, got, want[i])
		}
	}
	must(os.Setenv("GOLEAN_COMPILER_SYNTAX_NAME_META", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/syntax", "TestGoLeanSyntaxNameMetadata", "difftest/cmd/compile/internal/syntax/name-meta/testdata/meta_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
