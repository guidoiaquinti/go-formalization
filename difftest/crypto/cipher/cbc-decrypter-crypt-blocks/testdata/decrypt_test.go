package cipher

import (
	"bufio"
	"bytes"
	"crypto/internal/fips140/aes"
	"fmt"
	"math/big"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

type decryptFixtureBlock struct {
	Block
	width, calls int
	inputs       [][]byte
}

func (b *decryptFixtureBlock) Decrypt(dst, src []byte) {
	if len(src) != b.width || len(dst) != b.width {
		panic("expected full blocks")
	}
	b.calls++
	b.inputs = append(b.inputs, bytes.Clone(src))
	for i, value := range src {
		dst[i] = value ^ 0xff
	}
}

func invokeCBCDecrypt(x *cbcDecrypter, dst, src []byte) (raised any) {
	defer func() { raised = recover() }()
	x.CryptBlocks(dst, src)
	return
}

func TestGoLeanCBCDecrypt(t *testing.T) {
	dir := os.Getenv("GOLEAN_CBC_DECRYPT")
	input, err := os.Create(filepath.Join(dir, "input"))
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	output, err := os.Create(filepath.Join(dir, "output"))
	if err != nil {
		t.Fatal(err)
	}
	defer output.Close()
	wire, expected := bufio.NewWriter(input), bufio.NewWriter(output)
	number := func(data []byte) *big.Int { return new(big.Int).SetBytes(data) }
	aesBlock, err := aes.New(make([]byte, 16))
	if err != nil {
		t.Fatal(err)
	}
	record := func(iv, source []byte, profile int) {
		t.Helper()
		width := len(iv)
		size := len(source) + 2
		if profile == 1 || profile == 3 {
			size = len(source)
		}
		if profile == 2 {
			size = len(source) - 1
		}
		dst, src := bytes.Repeat([]byte{0xa5}, size), bytes.Clone(source)
		switch profile {
		case 1:
			dst = src
		case 3:
			backing := append(src, 0xa5)
			src, dst = backing[:len(source)], backing[1:]
		}
		spy := &decryptFixtureBlock{width: width}
		var block Block = spy
		if profile == 4 {
			block = aesBlock
		}
		x := (*cbcDecrypter)(&cbc{b: block, blockSize: width, iv: bytes.Clone(iv), tmp: bytes.Repeat([]byte{0x5a}, width)})
		oldIV, oldTmp := x.iv, x.tmp
		want, final := bytes.Clone(dst), bytes.Clone(iv)
		tmp := bytes.Clone(x.tmp)
		var message string
		switch {
		case len(src)%width != 0:
			message = "crypto/cipher: input not full blocks"
		case size < len(src):
			message = "crypto/cipher: output smaller than input"
		case profile == 3 && len(src) > 1:
			message = "crypto/cipher: invalid buffer overlap"
		case profile == 4:
			message = "crypto/cipher: internal error: generic CBC used with AES"
		default:
			for i, value := range source {
				j := i % width
				want[i] = final[j] ^ value ^ 0xff
				final[j] = value
			}
		}
		if message == "" && len(src) > 0 {
			tmp = iv
		}
		raised := invokeCBCDecrypt(x, dst, src)
		if (message == "" && raised != nil) || (message != "" && raised != message) ||
			!bytes.Equal(dst, want) || !bytes.Equal(x.iv, final) || !bytes.Equal(x.tmp, tmp) ||
			(profile != 1 && !bytes.Equal(src, source)) {
			t.Fatalf("width %d length %d profile %d: unexpected output, IV or panic %v", width, len(src), profile, raised)
		}
		overlap, aes := 0, 0
		if profile == 3 && len(src) > 1 {
			overlap = 1
		}
		if profile == 4 {
			aes = 1
		}
		fmt.Fprintln(wire, width, number(iv), len(source), number(source), size, overlap, aes)
		if message == "" {
			if spy.calls != len(src)/width {
				t.Fatal("wrong decryption call count")
			}
			for i, got := range spy.inputs {
				end := len(source) - i*width
				if !bytes.Equal(got, source[end-width:end]) {
					t.Fatalf("callback %d did not receive original ciphertext in reverse order", i)
				}
			}
			if len(src) != 0 && (&x.iv[0] != &oldTmp[0] || &x.tmp[0] != &oldIV[0]) {
				t.Fatal("IV and scratch backing storage were not swapped")
			}
			fmt.Fprintln(expected, number(want), number(final), number(tmp))
		} else {
			if spy.calls != 0 {
				t.Fatal("decrypted before validation")
			}
			fmt.Fprintln(expected, message)
		}
	}
	for width := 1; width <= 16; width += 15 {
		for _, size := range []int{width, width * 2, width*2 + 1} {
			for profile := range 2 {
				record(make([]byte, width), make([]byte, size), profile)
			}
		}
	}
	record(make([]byte, 16), nil, 0)
	record(make([]byte, 16), nil, 4)
	record(make([]byte, 16), make([]byte, 16), 2)
	record(make([]byte, 16), make([]byte, 16), 3)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			iv := make([]byte, 1+random.Intn(16))
			source := make([]byte, (1+random.Intn(4))*len(iv)+(i/4)%2)
			random.Read(iv)
			random.Read(source)
			record(iv, source, i%4)
		}
	}
	if err := wire.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := expected.Flush(); err != nil {
		t.Fatal(err)
	}
}
