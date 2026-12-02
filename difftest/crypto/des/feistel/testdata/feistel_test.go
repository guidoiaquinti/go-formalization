package des

import (
	"bufio"
	"fmt"
	"math/bits"
	"os"
	"strings"
	"testing"
)

func referenceFeistelHalf(input uint32, key uint64) uint32 {
	var result uint32
	for box := range 8 {
		shift := 4 * (7 - box)
		laneShift := 8 * (3 - box/2)
		word := bits.RotateLeft32(input, -4*(1-box%2))
		index := (word>>laneShift ^ uint32(key>>(laneShift+32*(box%2)))) & 63
		row := ((index >> 4) & 2) | (index & 1)
		column := (index >> 1) & 15
		result |= uint32(sBoxes[box][row][column]) << shift
	}
	var selected uint32
	for _, index := range permutationFunction {
		selected = selected<<1 | (result>>index)&1
	}
	return bits.RotateLeft32(selected, 1)
}

func checkFeistelInitialization(t *testing.T) {
	for box := range feistelBox {
		for index := range feistelBox[box] {
			feistelBox[box][index] = ^uint32(0)
		}
	}
	initFeistelBox()
	for box, entries := range feistelBox {
		for index, actual := range entries {
			row := 2*(index/32) + index%2
			column := (index / 2) % 16
			word := uint32(sBoxes[box][row][column]) << (4 * (7 - box))
			var permuted uint32
			for _, bit := range permutationFunction {
				permuted = permuted<<1 | (word>>bit)&1
			}
			if expected := bits.RotateLeft32(permuted, 1); actual != expected {
				t.Fatalf("box %d index %d: Go %#x, expected %#x", box, index, actual, expected)
			}
		}
	}
}

func checkSyntheticFeistelTables(t *testing.T) {
	saved := feistelBox
	defer func() { feistelBox = saved }()
	feistelBox = [8][64]uint32{}
	if left, right := feistel(0x12345678, 0x9abcdef0, ^uint64(0), 0); left != 0x12345678 || right != 0x9abcdef0 {
		t.Fatal("zero table changed the input halves")
	}
	for i := range feistelBox[7] {
		feistelBox[7][i] = uint32(i + 1)
	}
	if left, right := feistel(0, 1, 0, 0); left != 2 || right != 2 {
		t.Fatalf("second round returned (%d, %d), want (2, 2)", left, right)
	}
}

func TestGoLeanDESFeistel(t *testing.T) {
	dir := os.Getenv("GOLEAN_DES_FEISTEL")
	input, err := os.Open(dir + "/input")
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	file, err := os.Create(dir + "/expected")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	feistelBoxOnce.Do(initFeistelBox)
	checkFeistelInitialization(t)
	checkSyntheticFeistelTables(t)
	out := bufio.NewWriter(file)
	var first []string
	for _, box := range feistelBox {
		for _, value := range box {
			first = append(first, fmt.Sprint(value))
		}
	}
	fmt.Fprintln(out, strings.Join(first, " "))

	scan := bufio.NewScanner(input)
	row := 0
	for scan.Scan() {
		var left, right uint32
		var k0, k1 uint64
		if _, err := fmt.Sscan(scan.Text(), &left, &right, &k0, &k1); err != nil {
			t.Fatal(err)
		}
		gotL, gotR := feistel(left, right, k0, k1)
		wantL := left ^ referenceFeistelHalf(right, k0)
		wantR := right ^ referenceFeistelHalf(wantL, k1)
		if gotL != wantL || gotR != wantR {
			t.Fatalf("row %d: Go halves %08x %08x, reference %08x %08x", row, gotL, gotR, wantL, wantR)
		}
		fmt.Fprintln(out, wantL, wantR)
		row++
	}
	if err := scan.Err(); err != nil {
		t.Fatal(err)
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
}
