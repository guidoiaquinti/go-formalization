package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Operation, PointerBytes, Offset, Size int
	BigEndian                             bool
	Value                                 uint64
	Initial                               []byte
	Want                                  string
}

func main() {
	rows := []fixture{
		{0, 4, 1, 0, false, 1, nil, "2:0001"},
		{0, 8, 1, 6, true, 0, []byte{9, 7, 5}, "6:090005"},
		{1, 8, 1, 3, false, 97, []byte{3, 4, 5}, "3:036105"},
		{2, 4, 2, 1, true, 0x3412, []byte{0xa5}, "4:a5003412"},
		{3, 8, 4, 0, false, 0x12345678, nil, "8:0000000078563412"},
		{4, 8, 0, 0, true, 0xfffffffe, nil, "4:fffffffe"},
		{5, 4, 0, 0, false, 0xffffffff00000002, nil, "4:02000000"},
		{5, 8, 0, 0, true, 0xffffffff00000002, nil, "8:ffffffff00000002"},
		{6, 4, 0, 0, false, 0xaa12345678, nil, "4:78563412"},
		{6, 8, 0, 0, true, 0xaa12345678, nil, "8:000000aa12345678"},
	}
	f, err := os.CreateTemp("", "golean-runtime-scalar-review-")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, c := range rows {
		must(enc.Encode(c))
		order := 0
		if c.BigEndian {
			order = 1
		}
		fmt.Fprint(&input, c.Operation, " ", order, " ", c.PointerBytes, " ")
		switch c.Operation {
		case 4:
			fmt.Fprint(&input, int32(c.Value))
		case 5:
			fmt.Fprint(&input, int64(c.Value))
		default:
			fmt.Fprint(&input, c.Value)
		}
		fmt.Fprint(&input, " ", c.Offset, " ", c.Size)
		for _, b := range c.Initial {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	got := check.LeanRows("godiff-compiler-runtime-cursor-scalar", len(rows), &input)
	for i, actual := range got {
		if actual != rows[i].Want {
			log.Fatalf("row %d got %q expected %q", i, actual, rows[i].Want)
		}
	}
	mutants := []struct {
		row   int
		wrong string
	}{
		{0, "2:00ff"},             // materialize true as all bits set
		{1, "3:090005"},           // shrink existing logical size
		{2, "3:036100"},           // erase adjacent byte
		{3, "4:a5001234"},         // ignore big-endian order
		{4, "8:0000000012345678"}, // ignore little-endian order
		{5, "4:00000002"},         // store absolute magnitude
		{6, "8:02000000ffffffff"}, // use all the signed input bytes
		{8, "8:78563412aa000000"}, // use all the unsigned input bytes
	}
	for i, m := range mutants {
		if got[m.row] == m.wrong {
			log.Fatalf("accepted mutant %d", i)
		}
	}
	must(os.Setenv("GOLEAN_RUNTIME_CURSOR_SCALAR", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/rttype", "TestGoLeanRuntimeCursorScalar", "difftest/cmd/compile/runtime-cursor-scalar/testdata/scalar_test.go"))
	fmt.Printf("runtime cursor scalar review: %d pinned Go/Lean observations and %d mutants rejected\n", len(rows), len(mutants))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
