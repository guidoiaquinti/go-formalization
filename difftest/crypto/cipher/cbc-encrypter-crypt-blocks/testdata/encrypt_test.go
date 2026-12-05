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

type encryptFixtureBlock struct {
	Block
	width, calls int
}

func (b *encryptFixtureBlock) Encrypt(dst, src []byte) {
	if len(src) != b.width || len(dst) != b.width || &dst[0] != &src[0] {
		panic("expected in-place block encryption")
	}
	b.calls++
	for i, value := range src {
		dst[i] = value ^ 0xff
	}
}

func invokeCBCEncrypt(x *cbcEncrypter, dst, src []byte) (raised any) {
	defer func() { raised = recover() }()
	x.CryptBlocks(dst, src)
	return
}

func TestGoLeanCBCEncrypt(t *testing.T) {
	dir := os.Getenv("GOLEAN_CBC_ENCRYPT")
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
		spy := &encryptFixtureBlock{width: width}
		var block Block = spy
		if profile == 4 {
			block = aesBlock
		}
		x := (*cbcEncrypter)(&cbc{b: block, blockSize: width, iv: bytes.Clone(iv)})
		want, final := bytes.Clone(dst), bytes.Clone(iv)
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
				final[j] ^= value ^ 0xff
				want[i] = final[j]
			}
		}
		raised := invokeCBCEncrypt(x, dst, src)
		if (message == "" && raised != nil) || (message != "" && raised != message) ||
			!bytes.Equal(dst, want) || !bytes.Equal(x.iv, final) ||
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
				t.Fatal("wrong encryption call count")
			}
			fmt.Fprintln(expected, number(want), number(final))
		} else {
			if spy.calls != 0 {
				t.Fatal("encrypted before validation")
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
