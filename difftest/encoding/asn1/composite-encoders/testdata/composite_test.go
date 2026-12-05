package asn1

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type fixtureEncoder struct {
	id    int
	data  []byte
	trace *[]int
}

func (e fixtureEncoder) Len() int {
	*e.trace = append(*e.trace, 2*e.id)
	return len(e.data)
}

func (e fixtureEncoder) Encode(dst []byte) {
	*e.trace = append(*e.trace, 2*e.id+1)
	copy(dst, e.data)
}

func encoderRadix(n uint64) []byte {
	out := []byte{byte(n % 128)}
	for n /= 128; n != 0; n /= 128 {
		out = append(out, 128+byte(n%128))
	}
	slices.Reverse(out)
	return out
}

func fixtureTLV(header byte, tag uint64, size int) []byte {
	var out []byte
	if tag < 31 {
		out = append(out, header|byte(tag))
	} else {
		out = append(out, header|31)
		out = append(out, encoderRadix(tag)...)
	}
	if size < 128 {
		return append(out, byte(size))
	}
	var word [8]byte
	binary.BigEndian.PutUint64(word[:], uint64(size))
	i := 0
	for word[i] == 0 {
		i++
	}
	out = append(out, 0x80+byte(len(word)-i))
	return append(out, word[i:]...)
}

// DER specifies ordering of complete TLVs as though the shorter TLV
// were padded with zero octets. This is separate from the Go bytes.Compare path.
func paddedOctetCompare(a, b []byte) int {
	for i := range max(len(a), len(b)) {
		var aa, bb byte
		if i < len(a) {
			aa = a[i]
		}
		if i < len(b) {
			bb = b[i]
		}
		if aa != bb {
			return int(aa) - int(bb)
		}
	}
	return 0
}

func traceText(events []int) string {
	strs := make([]string, len(events))
	for i, event := range events {
		strs[i] = strconv.Itoa(event)
	}
	return strings.Join(strs, ",")
}

func compositeObservation(t *testing.T, e encoder, actual *[]int, wantLen, wantEncode []int, want []byte, extra int) string {
	t.Helper()
	*actual = (*actual)[:0]
	length := e.Len()
	if length != len(want) || !slices.Equal(*actual, wantLen) {
		t.Fatalf("%T.Len() = %d, trace=%v, want %d trace %v", e, length, *actual, len(want), wantLen)
	}
	lenTrace := traceText(*actual)
	*actual = (*actual)[:0]
	storage := bytes.Repeat([]byte{0xfa}, length+extra+2)
	dst := storage[1 : len(storage)-1]
	e.Encode(dst)
	if !bytes.Equal(dst[:length], want) || storage[0] != 0xfa || storage[len(storage)-1] != 0xfa ||
		!slices.Equal(*actual, wantEncode) {
		t.Fatalf("%T.Encode() = %x, trace=%v, want %x, trace=%v", e, dst, *actual, want, wantEncode)
	}
	for i, b := range dst[length:] {
		if b != 0xfa {
			t.Fatalf("%T changed spare destination byte %d", e, i)
		}
	}
	return fmt.Sprintf("%d:%s:%x:%s", length, lenTrace, dst, traceText(*actual))
}

func exerciseComposites(t *testing.T, rows *strings.Builder, children [][]byte, tag uint64, extra int) {
	t.Helper()
	var observed, lenTrace, multiTrace, setTrace []int
	components := make([]encoder, len(children))
	var body []byte
	for i, child := range children {
		components[i] = fixtureEncoder{i, child, &observed}
		lenTrace = append(lenTrace, 2*i)
		multiTrace = append(multiTrace, 2*i+1, 2*i)
		setTrace = append(setTrace, 2*i, 2*i+1)
		body = append(body, child...)
	}
	sorted := slices.Clone(children)
	slices.SortFunc(sorted, paddedOctetCompare)
	var expectedSet []byte
	for _, child := range sorted {
		expectedSet = append(expectedSet, child...)
	}
	header := fixtureTLV(0xa0, tag, len(body))
	tagged := &taggedEncoder{tag: fixtureEncoder{0, header, &observed}, body: fixtureEncoder{1, body, &observed}}
	tagBody := append(slices.Clone(header), body...)
	fmt.Fprintf(rows, "0 %d %d", extra, len(header))
	for _, b := range header {
		fmt.Fprintf(rows, " %d", b)
	}
	for _, child := range children {
		fmt.Fprintf(rows, " %d", len(child))
		for _, b := range child {
			fmt.Fprintf(rows, " %d", b)
		}
	}
	fmt.Fprintf(rows, "|%s|%s|%s\n",
		compositeObservation(t, multiEncoder(components), &observed, lenTrace, multiTrace, body, extra),
		compositeObservation(t, setEncoder(components), &observed, lenTrace, setTrace, expectedSet, extra),
		compositeObservation(t, tagged, &observed, []int{0, 2}, []int{1, 0, 3}, tagBody, extra))
}

func exerciseOIDEncoder(t *testing.T, rows *strings.Builder, arcs []int, extra int) {
	t.Helper()
	spec := encoderRadix(uint64(arcs[0])*40 + uint64(arcs[1]))
	for _, n := range arcs[2:] {
		spec = append(spec, encoderRadix(uint64(n))...)
	}
	e := oidEncoder(arcs)
	length := e.Len()
	storage := bytes.Repeat([]byte{0xfa}, length+extra+2)
	dst := storage[1 : len(storage)-1]
	e.Encode(dst)
	if length != len(spec) || !bytes.Equal(dst[:length], spec) || storage[0] != 0xfa || storage[len(storage)-1] != 0xfa {
		t.Fatalf("oidEncoder(%v) length=%d output=%x want guarded %x", arcs, length, storage, spec)
	}
	for _, b := range dst[length:] {
		if b != 0xfa {
			t.Fatal("OID encoder changed spare destination bytes")
		}
	}
	fmt.Fprintf(rows, "1 %d", extra)
	for _, n := range arcs {
		fmt.Fprintf(rows, " %d", n)
	}
	fmt.Fprintf(rows, "|%d:%x\n", length, dst)
}

func TestGoLeanASN1CompositeEncoders(t *testing.T) {
	var rows strings.Builder
	var counts [2]int
	composite := func(children [][]byte, tag uint64, extra int) {
		exerciseComposites(t, &rows, children, tag, extra)
		counts[0]++
	}
	oidCase := func(arcs []int, extra int) {
		exerciseOIDEncoder(t, &rows, arcs, extra)
		counts[1]++
	}
	for _, extra := range []int{0, 1, 7} {
		for _, tag := range []uint64{0, 30, 31, 127, 128, 16384} {
			composite(nil, tag, extra)
			for _, size := range []int{0, 1, 125, 126, 127, 128, 253, 254, 255, 256} {
				child := append(fixtureTLV(0, 4, size), bytes.Repeat([]byte{0xfa}, size)...)
				z := []byte{4, 1, 0}
				composite([][]byte{child, z, child}, tag, extra)
			}
		}
		for first := range 3 {
			second := []int{0, 1, 38, 39}
			if first == 2 {
				second = []int{0, 39, 40, 47, 48, 127, 128, 16383, 16384, math.MaxInt32 - 80}
			}
			for _, b := range second {
				for _, tail := range [][]int{nil, {0}, {127, 128, 16383, 16384, math.MaxInt32}} {
					oidCase(append([]int{first, b}, tail...), extra)
				}
			}
		}
	}
	t.Logf("boundary profiles in composite and OID order: %v", counts)
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			children := make([][]byte, rng.IntN(5))
			for i := range children {
				data := make([]byte, rng.IntN(13))
				for j := range data {
					data[j] = byte(rng.Uint32())
				}
				children[i] = append(fixtureTLV(0x80, uint64(rng.IntN(40)), len(data)), data...)
			}
			composite(children, uint64(rng.Uint32()>>1), rng.IntN(8))
			arcs := make([]int, 2+rng.IntN(7))
			arcs[0] = rng.IntN(3)
			arcs[1] = rng.IntN(40)
			if arcs[0] == 2 {
				arcs[1] = rng.IntN(math.MaxInt32 - 79)
			}
			for i := 2; i < len(arcs); i++ {
				arcs[i] = int(rng.Uint32() >> 1)
			}
			oidCase(arcs, rng.IntN(8))
		}
	}
	t.Logf("all profiles: %v", counts)
	if err := os.WriteFile(os.Getenv("GOLEAN_ASN1_COMPOSITE_ENCODERS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
