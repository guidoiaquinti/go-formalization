package main

import (
	"bytes"
	"crypto/subtle"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type span struct {
	Arena, Start, Size int
}

type fixture struct {
	Memory [3][]byte
	Views  [3]span
	Want   string
}

func memoryCopy(before [3][]byte) [3][]byte {
	return [3][]byte{bytes.Clone(before[0]), bytes.Clone(before[1]), bytes.Clone(before[2])}
}

func slice(memory [3][]byte, s span) []byte {
	if s.Arena < 0 {
		return nil
	}
	return memory[s.Arena][s.Start : s.Start+s.Size]
}

func exposed(label string, memory [3][]byte) string {
	return fmt.Sprintf("%s x%x%x%x", label, memory[0], memory[1], memory[2])
}

func expected(c fixture) string {
	d, x, y := c.Views[0], c.Views[1], c.Views[2]
	n := min(x.Size, y.Size)
	if n == 0 {
		return exposed("0", c.Memory)
	}
	if n > d.Size {
		return exposed("short", c.Memory)
	}
	for _, src := range []span{x, y} {
		if src.Arena == d.Arena && src.Start != d.Start && max(src.Start, d.Start) < min(src.Start+n, d.Start+n) {
			return exposed("overlap", c.Memory)
		}
	}
	output := memoryCopy(c.Memory)
	for i := range n {
		output[d.Arena][d.Start+i] = c.Memory[x.Arena][x.Start+i] ^ c.Memory[y.Arena][y.Start+i]
	}
	return exposed(strconv.Itoa(n), output)
}

func native(c fixture) (observed string) {
	memory := memoryCopy(c.Memory)
	status := ""
	defer func() {
		if issue := recover(); issue != nil {
			switch issue {
			case "subtle.XORBytes: dst too short":
				status = "short"
			case "subtle.XORBytes: invalid overlap":
				status = "overlap"
			default:
				panic(issue)
			}
		}
		observed = exposed(status, memory)
	}()
	status = strconv.Itoa(subtle.XORBytes(slice(memory, c.Views[0]), slice(memory, c.Views[1]), slice(memory, c.Views[2])))
	return ""
}

func main() {
	memory := [3][]byte{{17, 34, 51}, {65, 66, 67}, {128, 64, 32}}
	var views []span
	for arena := range 3 {
		for start := 0; start <= 3; start++ {
			for length := 0; start+length <= 3; length++ {
				views = append(views, span{arena, start, length})
			}
		}
	}
	var cases []fixture
	for _, dst := range views {
		for _, x := range views {
			for _, y := range views {
				cases = append(cases, fixture{Memory: memory, Views: [3]span{dst, x, y}})
			}
		}
	}
	nilSpan := span{Arena: -1}
	cases = append(cases, fixture{Memory: memory, Views: [3]span{nilSpan, nilSpan, {0, 0, 2}}},
		fixture{Memory: memory, Views: [3]span{nilSpan, {0, 0, 2}, {1, 0, 2}}})
	for _, n := range []int{7, 8, 9, 15, 16, 17, 31, 32, 33, 63, 64, 65} {
		data := [3][]byte{bytes.Repeat([]byte{0x17}, n+3), bytes.Repeat([]byte{0x35}, n+3), bytes.Repeat([]byte{0x80}, n+3)}
		for start := range 3 {
			cases = append(cases, fixture{Memory: data, Views: [3]span{{0, start, n}, {1, 1, n}, {2, 2, n}}},
				fixture{Memory: data, Views: [3]span{{0, start, n}, {0, start, n}, {2, 2, n}}},
				fixture{Memory: data, Views: [3]span{{0, start, n}, {1, 1, n}, {0, start, n}}})
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			width := random.Intn(81)
			var c fixture
			for j := range c.Memory {
				c.Memory[j] = make([]byte, width)
				random.Read(c.Memory[j])
				start := random.Intn(width + 1)
				c.Views[j] = span{random.Intn(3), start, random.Intn(width - start + 1)}
			}
			if i%3 == 0 {
				c.Views[0].Size = min(width-c.Views[0].Start, max(c.Views[0].Size, min(c.Views[1].Size, c.Views[2].Size)))
			}
			if i%7 == 0 {
				c.Views[0].Arena, c.Views[0].Start = c.Views[1].Arena, c.Views[1].Start
				c.Views[0].Size = min(c.Views[0].Size, width-c.Views[0].Start)
			}
			cases = append(cases, c)
		}
	}
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprint(&input, len(c.Memory[0]))
		for _, view := range c.Views {
			fmt.Fprint(&input, " ", view.Arena, " ", view.Start, " ", view.Size)
		}
		for _, cells := range c.Memory {
			for _, value := range cells {
				fmt.Fprint(&input, " ", value)
			}
		}
		input.WriteByte('\n')
	}

	file, err := os.CreateTemp("", "golean-crypto-xor-bytes")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-crypto-subtle-xor-bytes", len(cases), &input) {
		c := cases[i]
		c.Want = expected(c)
		if got := native(c); got != c.Want || lean != c.Want {
			log.Fatalf("case %+v: Go %q, Lean %q", c, got, lean)
		}
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_CRYPTO_XOR_BYTES", file.Name()))
	must(check.TestInPackage("crypto/internal/fips140/subtle", "TestGoLeanXorBytes",
		"difftest/crypto/subtle/xor-bytes/testdata/xor_bytes_test.go"))
	fmt.Printf("%d XOR cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
