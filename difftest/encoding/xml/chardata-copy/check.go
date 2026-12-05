package main

import (
	"encoding/xml"
	"fmt"
	"log"
	"math/rand"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	input []byte
	spare int
	a, b  int
	x, y  byte
}

func encode(data []byte) string {
	if data == nil {
		return "nil"
	}
	var out strings.Builder
	out.WriteString("some")
	for _, value := range data {
		out.WriteByte(',')
		out.WriteString(strconv.Itoa(int(value)))
	}
	return out.String()
}

func put(data []byte, index int, value byte) {
	if len(data) != 0 {
		data[index] = value
	}
}

func checkCase(c testCase) (string, string) {
	makeInput := func() xml.CharData {
		if c.input == nil {
			return nil
		}
		input := make(xml.CharData, len(c.input), len(c.input)+c.spare)
		copy(input, c.input)
		return input
	}
	input := makeInput()
	cloned := input.Copy()
	initial := []string{encode(input), encode(cloned)}
	put(input, c.a, c.x)
	afterOriginal := []string{encode(input), encode(cloned)}
	put(cloned, c.b, c.y)
	afterBoth := []string{encode(input), encode(cloned)}
	input = makeInput()
	cloned = input.Copy()
	put(cloned, c.b, c.y)
	afterCopy := []string{encode(input), encode(cloned)}

	expectedOriginal := makeInput()
	expectedCopy := makeInput()
	put(expectedOriginal, c.a, c.x)
	put(expectedCopy, c.b, c.y)
	base, a, b := encode(c.input), encode(expectedOriginal), encode(expectedCopy)
	want := strings.Join([]string{base, base, a, base, a, b, base, b}, " ")
	got := strings.Join(append(append(append(initial, afterOriginal...), afterBoth...), afterCopy...), " ")
	if got != want {
		log.Fatalf("Go input=%v nil=%v spare=%d writes=(%d,%d),(%d,%d): got %q, want %q", c.input, c.input == nil, c.spare, c.a, c.x, c.b, c.y, got, want)
	}
	var row strings.Builder
	fmt.Fprintf(&row, "%d %d %d %d", c.a, c.b, c.x, c.y)
	if c.input == nil {
		row.WriteString(" nil")
	} else {
		row.WriteString(" some")
		for _, value := range c.input {
			fmt.Fprintf(&row, " %d", value)
		}
	}
	return row.String(), want
}

func main() {
	cases := []testCase{
		{},
		{input: []byte{}},
		{input: []byte{}, spare: 8},
		{input: []byte{0}, x: 255, y: 1},
		{input: []byte{255}, spare: 1, x: 0, y: 1},
		{input: []byte{0xc0, 0x80, 255}, a: 2, b: 0, x: 1, y: 2},
		{input: []byte("a&<>"), a: 0, b: 3, x: 'x', y: 'y'},
	}
	seeds := []int64{17, 2718, 65537}
	for i, seed := range seeds {
		rng := rand.New(rand.NewSource(seed))
		for range 50000*(i+1)/len(seeds) - 50000*i/len(seeds) {
			input := make([]byte, rng.Intn(65))
			rng.Read(input)
			c := testCase{input: input, spare: rng.Intn(17)}
			if len(input) > 0 {
				c.a, c.b = rng.Intn(len(input)), rng.Intn(len(input))
				c.x, c.y = input[c.a]^1, input[c.b]^2
			} else if rng.Intn(2) == 0 {
				c.input, c.spare = nil, 0
			}
			cases = append(cases, c)
		}
	}
	var rows strings.Builder
	wants := make([]string, len(cases))
	for i, c := range cases {
		row, want := checkCase(c)
		fmt.Fprintln(&rows, row)
		wants[i] = want
	}
	for i, got := range check.LeanRows("godiff-xml-chardata-copy", len(cases), strings.NewReader(rows.String())) {
		if got != wants[i] {
			log.Fatalf("Lean case %d %+v: got %q, want %q", i, cases[i], got, wants[i])
		}
	}
	fmt.Printf("%d XML CharData.Copy cases agreed in Go and Lean (seeds %v)\n", len(cases), seeds)
}
