package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"math/big"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type input struct {
	X, Z, Payload, Buffer, Want           string
	N, Cap, Len, Nil, InputLen, OutputLen int
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
func parse(s string) *big.Int {
	x, ok := new(big.Int).SetString(s, 10)
	if !ok {
		log.Fatal(s)
	}
	return x
}
func power(bits int) *big.Int { return new(big.Int).Lsh(big.NewInt(1), uint(bits)) }

func oracle(c input, wire string) {
	width := strconv.IntSize
	parts := strings.Split(wire, "|")
	x, payload, buffer := parse(c.X), parse(c.Payload), parse(c.Buffer)
	count := min(c.OutputLen, c.N*width/8)
	cut := power(8 * count)
	visible := new(big.Int).Quo(buffer, cut)
	visible.Mul(visible, cut).Add(visible, new(big.Int).Mod(x, cut))
	index := "panic"
	byteLen := (x.BitLen() + 7) / 8
	if byteLen <= c.OutputLen {
		index = strconv.Itoa(c.OutputLen - byteLen)
	}
	if parts[0] != index+":"+visible.String() {
		log.Fatalf("write mismatch for %+v: %q", c, wire)
	}
	fields := strings.Split(parts[1], ":")
	n, err := strconv.Atoi(fields[0])
	must(err)
	if new(big.Int).Mod(parse(fields[4]), power(n*width)).Cmp(payload) != 0 {
		log.Fatalf("read value mismatch for %+v: %q", c, wire)
	}
	first := new(big.Int).Rsh(payload, uint(8*max(0, c.InputLen-width/8)))
	if parts[2] != first.String() {
		log.Fatalf("first word mismatch for %+v: %q", c, wire)
	}
}

func main() {
	f, err := os.CreateTemp("", "golean-nat-bytes-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	const width = strconv.IntSize
	compare := func(label string, rows []input) {
		var text strings.Builder
		for _, c := range rows {
			fmt.Fprintln(&text, width, c.X, c.N, c.Z, c.Cap, c.Len, c.Nil, c.InputLen, c.Payload, c.OutputLen, c.Buffer)
		}
		for i, got := range check.LeanRows("godiff-math-big-nat-bytes", len(rows), strings.NewReader(text.String())) {
			c := rows[i]
			oracle(c, got)
			c.Want = got
			must(enc.Encode(c))
		}
		fmt.Printf("%s: %d natural byte cases\n", label, len(rows))
	}
	makeInput := func(x, payload *big.Int, inLen, outLen, cap, length, empty int) input {
		z := new(big.Int).Sub(power(width*cap), big.NewInt(7))
		if cap == 0 {
			z.SetInt64(0)
		}
		old := new(big.Int).Sub(power(8*outLen), big.NewInt(1))
		return input{X: x.String(), Z: z.String(), Payload: payload.String(), Buffer: old.String(),
			N: (x.BitLen() + width - 1) / width, Cap: cap, Len: length, Nil: empty, InputLen: inLen, OutputLen: outLen}
	}
	w := width / 8
	var fixed []input
	for _, x := range []*big.Int{big.NewInt(0), big.NewInt(1), big.NewInt(255), big.NewInt(256),
		new(big.Int).Sub(power(width), big.NewInt(1)), power(width), power(2*width - 1)} {
		for _, inLen := range []int{0, 1, w - 1, w, w + 1, 2 * w, 2*w + 1} {
			for _, outLen := range []int{0, 1, w - 1, w, w + 1, 2 * w, 2*w + 1} {
				for cap := range 5 {
					p := new(big.Int).Mod(x, power(8*inLen))
					fixed = append(fixed, makeInput(x, p, inLen, outLen, cap, 0, 0))
					if cap == 0 {
						fixed = append(fixed, makeInput(x, p, inLen, outLen, 0, 0, 1))
					}
				}
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]input, 5000)
			for i := range rows {
				n, m, cap := r.Intn(33), r.Intn(33), r.Intn(9)
				x := new(big.Int).Rand(r, power(r.Intn(257)))
				bits := 8 * n
				if i%3 == 0 {
					bits = max(0, bits-16)
				}
				p := new(big.Int).Rand(r, power(bits))
				rows[i] = makeInput(x, p, n, m, cap, r.Intn(cap+1), 0)
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_NAT_BYTES", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanNatBytes", "difftest/math/big/nat-bytes/testdata/bytes_test.go"))
}
