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
	V    [9]int
	A, B []byte
	Want string
}

func oracle(c fixture) string {
	prefix := c.A
	for !bytes.HasPrefix(c.B, prefix) {
		prefix = prefix[:len(prefix)-1]
	}
	out := make([]string, len(prefix))
	for i, v := range prefix {
		out[i] = strconv.Itoa(int(v))
	}
	text := bytes.TrimLeftFunc(c.A, func(r rune) bool { return r <= 32 })
	isNumber := len(text) > 0 && bytes.IndexByte([]byte("0123456789.-+"), text[0]) >= 0
	position := func(base, line, column int) int {
		if line >= 1048574 {
			line, column = 1048574, 0
		}
		return base*(1<<28) + line*256 + min(column, 255)
	}
	v := c.V
	p, q := position(v[0], v[1], v[2]), position(v[3], v[4], v[5])
	same := v[0] == v[3] && p/256 == q/256
	ids := make([]string, v[6])
	for i := range ids {
		ids[i] = strconv.Itoa(i)
	}
	less := "-"
	if len(ids) > 0 {
		pos := [2]int{p, q}
		less = strconv.FormatBool(pos[v[7]%2] < pos[v[8]%2])
		ids[v[7]], ids[v[8]] = ids[v[8]], ids[v[7]]
	}
	return fmt.Sprintf("%s|%t|%t|%d|%s|%s", strings.Join(out, ","), isNumber, same, len(ids), less, strings.Join(ids, ","))
}

func main() {
	file, err := os.CreateTemp("", "golean-compiler-base-diagnostic-utils-*")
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
			for _, v := range c.V {
				fmt.Fprint(&input, v, " ")
			}
			fmt.Fprint(&input, len(c.A))
			for _, s := range [][]byte{c.A, c.B} {
				for _, b := range s {
					fmt.Fprint(&input, " ", b)
				}
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-compiler-base-diagnostic-utils", len(rows), &input) {
			if got != rows[i].Want {
				log.Fatalf("%s row %d: Lean %q oracle %q", label, i, got, rows[i].Want)
			}
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d Lean rows matched independent oracle\n", label, len(rows))
	}
	inputs := []string{"", "\x00", " \t", " -", " .", " \xff", "\xc2\xa0+", "é", "ê", "123x", "123", "123y"}
	var fixed []fixture
	for a := range 3 {
		for b := range 3 {
			for _, shape := range [][4]int{{0, 0, 0, 1}, {2, 7, 2, 9}, {1048574, 9, 1048575, 1}, {1048573, 256, 1048573, 255}} {
				for i, first := range inputs {
					for j, second := range inputs {
						size := (i + j) % 5
						fixed = append(fixed, fixture{[9]int{a, shape[0], shape[1], b, shape[2], shape[3], size, i % max(1, size), j % max(1, size)}, []byte(first), []byte(second), ""})
					}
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
				a, b := make([]byte, rng.Intn(25)), make([]byte, rng.Intn(25))
				rng.Read(a)
				rng.Read(b)
				copy(b[:rng.Intn(len(b)+1)], a)
				if len(a) > 0 && i%3 == 0 {
					a[0] = byte(rng.Intn(33))
				}
				size := rng.Intn(9)
				v := [9]int{rng.Intn(3), rng.Intn(1 << 21), rng.Intn(512), rng.Intn(3), rng.Intn(1 << 21), rng.Intn(512), size, rng.Intn(max(1, size)), rng.Intn(max(1, size))}
				if i%4 == 0 {
					v[4] = v[1]
				}
				rows[i] = fixture{v, a, b, ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_COMPILER_BASE_DIAGNOSTICS", file.Name()))
	must(check.TestInPackage("cmd/compile/internal/base", "TestGoLeanBaseDiagnosticUtils", "difftest/cmd/compile/internal/base/diagnostic-utils/testdata/utils_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
