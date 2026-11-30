package main

import (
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
	Tags []int
	Want string
}

func main() {
	cases := []fixture{
		{[]int{0}, "0|nil|false|false"},
		{[]int{20, 20, 0, 33}, "1033|1:1|true|false"},
		{[]int{20, 28}, "panic|1:1|panic|panic"},
		{[]int{25}, "1|nil|false|false"},
		{[]int{26}, "1|2:|false|false"},
		{[]int{27, 0, 33}, "1|4:0,1033|false|false"},
		{[]int{31}, "1031|panic|false|false"},
		{[]int{22, 29, 0}, "1|1:1|panic|true"},
		{[]int{22, 33, 29}, "1|1:1|true|true"},
		{[]int{23, 16, 33}, "1|1:1|true|true"},
		{[]int{21, 1, 0}, "1|1:1|false|false"},
		{[]int{21, 1, 32}, "1|1:1|false|true"},
		{[]int{24, 32, 30}, "1|1:1|false|true"},
		{[]int{24, 16, 30}, "1|1:1|false|panic"},
		{[]int{24, 16, 1}, "1|1:1|false|true"},
	}

	file, err := os.CreateTemp("", "golean-syntax-expr-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	encoder := gob.NewEncoder(file)
	var input bytes.Buffer
	for _, c := range cases {
		for _, tag := range c.Tags {
			fmt.Fprint(&input, tag, " ")
		}
		fmt.Fprintln(&input)
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_SYNTAX_EXPR_SHAPE", file.Name()))
	must(check.TestInPackage("cmd/compile/internal/syntax", "TestGoLeanSyntaxExprShape",
		"difftest/cmd/compile/internal/syntax/expr-shape/testdata/shape_test.go"))

	var rejected [5]int
	for i, row := range check.LeanRows("godiff-compiler-syntax-expr-shape", len(cases), &input) {
		c := cases[i]
		if row != c.Want {
			log.Fatalf("row %d, tags %v: Lean %q, want %q", i, c.Tags, row, c.Want)
		}
		fields := strings.Split(row, "|")
		if c.Tags[0] == 20 && len(c.Tags) > 1 {
			oneLayer := "2"
			if c.Tags[1] >= 28 {
				oneLayer = strconv.Itoa(1000 + c.Tags[1])
			}
			if fields[0] != oneLayer {
				rejected[0]++
			}
		}
		if c.Tags[0] == 26 || c.Tags[0] == 27 {
			_, elements, _ := strings.Cut(fields[1], ":")
			count := 0
			if elements != "" {
				count = strings.Count(elements, ",") + 1
			}
			if clipped := fmt.Sprintf("%d:%s", count, elements); clipped != fields[1] {
				rejected[1]++
			}
		}
		if c.Tags[0] == 22 && fields[2] != "true" {
			rejected[2]++
		}
		if c.Tags[0] == 21 && fields[3] != "true" {
			rejected[3]++
		}
		if c.Tags[0] == 24 && c.Tags[2] == 30 && fields[3] != "panic" {
			rejected[4]++
		}
	}
	if want := [5]int{2, 2, 1, 1, 1}; rejected != want {
		log.Fatalf("mutation disagreements %v, want %v", rejected, want)
	}
	fmt.Printf("%d independent syntax expression fixtures agree with pinned Go and Lean; mutation disagreements %v.\n", len(cases), rejected)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
