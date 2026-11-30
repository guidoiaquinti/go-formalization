package main

import (
	"encoding/gob"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Text    []byte
	Failure int
	Want    string
}

func main() {
	type literal struct {
		fixture
		order []int
	}
	const n = 8247
	text := make([]byte, n)
	order := make([]int, n)
	body := make([]byte, 0, 16365)
	for i := range order {
		v := n - 1 - i
		order[i] = v
		switch {
		case v >= 128:
			body = append(body, byte(v%128+128), byte(v/128))
		case v > 0:
			body = append(body, byte(v))
		}
	}
	// First chunk ends after offset one. The second header keeps the two
	// higher bytes of the earlier three-byte header after writing size 11.
	head := "ee800100000000000000"
	data := strings.Repeat("00", n)
	first := "eeff0100000000000000" + hex.EncodeToString(body)
	second := "16ff010000000000000000"
	cases := []literal{
		{fixture{nil, 0, "false/00000000000000000000/"}, nil},
		{fixture{nil, 2, "true/00000000000000000000/"}, nil},
		{fixture{[]byte{255}, 0, "false/02000000000000000000/ff/1600000000000000000000"}, []int{0}},
		{fixture{[]byte("banana"), 1, "true/0c000000000000000000"}, []int{5, 3, 1, 0, 4, 2}},
		{fixture{[]byte("banana"), 3, "true/0c000000000000000000/62616e616e61/20000000000000000000050301000402"}, []int{5, 3, 1, 0, 4, 2}},
		{fixture{text, 0, strings.Join([]string{"false", head, data, first, second}, "/")}, order},
		{fixture{text, 3, strings.Join([]string{"true", head, data, first}, "/")}, order},
		{fixture{text, 4, strings.Join([]string{"true", head, data, first, second}, "/")}, order},
	}
	f, err := os.CreateTemp("", "suffix-write-review-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		must(enc.Encode(c.fixture))
		fmt.Fprint(&input, c.Failure, " ", len(c.Text))
		for _, b := range c.Text {
			fmt.Fprint(&input, " ", b)
		}
		for _, offset := range c.order {
			fmt.Fprint(&input, " ", offset)
		}
		input.WriteByte('\n')
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_SUFFIX_INDEX_WRITE", f.Name()))
	must(check.TestInPackage("index/suffixarray", "TestGoLeanIndexWrite", "difftest/index/suffixarray/index-write/testdata/write_test.go"))
	rows := check.LeanRows("godiff-suffixarray-index-write", len(cases), strings.NewReader(input.String()))
	for i, got := range rows {
		if got != cases[i].Want {
			log.Fatalf("row %d has different write trace", i)
		}
	}
	for _, m := range []struct {
		row, field int
		wrong      string
	}{
		{0, 1, "00"}, {1, 0, "false"}, {2, 3, "0b00000000000000000000"},
		{3, 0, "false"}, {4, 3, "20000000000000000000000102030405"},
		{5, 3, first + "00"}, {5, 4, "1600000000000000000000"}, {6, 0, "false"}, {7, 0, "false"},
	} {
		if strings.Split(rows[m.row], "/")[m.field] == m.wrong {
			log.Fatalf("row %d field %d accepted incorrect observation", m.row, m.field)
		}
	}
	fmt.Println("Eight pinned Go and Lean writer traces reject nine incorrect observations")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
