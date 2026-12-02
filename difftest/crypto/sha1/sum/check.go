package main

import (
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"log"
	"math/rand"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	data []byte
	want [sha1.Size]byte
}

func fixtures() []fixture {
	vectors := []struct{ message, digest string }{
		{"", "da39a3ee5e6b4b0d3255bfef95601890afd80709"},
		{"abc", "a9993e364706816aba3e25717850c26c9cd0d89d"},
		{"ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789", "761c457bf73b14d27e9e9265c46f4b4dda11f940"},
		{strings.Repeat("1234567890", 8), "50abf5706a150990a08b2c5ea40fa0e585554732"},
	}
	rows := []fixture{{nil, [sha1.Size]byte{0xda, 0x39, 0xa3, 0xee, 0x5e, 0x6b, 0x4b, 0x0d, 0x32, 0x55, 0xbf, 0xef, 0x95, 0x60, 0x18, 0x90, 0xaf, 0xd8, 0x07, 0x09}}}
	for _, v := range vectors {
		digest, err := hex.DecodeString(v.digest)
		if err != nil {
			log.Fatal(err)
		}
		rows = append(rows, fixture{[]byte(v.message), [sha1.Size]byte(digest)})
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		stream := sha1.New()
		for i := range 17000 {
			data := make([]byte, i%131)
			if _, err := random.Read(data); err != nil {
				log.Fatal(err)
			}
			stream.Reset()
			split := len(data) / 2
			stream.Write(data[:split])
			stream.Write(data[split:])
			rows = append(rows, fixture{data, [sha1.Size]byte(stream.Sum(nil))})
		}
	}
	return rows
}

func main() {
	rows := fixtures()
	var wire bytes.Buffer
	for i, row := range rows {
		if got := sha1.Sum(row.data); got != row.want {
			log.Fatalf("row %d input %x: Go got %x, want %x", i, row.data, got, row.want)
		}
		wire.WriteString(hex.EncodeToString(row.data))
		wire.WriteByte('\n')
	}
	for i, got := range check.LeanRows("godiff-sha1-sum", len(rows), &wire) {
		var octets [sha1.Size]string
		for j, b := range rows[i].want {
			octets[j] = strconv.Itoa(int(b))
		}
		if want := strings.Join(octets[:], ","); got != want {
			log.Fatalf("row %d input %x: Lean %q, want %q", i, rows[i].data, got, want)
		}
	}
	fmt.Printf("%d Go and Lean SHA-1 checksums matched\n", len(rows))
}
