package base32

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanBase32Decode(t *testing.T) {
	encodings := []*Encoding{StdEncoding, StdEncoding.WithPadding(NoPadding), HexEncoding, HexEncoding.WithPadding(NoPadding)}
	// Pin the observed behavior for the trailing-input contract finding.
	for _, input := range []string{"MY======!", "MY======!!"} {
		if got, err := StdEncoding.DecodeString(input); string(got) != "f" || err != nil {
			t.Fatalf("DecodeString(%q)=(%q,%v), want pinned behavior (f,nil)", input, got, err)
		}
	}
	if got, err := StdEncoding.DecodeString("MY======!!!"); len(got) != 0 || err != CorruptInputError(2) {
		t.Fatalf("three trailing bytes: got (%q,%v), want pinned corruption offset 2", got, err)
	}
	var rows strings.Builder
	render := func(data []byte, err error) {
		code := "-"
		if err != nil {
			offset, ok := err.(CorruptInputError)
			if !ok {
				t.Fatalf("unexpected error type %T", err)
			}
			code = strconv.FormatInt(int64(offset), 10)
		}
		fmt.Fprintf(&rows, "%s %d", code, len(data))
		for _, b := range data {
			fmt.Fprintf(&rows, " %d", b)
		}
	}
	observe := func(id int, source, prefix []byte) {
		enc := encodings[id]
		clean := make([]byte, 0, len(source))
		for _, b := range source {
			if b != '\r' && b != '\n' {
				clean = append(clean, b)
			}
		}
		destination := bytes.Repeat([]byte{165}, len(source)+2)
		n, end, coreErr := enc.decode(destination, clean)
		core := bytes.Clone(destination[:n])
		if !bytes.Equal(destination[n:], bytes.Repeat([]byte{165}, len(destination)-n)) {
			t.Fatalf("private decode modified the unreported destination: %x", source)
		}
		m, publicErr := enc.Decode(destination, source)
		public := destination[:m]
		str, strErr := enc.DecodeString(string(source))
		appended, appendErr := enc.AppendDecode(prefix, source)
		if !bytes.Equal(core, public) || !bytes.Equal(public, str) ||
			!bytes.Equal(appended, append(bytes.Clone(prefix), str...)) ||
			coreErr != publicErr || publicErr != strErr || strErr != appendErr {
			t.Fatalf("variant %d source %x: decode entry points disagree", id, source)
		}
		fmt.Fprintf(&rows, "%d %d", id, len(prefix))
		for _, data := range [][]byte{prefix, source} {
			for _, b := range data {
				fmt.Fprintf(&rows, " %d", b)
			}
		}
		fmt.Fprintf(&rows, "|%t ", end)
		render(core, coreErr)
		rows.WriteString(" / ")
		render(public, publicErr)
		rows.WriteString(" / ")
		render(str, strErr)
		rows.WriteString(" / ")
		render(appended, appendErr)
		rows.WriteByte('\n')
	}
	for i := range encodings {
		for _, source := range []string{"", "A", "AA", "AAA", "AAAA", "AAAAA", "AAAAAA", "AAAAAAA", "AAAAAAAA",
			"MY======", "MY====", "MY======!", "MY===X==", "M\rY==\n====", "AAA=====", "AAAAAA==",
			"AAAAAAAAAAAAAAAA", "00000000", "00======"} {
			observe(i, []byte(source), []byte{0xff, 0})
		}
	}
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789=\r\n!\xff"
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
			observe(id, source, make([]byte, j%7, j%7+16*(j%2)))
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_BASE32_DECODE_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
