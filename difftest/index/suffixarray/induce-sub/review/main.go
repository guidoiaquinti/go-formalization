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
		{[]byte{2, 1, 2, 1, 2}, []int{0, 3, 0, 0, 0}, []int{0, 0, 4, 2, 0}, []int{0, 0, 0, 3, 1},
			[]int{0, 0, 2}, []int{0, 2, 5}, []int{0, 2, 3}},
		{[]byte{2, 1, 1, 2, 1, 2}, []int{0, 0, 4, 0, 0, 0}, []int{0, 0, 0, 5, 3, 0}, []int{0, 0, 0, 0, 1, 4},
			[]int{0, 0, 3}, []int{0, 3, 6}, []int{0, 3, 3}},
		{[]byte{3, 1, 2, 1, 3, 2, 3}, []int{0, 3, 0, 5, 0, 0, 0}, []int{0, 0, 2, 0, 6, 4, 0}, []int{0, 0, 0, 0, 1, 3, 5},
			[]int{0, 0, 3, 5}, []int{0, 1, 3, 7}, []int{0, 2, 2, 3}},
	}
	f, err := os.CreateTemp("", "induce-sub-review-*")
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
	must(os.Setenv("GOLEAN_SUFFIX_INDUCE_SUB", f.Name()))
	must(check.TestInPackage("index/suffixarray", "TestGoLeanInduceSub", "difftest/index/suffixarray/induce-sub/testdata/induce_test.go"))
	rows := check.LeanRows("godiff-suffixarray-induce-sub", len(wants), strings.NewReader(input.String()))
	for i, got := range rows {
		if got != wants[i] {
			log.Fatalf("row %d got %q want %q", i, got, wants[i])
		}
	}
	for _, m := range []struct {
		row, column, field int
		wrong              string
	}{
		{0, 0, 0, "0:0,2:-4,3:-2,4:0,5:95,6:96"},
		{1, 1, 2, "0:-1,1:90,256:91,257:92"},
		{2, 2, 0, "0:0,1:3,2:4,3:2,4:0,5:95,6:96"},
		{3, 5, 0, "0:0,3:1,4:4,5:0,6:95,7:96"},
		{6, 3, 1, "0:0,2:2,3:4,4:93,5:94"},
		{7, 6, 1, "0:0,1:2,2:4,3:7,4:93,5:94"},
		{8, 7, 0, "0:0,4:5,5:3,6:1,7:95,8:96"},
		{8, 4, 2, "0:0,1:2,3:3,4:0,256:92,257:92"},
	} {
		if strings.Split(strings.Split(rows[m.row], "|")[m.column], "/")[m.field] == m.wrong {
			log.Fatalf("row %d variant %d accepted incorrect component", m.row, m.column)
		}
	}
	fmt.Println("Nine pinned Go and Lean substring induction fixtures reject eight incorrect state observations")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
