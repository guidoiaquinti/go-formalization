package main

import (
	"bytes"
	"crypto/cipher"
	"fmt"
	"log"
	"math/big"
	"math/rand"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testBlock struct{ cipher.Block }

func (testBlock) BlockSize() int { return 16 }

func (testBlock) Encrypt(dst, src []byte) {
	for i := range 16 {
		dst[i] = src[i] ^ 0xff
	}
}

func invoke(stream cipher.Stream, dst, src []byte) (raised any) {
	defer func() { raised = recover() }()
	stream.XORKeyStream(dst, src)
	return
}

func number(b []byte) *big.Int { return new(big.Int).SetBytes(b) }

func run() error {
	var wire bytes.Buffer
	var expected []string
	record := func(src []byte, profile int, decrypt bool) error {
		iv := make([]byte, 16)
		stream := cipher.NewCFBEncrypter(testBlock{}, iv)
		if decrypt {
			stream = cipher.NewCFBDecrypter(testBlock{}, iv)
		}
		var feedback [16]byte
		position := 0
		apply := func(b byte) byte {
			index := position % 16
			result := b ^ feedback[index] ^ 0xff
			if decrypt {
				feedback[index] = b
			} else {
				feedback[index] = result
			}
			position++
			return result
		}
		size := len(src) + 2
		if profile == 1 || profile == 3 {
			size = len(src)
		}
		if profile == 2 || profile == 4 {
			size = len(src) - 1
		}
		dst := bytes.Repeat([]byte{0xa5}, size)
		switch profile {
		case 1:
			dst = bytes.Clone(src)
			src = dst
		case 3, 4:
			backing := append(bytes.Clone(src), 0xa5)
			src, dst = backing[:len(src)], backing[1:1+size]
		}
		original := bytes.Clone(src)
		want := bytes.Clone(dst)
		var wantPanic any
		switch profile {
		case 2, 4:
			wantPanic = "crypto/cipher: output smaller than input"
		case 3:
			wantPanic = "crypto/cipher: invalid buffer overlap"
		default:
			for i, b := range original {
				want[i] = apply(b)
			}
		}
		raised := invoke(stream, dst, src)
		if raised != wantPanic || !bytes.Equal(dst, want) ||
			(profile != 1 && !bytes.Equal(src, original)) {
			return fmt.Errorf("length %d profile %d: unexpected bytes or panic %v", len(src), profile, raised)
		}
		next := make([]byte, 17)
		stream.XORKeyStream(next, next)
		for _, b := range next {
			if b != apply(0) {
				return fmt.Errorf("length %d profile %d: stream position changed", len(src), profile)
			}
		}
		overlap := 0
		if profile >= 3 {
			overlap = 1
		}
		direction := 0
		if decrypt {
			direction = 1
		}
		fmt.Fprintln(&wire, len(src), number(original), size, overlap, direction)
		if wantPanic != nil {
			expected = append(expected, wantPanic.(string))
		} else {
			expected = append(expected, fmt.Sprintf("%s %s", number(want), number(next)))
		}
		return nil
	}
	for _, size := range []int{0, 1, 15, 16, 17, 495, 496, 497, 1025} {
		for profile := range 5 {
			if size < 2 && profile >= 2 {
				continue
			}
			for _, decrypt := range []bool{false, true} {
				if err := record(make([]byte, size), profile, decrypt); err != nil {
					return err
				}
			}
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			src := make([]byte, 2+random.Intn(65))
			random.Read(src)
			if err := record(src, i%5, i%2 == 1); err != nil {
				return fmt.Errorf("seed %d row %d: %w", seed, i, err)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-cipher-cfb-stream", len(expected), &wire) {
		if got != expected[i] {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean CFB stream profiles matched\n", len(expected))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
