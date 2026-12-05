package main

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"log"
	"math/rand/v2"
	"runtime"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func encode(dst, src []byte) (count int, panicked bool) {
	defer func() { panicked = recover() != nil }()
	return hex.Encode(dst, src), false
}

func specification(src []byte) string {
	var out strings.Builder
	for _, b := range src {
		if b < 16 {
			out.WriteByte('0')
		}
		out.WriteString(strconv.FormatUint(uint64(b), 16))
	}
	return out.String()
}

func render(value []byte) string {
	var out strings.Builder
	for i, b := range value {
		if i != 0 {
			out.WriteByte(',')
		}
		out.WriteString(strconv.Itoa(int(b)))
	}
	return out.String()
}

func main() {
	var input strings.Builder
	var expected []string
	add := func(src []byte, length, prefixLength, capacity int) {
		want := specification(src)
		dst := bytes.Repeat([]byte{126}, length+3)
		wantDst := bytes.Clone(dst)
		copy(wantDst[:length], want)
		count, panicked := encode(dst[:length], src)
		if panicked != (length < len(want)) || !panicked && count != len(want) || !bytes.Equal(dst, wantDst) {
			log.Fatalf("Encode src=%x width=%d: count=%d panic=%t bytes=%x, expected bytes=%x", src, length, count, panicked, dst, wantDst)
		}

		var backing []byte
		if capacity != 0 {
			backing = make([]byte, capacity)
			for i := range backing {
				backing[i] = byte(i + 125)
			}
		}
		wantBacking := bytes.Clone(backing)
		wantAppend := string(backing[:prefixLength]) + want
		got := hex.AppendEncode(backing[:prefixLength], src)
		reuse := len(wantAppend) <= capacity
		if string(got) != wantAppend || (got == nil) != (capacity == 0 && len(src) == 0) {
			log.Fatalf("AppendEncode src=%x len=%d cap=%d: got %x nil=%t, want %x", src, prefixLength, capacity, got, got == nil, wantAppend)
		}
		if len(got) > 0 && capacity > 0 && (&got[0] == &backing[0]) != reuse {
			log.Fatalf("AppendEncode src=%x len=%d cap=%d: reuse differs from available capacity", src, prefixLength, capacity)
		}
		if reuse {
			copy(wantBacking[prefixLength:], want)
		}
		if !bytes.Equal(backing, wantBacking) || cap(got) < len(got) || reuse && cap(got) != capacity {
			log.Fatalf("AppendEncode changed original or spare backing incorrectly, src=%x len=%d cap=%d", src, prefixLength, capacity)
		}
		if gotString := hex.EncodeToString(src); gotString != want {
			log.Fatalf("EncodeToString(%x) = %q, want %q", src, gotString, want)
		}

		fmt.Fprintf(&input, "0 %d %d %d", length, prefixLength, capacity)
		for _, b := range src {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
		size := "panic"
		if !panicked {
			size = strconv.Itoa(len(want))
		}
		reuseFlag := 0
		if reuse {
			reuseFlag = 1
		}
		expected = append(expected, fmt.Sprintf("%s|%s|%d|%s|%s|%s", size, render(wantDst[:length]), reuseFlag, render([]byte(wantAppend)), render(wantBacking), render([]byte(want))))
	}

	add(nil, 0, 0, 0)
	add([]byte{}, 3, 0, 7)
	for b := range 256 {
		for length := range 4 {
			add([]byte{byte(b)}, length, 2, length+2)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			src := make([]byte, random.IntN(33))
			for j := range src {
				src[j] = byte(random.Uint32())
			}
			prefix := random.IntN(9)
			add(src, random.IntN(2*len(src)+5), prefix, prefix+random.IntN(2*len(src)+5))
		}
	}
	const encodings = 52026
	for b := range 256 {
		value := strconv.FormatUint(uint64(b), 16)
		want := "encoding/hex: invalid byte: U+" + strings.Repeat("0", 4-len(value)) + strings.ToUpper(value)
		if 32 <= b && b <= 126 || 161 <= b && b != 173 {
			want += " '" + string(rune(b)) + "'"
		}
		if got := hex.InvalidByteError(b).Error(); got != want {
			log.Fatalf("InvalidByteError(%d).Error() = %q, want %q", b, got, want)
		}
		fmt.Fprintf(&input, "1 %d\n", b)
		expected = append(expected, want)
	}
	for i, got := range check.LeanRows("godiff-hex-encoding", encodings+256, strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("row %d: Lean = %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%s/%s: %d profiles per encoding declaration and 256 InvalidByteError.Error cases agreed\n", runtime.GOOS, runtime.GOARCH, encodings)
}
