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
	Format, A, AL, AC, B, BL, BC, Size, I, J int
	Pass                                     []byte
	Want                                     string
}

func main() {
	f, err := os.CreateTemp("", "golean-compiler-logopt-")
	must(err)
	defer os.Remove(f.Name())
	out := bufio.NewWriter(f)
	enc := gob.NewEncoder(out)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for i := range rows {
			c := &rows[i]
			c.Want = oracle(*c)
			fmt.Fprint(&input, c.Format, " ", c.A, " ", c.AL, " ", c.AC, " ", c.B, " ", c.BL, " ", c.BC, " ", c.Size, " ", c.I, " ", c.J)
			for _, b := range c.Pass {
				fmt.Fprint(&input, " ", b)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-compiler-logopt-metadata", len(rows), &input) {
			c := rows[i]
			if got != c.Want {
				log.Fatalf("%s row %d %+v got %q want %q", label, i, c, got, c.Want)
			}
			must(enc.Encode(c))
		}
		fmt.Printf("%s: %d metadata rows\n", label, len(rows))
	}
	var fixed []fixture
	for format := range 256 {
		for _, pos := range [][4]int{{0, 0, 0, 0}, {9, 255, 9, 256}, {1048573, 255, 1048574, 9}, {1048574, 255, 1048575, 22}} {
			for _, n := range []int{0, 1, 2, 4} {
				fixed = append(fixed, fixture{format, format % 2, pos[0], pos[1], (format / 2) % 2, pos[2], pos[3], n, 0, max(0, n-1), []byte{32, 0, 255, 9, 32}, ""})
			}
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				n := r.Intn(9)
				raw := make([]byte, r.Intn(19))
				_, err := r.Read(raw)
				must(err)
				rows[i] = fixture{r.Intn(256), r.Intn(2), r.Intn(1 << 21), r.Intn(512), r.Intn(2), r.Intn(1 << 21), r.Intn(512), n, r.Intn(max(n, 1)), r.Intn(max(n, 1)), raw, ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(out.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_COMPILER_LOGOPT_ROWS", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/logopt", "TestGoLeanLogoptMetadata", "difftest/cmd/compile/logopt-metadata/testdata/metadata_test.go"))
}

func oracle(c fixture) string {
	format := "panic"
	if c.Format < 2 {
		format = strconv.FormatBool(c.Format == 1)
	}
	a, b := position(c.A, c.AL, c.AC), position(c.B, c.BL, c.BC)
	less := "-"
	ids := make([]int, c.Size)
	for i := range ids {
		ids[i] = i
	}
	if c.Size > 0 {
		pos := []int{a, b}
		less = strconv.FormatBool(pos[c.I%2] < pos[c.J%2])
		ids[c.I], ids[c.J] = ids[c.J], ids[c.I]
	}
	pass := strings.ReplaceAll(string(c.Pass), " ", "_")
	raw := make([]string, len(pass))
	for i := range raw {
		raw[i] = strconv.Itoa(int(pass[i]))
	}
	return fmt.Sprintf("%s|%s|%d|%s|%s|%d,%d,%d,%d", format, strings.Join(raw, ","), c.Size, less, wire(ids), a%(1<<28)/256, a%256, b%(1<<28)/256, b%256)
}

func position(file, line, col int) int {
	if line >= 1048574 {
		line, col = 1048574, 0
	}
	return file*(1<<28) + line*256 + min(col, 255)
}
func wire(values []int) string {
	out := make([]string, len(values))
	for i, v := range values {
		out[i] = strconv.Itoa(v)
	}
	return strings.Join(out, ",")
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
