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
	Values [12]int
	Want   string
}

func main() {
	cases := []fixture{
		{[12]int{3, 7, 16, 255, 2, 5, 1, 40, 24, 8, -17, 8}, "3,7,16,255|255|16|-1|1|5|1|40|24|48|-8,32|-16"},
		{[12]int{2, 4, 8, 128, 2, 3, 4, 56, 16, 32, 17, 0}, "2,4,8,128|128|8|0|1|3|4|56|16|64|24,80|17"},
		{[12]int{1, 5, 0, 2, 3, 0, 6, 0, 16, 0, 17, 8}, "1,5,0,2|2|0|2|1|0|6|0|16|16|0,0|24"},
	}
	file, err := os.CreateTemp("", "compiler-abi-metadata-review-*")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input bytes.Buffer
	for _, c := range cases {
		for _, v := range c.Values {
			fmt.Fprintf(&input, "%d ", v)
		}
		fmt.Fprintln(&input)
		must(enc.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_ABI_METADATA", file.Name()))
	must(check.TestInPackage("cmd/compile/internal/abi", "TestGoLeanABIMetadata", "difftest/cmd/compile/abi-metadata/testdata/metadata_test.go"))
	must(check.TestInPackage("cmd/compile/internal/abi", "TestGoLeanABIConfigIdentityControl", "difftest/cmd/compile/abi-metadata/review/testdata/identity_test.go"))
	rows := check.LeanRows("godiff-compiler-abi-metadata", len(cases), &input)
	for i, got := range rows {
		if got != cases[i].Want {
			log.Fatalf("row %d: got %q, want %q", i, got, cases[i].Want)
		}
	}
	for _, m := range []struct {
		row, col int
		wrong    string
	}{
		{0, 0, "7,3,16,255"}, {0, 1, "-1"}, {0, 2, "40"}, {0, 3, "0"}, {0, 4, "0"}, {0, 5, "1"},
		{0, 6, "5"}, {0, 7, "24"}, {0, 8, "40"}, {0, 9, "64"}, {0, 10, "32,32"}, {0, 10, "-8,-8"},
		{0, 11, "-24"}, {1, 11, "0"}, {2, 11, "16"},
	} {
		if strings.Split(rows[m.row], "|")[m.col] == m.wrong {
			log.Fatalf("row %d column %d accepted mutant", m.row, m.col)
		}
	}
	fmt.Println("Three literal ABI metadata fixtures reject fifteen incorrect observations. Native controls preserve exact configuration identity.")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
