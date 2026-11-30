package main

import (
	"bufio"
	"encoding/binary"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"slices"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Operation, PointerBytes, Offset, Size int
	BigEndian                             bool
	Value                                 uint64
	Initial                               []byte
	Want                                  string
}

func width(operation, pointerBytes int) int {
	return [...]int{1, 1, 2, 4, 4, pointerBytes, pointerBytes}[operation]
}

func expected(c fixture) string {
	n := width(c.Operation, c.PointerBytes)
	end := c.Offset + n
	buf := make([]byte, max(len(c.Initial), end))
	copy(buf, c.Initial)
	order := binary.ByteOrder(binary.LittleEndian)
	if c.BigEndian {
		order = binary.BigEndian
	}
	value := c.Value
	if c.Operation == 0 && value != 0 {
		value = 1
	}
	data := buf[c.Offset:end]
	switch n {
	case 1:
		data[0] = byte(value)
	case 2:
		order.PutUint16(data, uint16(value))
	case 4:
		order.PutUint32(data, uint32(value))
	case 8:
		order.PutUint64(data, value)
	}
	return fmt.Sprintf("%d:%x", max(c.Size, end), buf)
}

func main() {
	file, err := os.CreateTemp("", "golean-runtime-cursor-scalar-*")
	must(err)
	defer os.Remove(file.Name())
	w := bufio.NewWriter(file)
	enc := gob.NewEncoder(w)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for i := range rows {
			c := &rows[i]
			c.Want = expected(*c)
			endian := 0
			if c.BigEndian {
				endian = 1
			}
			fmt.Fprintf(&input, "%d %d %d ", c.Operation, endian, c.PointerBytes)
			switch c.Operation {
			case 4:
				fmt.Fprint(&input, int32(c.Value))
			case 5:
				fmt.Fprint(&input, int64(c.Value))
			default:
				fmt.Fprint(&input, c.Value)
			}
			fmt.Fprintf(&input, " %d %d", c.Offset, c.Size)
			for _, b := range c.Initial {
				fmt.Fprintf(&input, " %d", b)
			}
			input.WriteByte('\n')
			must(enc.Encode(c))
		}
		for i, got := range check.LeanRows("godiff-compiler-runtime-cursor-scalar", len(rows), strings.NewReader(input.String())) {
			if got != rows[i].Want {
				log.Fatalf("%s row %d %+v: Lean %s", label, i, rows[i], got)
			}
		}
		fmt.Printf("%s: %d Lean rows matched the scalar oracle\n", label, len(rows))
	}
	var fixed []fixture
	for operation := range 7 {
		for _, ptr := range []int{4, 8} {
			n := width(operation, ptr)
			for _, big := range []bool{false, true} {
				for _, value := range []uint64{0, 1, 0x7fffffff, 0x80000000, 0xffffffff00000000, 1 << 63, ^uint64(0), 0x0123456789abcdef} {
					for _, initial := range [][]byte{nil, {33, 44, 55}, slices.Repeat([]byte{0xab}, 25)} {
						for _, offset := range []int{0, n, n * 3} {
							fixed = append(fixed, fixture{operation, ptr, offset, len(initial) + 3, big, value, initial, ""})
						}
					}
				}
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 7*5000)
			for i := range rows {
				operation, ptr := i%7, 4+4*r.Intn(2)
				initial := make([]byte, r.Intn(45))
				r.Read(initial)
				value := r.Uint64()
				if operation == 0 {
					value %= 2
				}
				rows[i] = fixture{operation, ptr, width(operation, ptr) * r.Intn(7), len(initial) + r.Intn(15),
					r.Intn(2) == 1, value, initial, ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(w.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_RUNTIME_CURSOR_SCALAR", file.Name()))
	must(check.TestInPackage("cmd/compile/internal/rttype", "TestGoLeanRuntimeCursorScalar", "difftest/cmd/compile/runtime-cursor-scalar/testdata/scalar_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
