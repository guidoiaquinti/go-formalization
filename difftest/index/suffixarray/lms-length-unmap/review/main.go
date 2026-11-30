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
	Text                []byte
	Starts, Permutation []int
	Want                string
}

type observation struct {
	fixture
	// The three nonterminal lengths are byte32, byte64, and either wide profile.
	lengths [3]int64
	mapped  []int64
}

func main() {
	rows := []observation{
		{fixture: fixture{}},
		{fixture: fixture{Text: []byte{2, 1, 3}, Starts: []int{1}, Permutation: []int{0}}, mapped: []int64{1}},
		{fixture: fixture{Text: []byte{2, 1, 3, 1, 3}, Starts: []int{1, 3}, Permutation: []int{1, 0}}, lengths: [3]int64{-132099, -132099, 3}, mapped: []int64{3, 1}},
		{fixture: fixture{Text: []byte{9, 1, 3, 3, 3, 3, 1, 7}, Starts: []int{1, 6}, Permutation: []int{1, 0}}, lengths: [3]int64{6, -2216270496771, 6}, mapped: []int64{6, 1}},
	}
	f, err := os.CreateTemp("", "golean-lms-length-review-")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	var rejected [8]int
	for i := range rows {
		r := &rows[i]
		n := len(r.Text)
		seed := make([]int64, n+2)
		for j := range n {
			seed[j] = -7
		}
		seed[n], seed[n+1] = 91, 92
		unmapped := append([]int64(nil), seed...)
		for j, index := range r.Permutation {
			unmapped[j] = int64(index)
		}
		mapped := append([]int64(nil), seed...)
		copy(mapped, r.mapped)
		for j, pos := range r.Starts {
			mapped[n-len(r.Starts)+j] = int64(pos)
		}
		var want []string
		for profile, variant := range []int{0, 1, 2, 2} {
			length := append([]int64(nil), seed...)
			switch len(r.Starts) {
			case 1:
				length[r.Starts[0]/2] = 0
			case 2:
				length[r.Starts[0]/2] = r.lengths[variant]
				length[r.Starts[1]/2] = 0
			}
			if words(length) != words(seed) {
				rejected[profile*2]++
			}
			if words(mapped) != words(unmapped) {
				rejected[profile*2+1]++
			}
			want = append(want, words(length)+"/"+words(mapped))
		}
		r.Want = strings.Join(want, "|")
		must(enc.Encode(r.fixture))
		fmt.Fprint(&input, n)
		for _, symbol := range r.Text {
			fmt.Fprint(&input, " ", symbol)
		}
		for _, index := range r.Permutation {
			fmt.Fprint(&input, " ", index)
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	if want := [8]int{3, 3, 3, 3, 3, 3, 3, 3}; rejected != want {
		log.Fatalf("mutation counts %v, expected %v", rejected, want)
	}
	for i, got := range check.LeanRows("godiff-suffixarray-lms-length-unmap", len(rows), &input) {
		if got != rows[i].Want {
			log.Fatalf("row %d: got %q, expected %q", i, got, rows[i].Want)
		}
	}
	must(os.Setenv("GOLEAN_SUFFIX_LMS_LENGTH_UNMAP", f.Name()))
	must(check.TestInPackage("index/suffixarray", "TestGoLeanLmsLengthUnmap", "difftest/index/suffixarray/lms-length-unmap/testdata/lms_test.go"))
	fmt.Printf("suffix LMS lengths and inverse mapping review: %d rows, mutant rejections %v\n", len(rows), rejected)
}

func words(values []int64) string {
	out := make([]string, len(values))
	for i, value := range values {
		out[i] = strconv.FormatInt(value, 10)
	}
	return strings.Join(out, ",")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
