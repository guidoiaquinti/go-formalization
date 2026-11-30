package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Name, First, Second, Want string
	Known                     bool
}

func environment(name, value string, mode int) string {
	key := strings.TrimPrefix(name, "#")
	set := key + "=" + value
	switch mode {
	case 0:
		return set
	case 1:
		return key + "=first," + set
	case 2:
		return set + "," + key + "=last"
	case 3:
		return ",ignored," + set + ",,golean_unrelated=5"
	case 4:
		if key != "x509rsacrt" {
			return "golean_unrelated=5"
		}
	}
	return set + "," + key
}

func main() {
	names := []string{"x509rsacrt", "#x509rsacrt", "golean_crypto_no", "#golean_crypto_no", "", "#", "##nested", "#spaces "}
	values := []string{"", "0", "1", "word", "A=B", "three words", "9#!", "café"}
	build := func(name, first, second string, i, j int) fixture {
		return fixture{Name: name, First: environment(name, first, i), Second: environment(name, second, j), Known: strings.TrimPrefix(name, "#") == "x509rsacrt"}
	}
	var cases []fixture
	for _, name := range names {
		for _, first := range values {
			for _, second := range values {
				for i := range 6 {
					for j := range 6 {
						cases = append(cases, build(name, first, second, i, j))
					}
				}
			}
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		sample := func() string {
			const alphabet = "ab0123 ="
			value := make([]byte, random.Intn(13))
			for j := range value {
				value[j] = alphabet[random.Intn(len(alphabet))]
			}
			return string(value)
		}
		for i := range 20_000 {
			name := names[i%len(names)]
			cases = append(cases, build(name, sample(), sample(), random.Intn(6), random.Intn(6)))
		}
	}
	var input bytes.Buffer
	for _, c := range cases {
		known := 0
		if c.Known {
			known = 1
		}
		fmt.Fprintf(&input, "%d %d %d", known, len(c.Name), len(c.First))
		raw := c.Name + c.First + c.Second
		for j := range len(raw) {
			fmt.Fprintf(&input, " %d", raw[j])
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-crypto-godebug")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-crypto-godebug", len(cases), &input) {
		c := cases[i]
		c.Want = lean
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_CRYPTO_GODEBUG", file.Name()))
	must(check.TestInPackage("crypto/internal/fips140deps/godebug", "TestGoLeanCryptoGodebug",
		"difftest/crypto/internal/fips140deps/godebug/value/testdata/godebug_value_test.go"))
	fmt.Printf("%d GODEBUG setting traces agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
