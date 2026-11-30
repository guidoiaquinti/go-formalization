package main

import (
	"bytes"
	"crypto"
	"crypto/sha256"
	"encoding"
	"encoding/binary"
	"encoding/gob"
	"encoding/hex"
	"fmt"
	"hash"
	"log"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Op, Variant, Split int
	Data               []byte
	Want               string
}

func message(n int, salt byte) []byte {
	p := make([]byte, n)
	for i := range p {
		p[i] = byte(i*199 + int(salt))
	}
	return p
}

func serialized(variant int, length uint64, salt byte) []byte {
	buf := append([]byte{'s', 'h', 'a', 3}, message(96, salt)...)
	if variant == 224 {
		buf[3] = 2
	}
	return binary.BigEndian.AppendUint64(buf, length)
}

func fixed() []fixture {
	var cases []fixture
	for _, variant := range []int{224, 256} {
		for _, n := range []int{0, 1, 2, 4, 7, 8, 31, 55, 56, 57, 63, 64, 65, 119, 120, 127, 128, 129, 255, 256} {
			p := message(n, byte(n))
			for _, split := range []int{0, n / 2, n, min(1, n), min(64, n)} {
				cases = append(cases, fixture{Op: 0, Variant: variant, Split: split, Data: p})
			}
			cases = append(cases, fixture{Op: 4, Variant: variant, Data: p})
		}
		for _, n := range []int{65535, 65536, 65537, 65600, 131136} {
			cases = append(cases, fixture{Op: 0, Variant: variant, Data: message(n, 47)})
		}
		for _, length := range []uint64{0, 1, 55, 56, 63, 64, 128, 1 << 63, ^uint64(0)} {
			p := serialized(variant, length, byte(length))
			for _, n := range []int{0, 3, 4, 36, 64, 107, 108, 109} {
				extended := append(bytes.Clone(p), 97)
				cases = append(cases, fixture{Op: 1, Variant: variant, Data: extended[:n]})
			}
			for _, n := range []int{0, 31, 63, 64, 65, 127, 128, 129} {
				cases = append(cases, fixture{Op: 2, Variant: variant, Data: append(bytes.Clone(p), message(n, 8)...)})
			}
			p[3] ^= 1
			cases = append(cases, fixture{Op: 1, Variant: variant, Data: p})
		}
		for n := 0; n < 17; n++ {
			cases = append(cases, fixture{Op: 3, Variant: variant, Data: message(n, 20)})
		}
		cases = append(cases, fixture{Op: 4, Variant: variant, Data: []byte("abc")})
	}
	return cases
}

func makeRandom(r *rand.Rand, i int) fixture {
	c := fixture{Op: i % 5, Variant: 224 + 32*r.Intn(2)}
	switch c.Op {
	case 0, 4:
		n := r.Intn(257)
		c.Data = make([]byte, n)
		r.Read(c.Data)
		c.Split = r.Intn(n + 1)
	case 1, 2:
		c.Data = serialized(c.Variant, r.Uint64(), byte(i))
		r.Read(c.Data[4:100])
		if c.Op == 1 {
			switch i % 7 {
			case 0:
				c.Data = c.Data[:r.Intn(len(c.Data))]
			case 1:
				c.Data[0] ^= 0x80
			case 2:
				c.Data = append(c.Data, 255)
			}
		} else {
			data := make([]byte, r.Intn(193))
			r.Read(data)
			c.Data = append(c.Data, data...)
		}
	case 3:
		c.Data = make([]byte, r.Intn(33))
		r.Read(c.Data)
	}
	return c
}

func public(c fixture) string {
	id := crypto.SHA256
	newHash := sha256.New
	var direct []byte
	if c.Variant == 224 {
		id, newHash = crypto.SHA224, sha256.New224
		value := sha256.Sum224(c.Data)
		direct = value[:]
	} else {
		value := sha256.Sum256(c.Data)
		direct = value[:]
	}
	h := newHash()
	state, err := h.(encoding.BinaryMarshaler).MarshalBinary()
	must(err)
	write := func(h hash.Hash) string {
		n, err := h.Write(c.Data)
		must(err)
		if n != len(c.Data) {
			log.Fatalf("public hash consumed %d of %d bytes", n, len(c.Data))
		}
		return hex.EncodeToString(h.Sum(nil))
	}
	if !id.Available() {
		log.Fatalf("registration missing for %v", id)
	}
	return strings.Join([]string{
		strconv.Itoa(h.Size()), strconv.Itoa(h.BlockSize()), hex.EncodeToString(state),
		hex.EncodeToString(direct), write(h), write(id.New()),
	}, "|")
}

func standard(c fixture) string {
	if c.Variant == 224 {
		sum := sha256.Sum224(c.Data)
		return hex.EncodeToString(sum[:])
	}
	sum := sha256.Sum256(c.Data)
	return hex.EncodeToString(sum[:])
}

func main() {
	cases := fixed()
	boundaries := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for i := 0; i < 20_000; i++ {
			cases = append(cases, makeRandom(r, i))
		}
	}
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprint(&input, c.Op, " ", c.Variant, " ", c.Split)
		for _, v := range c.Data {
			fmt.Fprint(&input, " ", v)
		}
		fmt.Fprintln(&input)
	}
	internal := make([]fixture, 0, len(cases))
	for i, row := range check.LeanRows("godiff-crypto-sha256-digest", len(cases), &input) {
		c := cases[i]
		c.Want = row
		switch c.Op {
		case 0:
			result := strings.Split(row, "|")[8]
			if result != "4a007f"+standard(c) {
				log.Fatalf("row %d: internal sum %s disagrees with public checksum", i, result)
			}
		case 4:
			if got := public(c); got != row {
				log.Fatalf("row %d public SHA-%d: Go %q, Lean %q", i, c.Variant, got, row)
			}
			if string(c.Data) == "abc" {
				want := "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
				if c.Variant == 224 {
					want = "23097d223405d8228642a477bda255b32aadbce4bda0b3f7e36c9da7"
				}
				if strings.Split(row, "|")[3] != want {
					log.Fatalf("SHA-%d abc differs from known answer %s", c.Variant, want)
				}
			}
			continue
		}
		internal = append(internal, c)
	}
	f, err := os.CreateTemp("", "sha256-digest-*.gob")
	must(err)
	defer os.Remove(f.Name())
	must(gob.NewEncoder(f).Encode(internal))
	must(f.Close())
	must(os.Setenv("GOLEAN_SHA256_DIGEST", f.Name()))
	must(check.TestInPackage("crypto/internal/fips140/sha256", "TestGoLeanSHA256Digest", "difftest/crypto/internal/fips140/sha256/digest/testdata/digest_test.go"))
	fmt.Printf("%d SHA-2 cases, %d internal and %d public, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), len(internal), len(cases)-len(internal), boundaries)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
