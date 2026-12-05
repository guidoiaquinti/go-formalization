package hex

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
)

func decodeReference(src []byte, limit int) (decoded []byte, status string) {
	const alphabet = "0123456789abcdef"
	var upper byte
	for i, b := range src {
		folded := b
		if 'A' <= b && b <= 'F' {
			folded += 'a' - 'A'
		}
		nibble := strings.IndexByte(alphabet, folded)
		if nibble < 0 {
			return decoded, fmt.Sprintf("invalid:%d", b)
		}
		if i%2 == 0 {
			upper = byte(nibble) * 16
		} else {
			if len(decoded) == limit {
				return decoded, "panic"
			}
			decoded = append(decoded, upper+byte(nibble))
		}
	}
	if len(src)%2 != 0 {
		return decoded, "length"
	}
	return decoded, "ok"
}

func decodeError(err error) string {
	switch err {
	case nil:
		return "ok"
	case ErrLength:
		return "length"
	default:
		if b, ok := err.(InvalidByteError); ok {
			return fmt.Sprintf("invalid:%d", b)
		}
		return "unexpected error: " + err.Error()
	}
}

func allowDecodePanic(dst, src []byte) (status string, count int) {
	defer func() {
		if recover() != nil {
			status = "panic"
		}
	}()
	n, err := Decode(dst, src)
	return decodeError(err), n
}

func decodeCSV(data []byte) string {
	parts := make([]string, len(data))
	for i, b := range data {
		parts[i] = strconv.Itoa(int(b))
	}
	return strings.Join(parts, ",")
}

func TestGoLeanHexDecoding(t *testing.T) {
	var rows strings.Builder
	add := func(src []byte, limit, prefix, capacity int, nilPrefix bool) {
		t.Helper()
		written, status := decodeReference(src, limit)
		want := bytes.Repeat([]byte{126}, limit+1)
		copy(want, written)
		actual := bytes.Repeat([]byte{126}, limit+1)
		gotStatus, gotCount := allowDecodePanic(actual[:limit], src)
		if gotStatus != status || status != "panic" && gotCount != len(written) || !bytes.Equal(actual, want) {
			t.Fatalf("Decode(%x, len %d): got %s, %d, %x; want %s, %d, %x",
				src, limit, gotStatus, gotCount, actual, status, len(written), want)
		}

		slots := len(src) / 2
		decoded, fullStatus := decodeReference(src, slots)
		old := bytes.Repeat([]byte{127}, capacity)
		if !nilPrefix && capacity == 0 {
			old = make([]byte, 0)
		}
		if nilPrefix {
			old = nil
		}
		for i := range prefix {
			old[i] = 125
		}
		reuse := prefix+slots <= capacity
		var copyOld []byte
		if capacity > 0 {
			copyOld = bytes.Clone(old)
		}
		wantAppend := append(bytes.Repeat([]byte{125}, prefix), decoded...)
		appended, appendErr := AppendDecode(old[:prefix], src)
		if decodeError(appendErr) != fullStatus || !bytes.Equal(appended, wantAppend) ||
			(appended == nil) != (nilPrefix && slots == 0) || cap(appended) < prefix+slots {
			t.Fatalf("AppendDecode(%x, prefix %d, cap %d): got %x %v, want %x %s", src, prefix,
				capacity, appended, appendErr, wantAppend, fullStatus)
		}
		if capacity > 0 {
			if (&appended[:cap(appended)][0] == &old[0]) != reuse {
				t.Fatalf("AppendDecode(%x): wrong backing reuse", src)
			}
			if reuse {
				copy(copyOld[prefix:], decoded)
			}
			if !bytes.Equal(old, copyOld) {
				t.Fatalf("AppendDecode(%x): old backing = %x, want %x", src, old, copyOld)
			}
		}

		str, strErr := DecodeString(string(src))
		if decodeError(strErr) != fullStatus || !bytes.Equal(str, decoded) || cap(str) != slots || str == nil {
			t.Fatalf("DecodeString(%x): got %x %v cap %d, want %x %s cap %d",
				src, str, strErr, cap(str), decoded, fullStatus, slots)
		}
		fmt.Fprintf(&rows, "0 %d %d %d", limit, prefix, capacity)
		for _, b := range src {
			fmt.Fprintf(&rows, " %d", b)
		}
		reuseBit := 0
		if reuse {
			reuseBit = 1
		}
		fmt.Fprintf(&rows, "|%d|%s|%s|%d|%s|%s|%d|%s|%s\n", len(written), status, decodeCSV(want[:limit]),
			reuseBit, fullStatus, decodeCSV(wantAppend), slots, fullStatus, decodeCSV(decoded))
	}

	add(nil, 0, 0, 0, true)
	for a := range 256 {
		add([]byte{byte(a)}, a%2, a%3, a%3+a%2, false)
		for b := range 256 {
			prefix := (a + b) % 3
			add([]byte{byte(a), byte(b)}, (a+b)%3, prefix, prefix+(a+b)%3, false)
		}
	}
	for i, src := range []string{"", "0a", "0az", "0aF", "0azZ", "0a1?", "0aff", "ff0a", "0a00?", "0a00a", "a?", "zz", "123456"} {
		prefix := i % 3
		add([]byte(src), i%4, prefix, prefix+i%4, false)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			const alphabet = "0123456789abcdefABCDEF"
			src := make([]byte, random.IntN(33))
			for j := range src {
				src[j] = alphabet[random.IntN(len(alphabet))]
			}
			if len(src) > 0 && random.IntN(2) == 0 {
				src[random.IntN(len(src))] = byte(random.Uint32())
			}
			prefix := random.IntN(4)
			add(src, random.IntN(len(src)/2+3), prefix, prefix+random.IntN(len(src)/2+3), false)
		}
	}
	for n := range 256 {
		b := byte(n)
		want := b
		if b < ' ' || b >= 127 {
			want = '.'
		}
		if got := toChar(b); got != want {
			t.Fatalf("toChar(%d) = %d, want %d", b, got, want)
		}
		fmt.Fprintf(&rows, "1 %d|%d\n", b, want)
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_HEX_DECODING_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
