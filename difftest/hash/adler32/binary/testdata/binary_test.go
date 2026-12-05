package adler32

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
	"unsafe"
)

type binaryProfile struct {
	present bool
	word    uint32
	length  int
	backing []byte
	frame   []byte
}

func textBytes(data []byte) string {
	var out strings.Builder
	for i, b := range data {
		if i != 0 {
			out.WriteByte(',')
		}
		fmt.Fprint(&out, b)
	}
	return out.String()
}

func runBinary(f func() string) (result string) {
	defer func() {
		if recover() != nil {
			result = "panic"
		}
	}()
	return f()
}

func payload(word uint32) []byte {
	const radix = 256
	return []byte{byte(word / (radix * radix * radix)), byte(word / (radix * radix)), byte(word / radix), byte(word)}
}

func checkSlice(t *testing.T, name string, p binaryProfile, f func([]byte) ([]byte, error), header []byte) string {
	t.Helper()
	array := make([]byte, len(p.backing))
	copy(array, p.backing)
	wantBacking := bytes.Clone(p.backing)
	if p.length+len(header) <= len(array) {
		copy(wantBacking[p.length:], header)
	}
	suffix := append(bytes.Clone(header), payload(p.word)...)
	wantReuse := p.present && p.length+len(suffix) <= len(array)
	if wantReuse {
		copy(wantBacking[p.length:], suffix)
	}
	reused := false
	got := runBinary(func() string {
		out, err := f(array[:p.length])
		if err != nil {
			t.Fatalf("%s returned %v", name, err)
		}
		reused = len(array) != 0 && unsafe.SliceData(out) == unsafe.SliceData(array)
		return textBytes(out)
	})
	want := "panic"
	if p.present {
		want = textBytes(append(bytes.Clone(p.backing[:p.length]), suffix...))
	}
	if got != want || reused != wantReuse || !bytes.Equal(array, wantBacking) {
		t.Fatalf("%s(%+v) returned %q reused=%v backing=%x, want %q reused=%v backing=%x",
			name, p, got, reused, array, want, wantReuse, wantBacking)
	}
	flag := 0
	if reused {
		flag = 1
	}
	return fmt.Sprintf("%s:%s:%d", got, textBytes(array), flag)
}

func verifyBinary(t *testing.T, rows *strings.Builder, p binaryProfile) {
	t.Helper()
	state := digest(p.word)
	var receiver *digest
	if p.present {
		receiver = &state
	}
	const header = "adl\x01"
	appended := checkSlice(t, "AppendBinary", p, receiver.AppendBinary, []byte(header))
	summed := checkSlice(t, "Sum", p, func(in []byte) ([]byte, error) { return receiver.Sum(in), nil }, nil)

	marshaled := runBinary(func() string {
		out, err := receiver.MarshalBinary()
		if err != nil {
			t.Fatalf("MarshalBinary returned %v", err)
		}
		return textBytes(out)
	})
	wantMarshal := "panic"
	if p.present {
		wantMarshal = textBytes(append([]byte(header), payload(p.word)...))
	}
	if marshaled != wantMarshal {
		t.Fatalf("MarshalBinary(%+v)=%q, want %q", p, marshaled, wantMarshal)
	}

	cloned := runBinary(func() string {
		copyHash, err := receiver.Clone()
		copyDigest, ok := copyHash.(*digest)
		if err != nil || !ok || copyDigest == nil || copyDigest == receiver || *copyDigest != state {
			t.Fatalf("Clone(%+v) returned wrong state, identity or type", p)
		}
		observed := strconv.FormatUint(uint64(*copyDigest), 10)
		*copyDigest ^= 0xffffffff
		if state != digest(p.word) {
			t.Fatal("changing the clone changed the original")
		}
		return fmt.Sprintf("%s:%t:%d", observed, copyDigest != receiver, state)
	})
	wantClone := "panic"
	if p.present {
		wantClone = fmt.Sprintf("%d:true:%d", p.word, p.word)
	}
	if cloned != wantClone || state != digest(p.word) {
		t.Fatalf("receiver changed or Clone(%+v)=%q, want %q", p, cloned, wantClone)
	}

	a, aok := New().(*digest)
	b, bok := New().(*digest)
	if !aok || !bok || a == nil || b == nil || a == b || *a != 1 || *b != 1 {
		t.Fatal("New did not return fresh *digest allocations initialized to 1")
	}
	first, second := *a, *b
	*a = 0
	if *b != 1 {
		t.Fatal("New digests share storage")
	}

	before := bytes.Clone(p.frame)
	gotParse := runBinary(func() string {
		err := receiver.UnmarshalBinary(p.frame)
		if err == nil && receiver != nil {
			return strconv.FormatUint(uint64(state), 10)
		}
		if err == nil {
			return "unexpected nil"
		}
		switch err.Error() {
		case "hash/adler32: invalid hash state identifier":
			return "identifier"
		case "hash/adler32: invalid hash state size":
			return "length"
		default:
			return err.Error()
		}
	})
	wantParse := "identifier"
	wantState := p.word
	if bytes.HasPrefix(before, []byte(header)) {
		switch {
		case len(before) != 8:
			wantParse = "length"
		case !p.present:
			wantParse = "panic"
		default:
			wantState = 0
			for _, b := range before[4:] {
				wantState = 256*wantState + uint32(b)
			}
			wantParse = strconv.FormatUint(uint64(wantState), 10)
		}
	}
	if gotParse != wantParse || state != digest(wantState) || !bytes.Equal(before, p.frame) {
		t.Fatalf("UnmarshalBinary(%+v)=%q word=%08x, want %q word=%08x", p, gotParse, state, wantParse, wantState)
	}

	present := 0
	if p.present {
		present = 1
	}
	fmt.Fprintf(rows, "%d %d %d %d", present, p.word, p.length, len(p.backing))
	for _, data := range [][]byte{p.backing, p.frame} {
		for _, b := range data {
			fmt.Fprintf(rows, " %d", b)
		}
	}
	fmt.Fprintf(rows, "|%s;%s;%s;%s;%s;%d:%d:%t:%d\n", appended, marshaled, gotParse, summed, cloned, first, second, a != b, *b)
}

func TestGoLeanAdler32Binary(t *testing.T) {
	var rows strings.Builder
	for _, present := range []bool{false, true} {
		for i, spare := range []int{0, 3, 4, 7, 8, 9} {
			frame := [][]byte{nil, []byte("adl"), []byte("bad\x01abcd"), []byte("adl\x01"), []byte("adl\x01\x80\x00\xff\x01"), []byte("adl\x01abcde")}[i]
			verifyBinary(t, &rows, binaryProfile{present, 0x80ff001a, 1, bytes.Repeat([]byte{0xe7}, 1+spare), frame})
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			prefix := random.IntN(9)
			backing := make([]byte, prefix+random.IntN(13))
			frame := make([]byte, random.IntN(13))
			for i := range backing {
				backing[i] = byte(random.Uint32())
			}
			for i := range frame {
				frame[i] = byte(random.Uint32())
			}
			if len(frame) >= 4 && random.IntN(2) == 0 {
				copy(frame, "adl\x01")
			}
			verifyBinary(t, &rows, binaryProfile{random.IntN(8) != 0, random.Uint32(), prefix, backing, frame})
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_ADLER32_BINARY_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
