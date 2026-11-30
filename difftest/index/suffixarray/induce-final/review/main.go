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
	Text        []byte
	Mode, Size  int
	Left, Right []int
	Want        string
}

type literal struct {
	Text                 []byte
	Left, Right, Final   []int
	Lower, Upper, Counts []int
}

func runs(cells []int) string {
	var repr []string
	for i, v := range cells {
		if i == 0 || cells[i-1] != v {
			repr = append(repr, fmt.Sprintf("%d:%d", i, v))
		}
	}
	return strings.Join(repr, ",")
}

func padded(values []int, size, defaultValue int, spare ...int) []int {
	out := append(make([]int, 0, size+len(spare)), values...)
	for len(out) < size {
		out = append(out, defaultValue)
	}
	return append(out, spare...)
}

func expected(c literal, mode, bins int, right bool) string {
	result, bucket := c.Right, c.Lower
	if right {
		result, bucket = c.Final, c.Upper
	}
	freq := ""
	if mode != 0 {
		freq = runs(padded(c.Counts, bins, 0, 91, 92))
	}
	return fmt.Sprintf("%s/%s/%s", runs(padded(result, len(c.Text), 0, 95, 96)),
		runs(padded(bucket, bins, len(c.Text), 93, 94)), freq)
}

func main() {
	cases := []literal{
		{[]byte{0, 1}, []int{0, 0}, []int{0, -1}, []int{0, 1}, []int{0, 1}, []int{1, 2}, []int{1, 1}},
		{[]byte{1, 0}, []int{0, 0}, []int{1, 0}, []int{1, 0}, []int{1, 1}, []int{1, 2}, []int{1, 1}},
		{[]byte{1, 0, 1, 0}, []int{0, 1, 0, 0}, []int{3, 1, -2, 0}, []int{3, 1, 2, 0}, []int{1, 2}, []int{2, 4}, []int{2, 2}},
		{[]byte{0, 1, 2}, []int{0, 0, 0}, []int{0, 0, -2}, []int{0, 1, 2}, []int{0, 1, 2}, []int{1, 1, 3}, []int{1, 1, 1}},
	}
	f, err := os.CreateTemp("", "induce-final-review-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	var wants []string
	for _, c := range cases {
		for mode := range 3 {
			size := len(c.Counts)
			bL, bS := expected(c, mode, 256, false), expected(c, mode, 256, true)
			iL, iS := expected(c, mode, size, false), expected(c, mode, size, true)
			want := strings.Join([]string{bL, bL, iL, iL, bS, bS, iS, iS}, "|")
			wants = append(wants, want)
			must(enc.Encode(fixture{c.Text, mode, size, c.Left, c.Right, want}))
			fmt.Fprint(&input, mode, " ", size, " ", len(c.Text))
			for _, b := range c.Text {
				fmt.Fprint(&input, " ", b)
			}
			for _, state := range [][]int{c.Left, c.Right} {
				for _, v := range state {
					fmt.Fprint(&input, " ", v)
				}
			}
			input.WriteByte('\n')
		}
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_SUFFIX_INDUCE_FINAL", f.Name()))
	must(check.TestInPackage("index/suffixarray", "TestGoLeanInduceFinal", "difftest/index/suffixarray/induce-final/testdata/induce_test.go"))
	rows := check.LeanRows("godiff-suffixarray-induce-final", len(wants), strings.NewReader(input.String()))
	for i, got := range rows {
		if got != wants[i] {
			log.Fatalf("row %d got %q want %q", i, got, wants[i])
		}
	}
	for _, m := range []struct {
		row, column, field int
		wrong              string
	}{
		{0, 0, 0, "0:0,1:1,2:95,3:96"},
		{1, 1, 2, "0:-1,1:90,256:91,257:92"},
		{3, 2, 1, "0:0,1:1,2:93,3:94"},
		{8, 3, 0, "0:3,1:0,2:-2,3:0,4:95,5:96"},
		{8, 4, 0, "0:3,1:1,2:-2,3:0,4:95,5:96"},
		{9, 5, 1, "0:1,1:2,2:3,256:93,257:94"},
		{10, 6, 1, "0:0,1:1,2:3,3:93,4:94"},
		{11, 7, 2, "0:1,3:92,4:92"},
	} {
		if strings.Split(strings.Split(rows[m.row], "|")[m.column], "/")[m.field] == m.wrong {
			log.Fatalf("row %d variant %d accepted incorrect component", m.row, m.column)
		}
	}
	fmt.Println("Twelve pinned Go and Lean induction fixtures reject eight incorrect state observations")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
