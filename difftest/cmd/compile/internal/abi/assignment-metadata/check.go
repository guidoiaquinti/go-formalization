package main

import (
	"bufio"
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
	In, Out []int32
	Meta    [11]int
	Want    string
}

func oracle(c fixture) string {
	header := func(offsets []int32, capacity, nilFlag int) string {
		str := make([]string, len(offsets))
		for i, offset := range offsets {
			str[i] = strconv.FormatInt(int64(offset), 10)
		}
		return fmt.Sprintf("%t:%d:%s", nilFlag != 0, capacity, strings.Join(str, ","))
	}
	at := func(offsets []int32, i int) string {
		if len(offsets) == 0 {
			return "-"
		}
		return strconv.FormatInt(int64(offsets[i]), 10)
	}
	v := c.Meta
	labels := make([]string, 256)
	for i := range labels {
		labels[i] = fmt.Sprintf("<?>%d", i)
	}
	for i := range v[8] {
		labels[i] = fmt.Sprintf("I%d", i)
	}
	for i := range v[9] {
		labels[v[8]+i] = fmt.Sprintf("F%d", i)
	}
	return strings.Join([]string{header(c.In, v[1], v[2]), header(c.Out, v[3], v[4]),
		at(c.In, v[5]), at(c.Out, v[6]), strconv.Itoa(v[7]), labels[v[10]]}, "|")
}

func main() {
	file, err := os.CreateTemp("", "golean-abi-assignment-metadata-*")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	writer := bufio.NewWriter(file)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for i := range rows {
			c := &rows[i]
			c.Want = oracle(*c)
			for _, v := range c.Meta {
				fmt.Fprint(&input, v, " ")
			}
			for _, group := range [][]int32{c.In, c.Out} {
				for _, value := range group {
					fmt.Fprint(&input, value, " ")
				}
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-compiler-abi-assignment-metadata", len(rows), &input) {
			if got != rows[i].Want {
				log.Fatalf("%s row %d: Lean %q oracle %q", label, i, got, rows[i].Want)
			}
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d Lean rows matched independent oracle\n", label, len(rows))
	}
	var fixed []fixture
	for _, shape := range []struct {
		values            []int32
		capacity, nilFlag int
	}{
		{nil, 0, 1}, {nil, 0, 0}, {nil, 3, 0}, {[]int32{4}, 1, 0}, {[]int32{6, 10}, 4, 0},
	} {
		for _, out := range []struct {
			values            []int32
			capacity, nilFlag int
		}{
			{nil, 0, 1}, {nil, 0, 0}, {nil, 2, 0}, {[]int32{8}, 1, 0}, {[]int32{12, 16}, 4, 0},
		} {
			for _, reg := range []int{0, 2, 3, 6, 7, 255} {
				for _, off := range []int{0, 1, 64, 1<<31 - 1} {
					fixed = append(fixed, fixture{shape.values, out.values,
						[11]int{len(shape.values), shape.capacity, shape.nilFlag, out.capacity, out.nilFlag,
							max(0, len(shape.values)-1), 0, off, 3, 4, reg}, ""})
				}
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				randomList := func() ([]int32, int, int) {
					n := rng.Intn(9)
					if n == 0 && rng.Intn(3) == 0 {
						return nil, 0, 1
					}
					values := make([]int32, n)
					for j := range values {
						values[j] = rng.Int31()
					}
					return values, n + rng.Intn(5), 0
				}
				in, inCap, inNil := randomList()
				out, outCap, outNil := randomList()
				rows[i] = fixture{in, out, [11]int{len(in), inCap, inNil, outCap, outNil, rng.Intn(max(1, len(in))),
					rng.Intn(max(1, len(out))), int(rng.Int31()), rng.Intn(33), rng.Intn(33), rng.Intn(256)}, ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_ABI_ASSIGNMENT_METADATA", file.Name()))
	must(check.TestInPackage("cmd/compile/internal/abi", "TestGoLeanABIAssignmentMetadata", "difftest/cmd/compile/internal/abi/assignment-metadata/testdata/assignment_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
