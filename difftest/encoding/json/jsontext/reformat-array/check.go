package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mode, Depth, Size, Issue, Index int
	Input, Output                   string
}

func run() error {
	var rows []fixture
	var input bytes.Buffer
	add := func(mode, depth int, src, output string, size, issue, index int) {
		rows = append(rows, fixture{mode, depth, size, issue, index, src, "#" + output})
		fmt.Fprint(&input, mode, " ", depth)
		for _, b := range []byte(src) {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
	}
	pad := func(mode, n int) string {
		if mode%2 == 0 || n == 0 {
			return ""
		}
		return "\n" + strings.Repeat("\t", n-1)
	}
	comma := func(mode int) string {
		if mode >= 2 {
			return ", "
		}
		return ","
	}
	for mode := range 4 {
		add(mode, 1, "[] suffix", "[]", 2, 0, -1)
		add(mode, 1, "[ \r\n", "[", 4, 1, -1)
		add(mode, 1, "[0 x", "["+pad(mode, 2)+"0", 3, 2, -1)
		add(mode, 1, "[0, ", "["+pad(mode, 2)+"0"+comma(mode)+pad(mode, 2), 4, 1, -1)
		add(mode, 1, "[0,]", "["+pad(mode, 2)+"0"+comma(mode)+pad(mode, 2), 3, 2, 1)
		add(mode, 1, "[nul", "["+pad(mode, 2), 4, 1, 0)
		add(mode, 10000, "[]", "[]", 2, 0, -1)
		add(mode, 10001, "[]", "", 0, 3, -1)
		add(mode, 1, "", "", 0, 4, -1)
		add(mode, 1, "{}", "", 0, 4, -1)
	}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 20_000 {
			mode, depth := rng.Intn(4), rng.Intn(4)+1
			elems := make([]string, rng.Intn(7))
			for i := range elems {
				if rng.Intn(2) == 0 {
					elems[i] = strconv.Itoa(rng.Intn(10000))
				} else {
					elems[i] = []string{"true", "false", "null", `"x"`}[rng.Intn(4)]
				}
			}
			src := "[ " + strings.Join(elems, " , \t") + " ]"
			out := "[]"
			if len(elems) != 0 {
				out = "[" + pad(mode, depth+1) + strings.Join(elems, comma(mode)+pad(mode, depth+1)) +
					pad(mode, depth) + "]"
			}
			add(mode, depth, src+"!", out, len(src), 0, -1)
		}
	}
	for i, got := range check.LeanRows("godiff-jsontext-reformat-array", len(rows), &input) {
		r := rows[i]
		octets := make([]string, len(r.Output))
		for j, b := range []byte(r.Output) {
			octets[j] = strconv.Itoa(int(b))
		}
		if want := fmt.Sprintf("%d %d %d|%s", r.Size, r.Issue, r.Index, strings.Join(octets, ",")); want != got {
			return fmt.Errorf("row %d %+v: Lean %q, want %q", i, r, got, want)
		}
	}
	f, err := os.CreateTemp("", "golean-reformat-array-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = gob.NewEncoder(f).Encode(rows)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_REFORMAT_ARRAY", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/jsontext", "TestGoLeanReformatArray",
		"difftest/encoding/json/jsontext/reformat-array/testdata/reformat_test.go")
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
