package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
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
	Offset, Width, PtrSize, Size, Kind int
	Value                              uint64
	Big                                bool
	Data                               []byte
	Want                               string
}

func oracle(c fixture) string {
	var whole [8]byte
	binary.LittleEndian.PutUint64(whole[:], c.Value)
	encoded := func(width int) []byte {
		out := bytes.Clone(whole[:width])
		if c.Big {
			for i := 0; i < len(out)/2; i++ {
				out[i], out[len(out)-i-1] = out[len(out)-i-1], out[i]
			}
		}
		return out
	}
	kind := [5]int{3, 3, 4, 3, 4}[c.Kind]
	write := func(offset int, data []byte) string {
		end := offset + len(data)
		out := make([]byte, max(end, len(c.Data)))
		copy(out, c.Data)
		copy(out[offset:], data)
		str := make([]string, len(out))
		for i, b := range out {
			str[i] = strconv.Itoa(int(b))
		}
		return fmt.Sprintf("%d:%d:%d:%s", end, max(end, c.Size), kind, strings.Join(str, ","))
	}
	align := func(width int) int { return c.Offset & -width }
	return strings.Join([]string{write(c.Offset, encoded(1)), write(align(2), encoded(2)), write(align(4), encoded(4)),
		write(align(c.PtrSize), encoded(c.PtrSize)), write(align(c.Width), encoded(c.Width)),
		write(c.Offset, []byte{byte(c.Value % 2)}), write(c.Offset, binary.AppendUvarint(nil, c.Value))}, "|")
}

func main() {
	f, err := os.CreateTemp("", "compiler-object-data-writes-*")
	must(err)
	defer os.Remove(f.Name())
	defer f.Close()
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for i := range rows {
			c := &rows[i]
			c.Want = oracle(*c)
			big := 0
			if c.Big {
				big = 1
			}
			fmt.Fprint(&input, c.Offset, " ", c.Value, " ", c.Width, " ", c.PtrSize, " ", big, " ", c.Size, " ", c.Kind)
			for _, b := range c.Data {
				fmt.Fprint(&input, " ", b)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-compiler-object-data-writes", len(rows), &input) {
			if got != rows[i].Want {
				log.Fatalf("%s row %+v: Lean %q oracle %q", label, rows[i], got, rows[i].Want)
			}
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d Lean rows matched independent writer oracle\n", label, len(rows))
	}
	widths := []int{1, 2, 4, 8}
	var fixed []fixture
	for _, off := range []int{0, 1, 7, 8, 11, 16} {
		for kind := range 5 {
			for _, ptr := range []int{4, 8} {
				for _, big := range []bool{false, true} {
					for _, value := range []uint64{0, 1, 127, 128, 16383, 16384, 0x87654321, 1 << 32, 1 << 63, ^uint64(0)} {
						data := []byte(nil)
						if kind >= 3 {
							data = []byte{7, 5, 3, 1}
						}
						size := len(data)
						if kind == 1 || kind == 2 {
							size = 32
						}
						fixed = append(fixed, fixture{off, widths[int(value%4)], ptr, size, kind, value, big, data, ""})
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
				kind := rng.Intn(5)
				var data []byte
				if kind >= 3 {
					data = make([]byte, rng.Intn(28))
					rng.Read(data)
				}
				rows[i] = fixture{rng.Intn(33), widths[rng.Intn(len(widths))], 4 << rng.Intn(2),
					len(data) + rng.Intn(20), kind, rng.Uint64(), rng.Intn(2) == 0, data, ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_COMPILER_OBJECT_DATA", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/objw", "TestGoLeanObjectDataWrites", "difftest/cmd/compile/internal/objw/data-writers/testdata/writes_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
