package main

import (
	"bytes"
	"crypto/cipher"
	"encoding/binary"
	"fmt"
	"log"
	"math/big"
	"math/rand"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
	"github.com/guidoiaquinti/go-formalization/difftest/internal/gcmref"
)

type fixtureBlock struct {
	cipher.Block
	tweak byte
}

func (fixtureBlock) BlockSize() int            { return 16 }
func (b fixtureBlock) Encrypt(dst, src []byte) { copy(dst[:16], src[:16]); dst[0] ^= b.tweak }

func invoke(a cipher.AEAD, dst, nonce, framed, aad []byte) (out []byte, err error, raised any) {
	defer func() { raised = recover() }()
	out, err = a.Open(dst, nonce, framed, aad)
	return
}

func run() error {
	var wire bytes.Buffer
	var expected []string
	record := func(profile, nonceSize, tagSize int, plaintext []byte, tweak byte) error {
		var a cipher.AEAD
		var err error
		if nonceSize == 12 {
			a, err = cipher.NewGCMWithTagSize(fixtureBlock{tweak: tweak}, tagSize)
		} else {
			a, err = cipher.NewGCMWithNonceSize(fixtureBlock{tweak: tweak}, nonceSize)
		}
		if err != nil {
			return err
		}
		size := len(plaintext)
		aad := []byte{0x42}
		nonce := bytes.Repeat([]byte{0x37}, nonceSize)
		hashKey := [16]byte{tweak}
		var j0 [16]byte
		if nonceSize == 12 {
			copy(j0[:12], nonce)
			j0[15] = 1
		} else {
			var lengths [16]byte
			binary.BigEndian.PutUint64(lengths[8:], uint64(nonceSize)*8)
			j0 = gcmref.Hash(hashKey, [][]byte{nonce, lengths[:]})
		}
		framed := bytes.Clone(plaintext)
		for i := range framed {
			word := j0
			binary.BigEndian.PutUint32(word[12:], binary.BigEndian.Uint32(j0[12:])+uint32(1+i/16))
			word[0] ^= tweak
			framed[i] ^= word[i%16]
		}
		var lengths [16]byte
		binary.BigEndian.PutUint64(lengths[:8], uint64(len(aad))*8)
		binary.BigEndian.PutUint64(lengths[8:], uint64(size)*8)
		tag := gcmref.Hash(hashKey, [][]byte{aad, framed, lengths[:]})
		j0[0] ^= tweak
		for i := range tag {
			tag[i] ^= j0[i]
		}
		framed = append(framed, tag[:tagSize]...)
		backing := bytes.Repeat([]byte{0xa5}, len(framed)+2)
		dst := backing[:1]
		switch profile {
		case 0:
			dst = dst[:1:1]
		case 1, 2, 4, 5:
			copy(backing[1:], framed)
			framed = backing[1 : 1+len(framed)]
			if profile == 2 || profile == 4 {
				dst = backing[:2]
			}
			if profile == 4 {
				nonce = nil
			}
			if profile == 5 {
				framed[len(framed)-1] ^= 1
			}
		case 3:
			backing[1] = 0x42
			aad = backing[1:2]
		case 6:
			framed = framed[:tagSize-1]
		}
		before := bytes.Clone(backing)
		fmt.Fprintln(&wire, profile, len(framed), new(big.Int).SetBytes(framed), nonceSize, tagSize, tweak)
		out, gotErr, raised := invoke(a, dst, nonce, framed, aad)
		var wantPanic string
		switch profile {
		case 2:
			wantPanic = "crypto/cipher: invalid buffer overlap of output and input"
		case 3:
			wantPanic = "crypto/cipher: invalid buffer overlap of output and additional data"
		case 4:
			wantPanic = "crypto/cipher: incorrect nonce length given to GCM"
		}
		switch {
		case wantPanic != "":
			if raised != wantPanic || gotErr != nil || out != nil || !bytes.Equal(backing, before) {
				return fmt.Errorf("profile %d: unexpected panic or mutation %v", profile, raised)
			}
			expected = append(expected, wantPanic)
		case profile >= 5:
			cleared := 0
			if profile == 5 {
				cleared = size
				clear(before[1 : 1+size])
			}
			if raised != nil || out != nil || gotErr == nil || gotErr.Error() != "cipher: message authentication failed" ||
				!bytes.Equal(backing, before) {
				return fmt.Errorf("profile %d: unexpected authentication outcome or buffer write: %v %v", profile, gotErr, raised)
			}
			expected = append(expected, fmt.Sprintf("rejected %d true", cleared))
		default:
			want := append([]byte{0xa5}, plaintext...)
			if raised != nil || gotErr != nil || !bytes.Equal(out, want) ||
				(profile == 1 && &out[0] != &backing[0]) || (profile == 0 && size != 0 && &out[0] == &backing[0]) {
				return fmt.Errorf("profile %d: got %x, error %v, panic %v, want %x", profile, out, gotErr, raised, want)
			}
			expected = append(expected, new(big.Int).SetBytes(want).String())
		}
		return nil
	}
	for _, size := range []int{0, 1, 15, 16, 17, 32, 33} {
		for profile := range 7 {
			if size == 0 && (profile == 2 || profile == 3) {
				continue
			}
			if err := record(profile, 12, 12, make([]byte, size), 0x80); err != nil {
				return err
			}
			if err := record(profile, 13, 16, make([]byte, size), 0x80); err != nil {
				return err
			}
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			plaintext := make([]byte, 1+random.Intn(80))
			random.Read(plaintext)
			if err := record(i%7, 12, 12+random.Intn(5), plaintext, byte(i%2)*0x80); err != nil {
				return fmt.Errorf("seed %d row %d: %w", seed, i, err)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-gcm-fallback-open", len(expected), &wire) {
		if got != expected[i] {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean fallback GCM Open profiles matched\n", len(expected))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
