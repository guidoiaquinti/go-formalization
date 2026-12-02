package main

import (
	"bytes"
	"crypto/md5"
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
	want [md5.Size]byte
}

func fixtures() []fixture {
	vectors := []struct{ message, digest string }{
		{"", "d41d8cd98f00b204e9800998ecf8427e"},
		{"abc", "900150983cd24fb0d6963f7d28e17f72"},
		{"ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789", "d174ab98d277d9f5a5611c2c9f419d9f"},
		{strings.Repeat("1234567890", 8), "57edf4a22be3c955ac49da2e2107b67a"},
	}
	rows := []fixture{{nil, [md5.Size]byte{0xd4, 0x1d, 0x8c, 0xd9, 0x8f, 0, 0xb2, 4, 0xe9, 0x80, 9, 0x98, 0xec, 0xf8, 0x42, 0x7e}}}
	for _, v := range vectors {
		digest, err := hex.DecodeString(v.digest)
		if err != nil {
			log.Fatal(err)
		}
		rows = append(rows, fixture{[]byte(v.message), [md5.Size]byte(digest)})
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		stream := md5.New()
		for i := range 17000 {
			data := make([]byte, i%131)
			if _, err := random.Read(data); err != nil {
				log.Fatal(err)
			}
			stream.Reset()
			split := len(data) / 2
			stream.Write(data[:split])
			stream.Write(data[split:])
			rows = append(rows, fixture{data, [md5.Size]byte(stream.Sum(nil))})
		}
	}
	return rows
}

func main() {
	rows := fixtures()
	var wire bytes.Buffer
	for i, row := range rows {
		if got := md5.Sum(row.data); got != row.want {
			log.Fatalf("row %d input %x: Go got %x, want %x", i, row.data, got, row.want)
		}
		wire.WriteString(hex.EncodeToString(row.data))
		wire.WriteByte('\n')
	}
	for i, got := range check.LeanRows("godiff-md5-sum", len(rows), &wire) {
		var octets [md5.Size]string
		for j, b := range rows[i].want {
			octets[j] = strconv.Itoa(int(b))
		}
		if want := strings.Join(octets[:], ","); got != want {
			log.Fatalf("row %d input %x: Lean %q, want %q", i, rows[i].data, got, want)
		}
	}
	fmt.Printf("%d Go and Lean MD5 checksums matched\n", len(rows))
}
