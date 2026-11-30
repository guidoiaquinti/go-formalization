package main

import (
	"encoding/gob"
	"encoding/hex"
	"fmt"
	"log"
	"math/big"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type input struct{ Value, Name, Want string }

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func expected(value *big.Int) string {
	hexText := strings.TrimLeft(hex.EncodeToString(value.Bytes()), "0")
	if hexText == "" {
		return "0"
	}
	const size = strconv.IntSize / 4
	first := (len(hexText)-1)%size + 1
	var result strings.Builder
	if value.Sign() < 0 {
		result.WriteByte('-')
	}
	result.WriteString(hexText[:first])
	for i := first; i < len(hexText); i += size {
		result.WriteString(hexText[i : i+size])
		result.WriteByte('_')
	}
	return result.String()
}

func main() {
	f, err := os.CreateTemp("", "golean-nat-debug-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	compare := func(label string, rows []input) {
		var text strings.Builder
		for _, c := range rows {
			fmt.Fprint(&text, strconv.IntSize, " ", c.Value)
			for _, b := range []byte(c.Name) {
				fmt.Fprint(&text, " ", b)
			}
			fmt.Fprintln(&text)
		}
		for i, got := range check.LeanRows("godiff-math-big-nat-debug", len(rows), strings.NewReader(text.String())) {
			c := rows[i]
			x, ok := new(big.Int).SetString(c.Value, 10)
			if !ok {
				log.Fatal(c.Value)
			}
			c.Want = expected(x)
			if got != c.Want+"|"+c.Name+"="+c.Want {
				log.Fatalf("%s %+v: Lean %q", label, c, got)
			}
			must(enc.Encode(c))
		}
		fmt.Printf("%s: %d debug formatting cases\n", label, len(rows))
	}
	var fixed []input
	for _, bits := range []int{0, 1, 31, 32, 33, 63, 64, 65, 127, 128, 129, 255, 256} {
		x := new(big.Int).Lsh(big.NewInt(1), uint(bits))
		for _, d := range []int64{-1, 0, 1} {
			value := new(big.Int).Add(x, big.NewInt(d))
			for _, name := range []string{"", "x", "name with spaces", "a=b", "|"} {
				fixed = append(fixed, input{value.String(), name, ""}, input{new(big.Int).Neg(value).String(), name, ""})
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]input, 5000)
			for i := range rows {
				x := new(big.Int).Rand(r, new(big.Int).Lsh(big.NewInt(1), uint(r.Intn(513))))
				if i%2 == 0 {
					x.Neg(x)
				}
				name := make([]byte, r.Intn(24))
				for j := range name {
					name[j] = byte(32 + r.Intn(95))
				}
				rows[i] = input{x.String(), string(name), ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_NAT_DEBUG", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanNatDebug", "difftest/math/big/nat-debug/testdata/debug_test.go"))
}
