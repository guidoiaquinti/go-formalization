package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"log"
	"math/rand/v2"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func render(data []byte) string {
	var row bytes.Buffer
	fmt.Fprint(&row, len(data))
	for _, b := range data {
		fmt.Fprintf(&row, " %d", b)
	}
	return row.String()
}

func failure(err error) string {
	if err == nil {
		return "-"
	}
	if offset, ok := err.(base64.CorruptInputError); ok {
		return strconv.FormatInt(int64(offset), 10)
	}
	log.Fatalf("unexpected error type %T", err)
	return ""
}

func main() {
	encodings := []*base64.Encoding{base64.StdEncoding, base64.RawStdEncoding, base64.StdEncoding.Strict(), base64.RawStdEncoding.Strict()}
	var input bytes.Buffer
	var expected []string
	observe := func(id int, source, prefix []byte, extra int) {
		enc := encodings[id]
		dst := bytes.Repeat([]byte{165}, enc.DecodedLen(len(source))+extra)
		originalPrefix := bytes.Clone(prefix)
		n, err := enc.Decode(dst, source)
		str, strErr := enc.DecodeString(string(source))
		appended, appendErr := enc.AppendDecode(prefix, source)
		if !bytes.Equal(dst[:n], str) || !bytes.Equal(appended, append(originalPrefix, str...)) ||
			failure(err) != failure(strErr) || failure(err) != failure(appendErr) {
			log.Fatalf("variant %d source %x: decode entry points disagree", id, source)
		}
		fmt.Fprintf(&input, "%d %d %d %d", strconv.IntSize/64, id, len(dst), len(prefix))
		for _, data := range [][]byte{prefix, source} {
			for _, b := range data {
				fmt.Fprintf(&input, " %d", b)
			}
		}
		input.WriteByte('\n')
		expected = append(expected, fmt.Sprintf("%d %s %s / %s %s / %s %s",
			n, failure(err), render(dst), failure(strErr), render(str), failure(appendErr), render(appended)))
	}
	for i := range encodings {
		for _, source := range []string{"", "A", "AA", "AAA", "AAAA", "AAAAAAAA", "AAAAAAAAAAAA", "AA=\r=", "AB==", "AAB=", "AAAAAAAAAAB=", "AA==!", "\r\nAAAA", "AAAAAAAA!", "AAAAAA==AAAA"} {
			observe(i, []byte(source), []byte{0xff, 0}, 4)
			observe(i, []byte(source), nil, 0)
		}
	}
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/=\r\n!"
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for j := range 17000 {
			id := random.IntN(len(encodings))
			source := make([]byte, j%41)
			for i := range source {
				if j%3 != 0 {
					source[i] = alphabet[random.IntN(len(alphabet))]
				} else {
					source[i] = byte(random.Uint32())
				}
			}
			if j%5 == 0 {
				source = []byte(encodings[id].EncodeToString(source))
			}
			prefix := make([]byte, j%5, j%5+16*(j%2))
			observe(id, source, prefix, j%5)
		}
	}
	for i, got := range check.LeanRows("godiff-base64-decode", len(expected), &input) {
		if got != expected[i] {
			log.Fatalf("row %d: Lean=%q Go=%q", i, got, expected[i])
		}
	}
	fmt.Printf("Matched %d Base64 decoding profiles per declaration\n", len(expected))
}
