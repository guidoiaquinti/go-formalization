package asn1

import (
	"bufio"
	"bytes"
	"fmt"
	"math/rand/v2"
	"os"
	"reflect"
	"strconv"
	"testing"
)

type marshalFixture struct {
	Count int64  `asn1:"optional,default:7"`
	Label string `asn1:"utf8"`
}

var marshalFixtureParams = []string{"", "optional", "optional,default:7", "omitempty", "tag:3", "explicit,tag:31", "application,tag:9", "private,explicit,tag:4", "set", "utf8", "ia5", "printable", "numeric"}

func TestGoLeanASN1MarshalValues(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_ASN1_MARSHAL_VALUES"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	emit := func(kind, mode int, number int64, data []int64) {
		t.Helper()
		octets := make([]byte, len(data))
		for i, n := range data {
			octets[i] = byte(n)
		}
		var value any
		switch kind {
		case 0:
			value = number == 1
		case 1:
			value = number
		case 2:
			value = octets
		case 3:
			value = string(octets)
		case 4:
			value = BitString{Bytes: octets, BitLength: len(octets)*8 - int(number)}
		case 5:
			oid := make(ObjectIdentifier, len(data))
			for i, n := range data {
				oid[i] = int(n)
			}
			value = oid
		case 6:
			value = append([]int64{}, data...)
		case 7:
			value = marshalFixture{number, string(octets)}
		}
		v := reflect.ValueOf(value)
		text := marshalFixtureParams[mode]
		params := parseFieldParameters(text)
		encode := func(e encoder, err error) []byte {
			t.Helper()
			if err != nil {
				t.Fatalf("kind %d mode %q value %v: %v", kind, text, value, err)
			}
			guard := bytes.Repeat([]byte{0xc3}, e.Len()+2)
			e.Encode(guard[1 : len(guard)-1])
			if guard[0] != 0xc3 || guard[len(guard)-1] != 0xc3 {
				t.Fatal("encoder modified guard")
			}
			return guard[1 : len(guard)-1]
		}
		body := encode(makeBody(v, params))
		field := encode(makeField(v, params))
		base, err := Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		decoded := reflect.New(v.Type())
		rest, err := Unmarshal(base, decoded.Interface())
		if err != nil || len(rest) != 0 {
			t.Fatalf("default encoding did not round trip for kind %d and value %v: %x %v", kind, value, rest, err)
		}
		if kind == 4 {
			got, want := decoded.Elem().Interface().(BitString), value.(BitString)
			if got.BitLength != want.BitLength || !bytes.Equal(got.Bytes, want.Bytes) {
				t.Fatalf("bit string round trip: got %v, want %v", got, want)
			}
		} else if !reflect.DeepEqual(decoded.Elem().Interface(), value) {
			t.Fatalf("round trip: got %v, want %v", decoded.Elem().Interface(), value)
		}
		custom, err := MarshalWithParams(value, text)
		if err != nil || !bytes.Equal(custom, field) {
			t.Fatalf("public/internal encoding differs: %x %x %v", custom, field, err)
		}
		fmt.Fprintf(rows, "%d %d %d %d", strconv.IntSize, kind, mode, number)
		for _, n := range data {
			fmt.Fprintf(rows, " %d", n)
		}
		fmt.Fprintf(rows, "|%x|%x|%x|%x\n", body, field, base, custom)
	}
	asInts := func(s string) []int64 {
		result := make([]int64, len(s))
		for i, b := range []byte(s) {
			result[i] = int64(b)
		}
		return result
	}
	modes := [][]int{{0, 1, 4, 5, 6, 7}, {0, 1, 2, 4, 5, 6, 7}, {0, 1, 3, 4, 5, 6, 7}, {0, 1, 4, 5, 6, 7, 9, 10, 11, 12}, {0, 1, 4, 5, 6, 7}, {0, 1, 4, 5, 6, 7}, {0, 1, 3, 4, 5, 6, 7, 8}, {0, 1, 4, 5, 6, 7}}
	for _, mode := range modes[0] {
		for _, n := range []int64{0, 1} {
			emit(0, mode, n, nil)
		}
	}
	for _, mode := range modes[1] {
		for _, n := range []int64{-1 << 63, -129, -128, -1, 0, 1, 7, 127, 128, 1<<63 - 1} {
			emit(1, mode, n, nil)
		}
	}
	for _, mode := range modes[2] {
		for _, n := range []int{0, 1, 127, 128} {
			emit(2, mode, 0, make([]int64, n))
		}
	}
	for _, mode := range modes[3] {
		emit(3, mode, 0, asInts(""))
		emit(3, mode, 0, asInts("123 456"))
	}
	for _, s := range []string{"printable", "é", "a*b&c"} {
		emit(3, 0, 0, asInts(s))
	}
	for _, mode := range modes[4] {
		emit(4, mode, 0, nil)
		emit(4, mode, 7, []int64{128})
	}
	for _, mode := range modes[5] {
		emit(5, mode, 0, []int64{2, 48})
		emit(5, mode, 0, []int64{0, 39, 127, 128})
	}
	for _, mode := range modes[6] {
		for _, data := range [][]int64{nil, {127}, {128, -1, 127, 0}} {
			emit(6, mode, 0, data)
		}
	}
	for _, mode := range modes[7] {
		emit(7, mode, 0, nil)
		emit(7, mode, 7, asInts("é"))
		emit(7, mode, -128, asInts("abc"))
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for i := 0; i < 17000; i++ {
			kind := rng.IntN(len(modes))
			mode := modes[kind][rng.IntN(len(modes[kind]))]
			var number int64
			var data []int64
			switch kind {
			case 0:
				number = int64(rng.IntN(2))
			case 1:
				number = int64(rng.Uint64())
				if i%5 == 0 {
					number = int64(rng.IntN(16))
				}
			case 2, 4:
				data = make([]int64, rng.IntN(12))
				for j := range data {
					data[j] = int64(rng.IntN(256))
				}
				if kind == 4 && len(data) > 0 {
					number = int64(rng.IntN(8))
					data[len(data)-1] &= ^((1 << number) - 1)
				}
			case 3:
				alphabet := []rune("0123 Test?'()+,-.é*&")
				switch mode {
				case 10:
					alphabet = []rune("ASCII\t& *")
				case 11:
					alphabet = []rune("Print123?*")
				case 12:
					alphabet = []rune("0123456789 ")
				}
				var chars []rune
				for range rng.IntN(10) {
					chars = append(chars, alphabet[rng.IntN(len(alphabet))])
				}
				data = asInts(string(chars))
			case 5:
				first := rng.IntN(3)
				second := rng.IntN(40)
				if first == 2 {
					second = rng.IntN(1 << 14)
				}
				data = []int64{int64(first), int64(second)}
				for range rng.IntN(5) {
					data = append(data, int64(rng.IntN(1<<25)))
				}
			case 6:
				for range rng.IntN(7) {
					data = append(data, int64(rng.Uint64()))
				}
			case 7:
				number = int64(rng.IntN(19) - 9)
				data = asInts([]string{"", "é", "H e l l o", "ASN.1"}[rng.IntN(4)])
			}
			emit(kind, mode, number, data)
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
