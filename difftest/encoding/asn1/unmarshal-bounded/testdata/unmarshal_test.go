package asn1

import (
	"bufio"
	"bytes"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

var goLeanParam = [...]string{"", "tag:3", "application,tag:3", "private,tag:3", "explicit,tag:3", "optional,default:23"}

func goLeanInts(xs []int64) string {
	s := make([]string, len(xs))
	for i, x := range xs {
		s[i] = strconv.FormatInt(x, 10)
	}
	return strings.Join(s, ",")
}

func goLeanBytes(xs []byte) string {
	s := make([]int64, len(xs))
	for i, x := range xs {
		s[i] = int64(x)
	}
	return goLeanInts(s)
}

func goLeanResult(err error) string {
	switch err.(type) {
	case nil:
		return "ok"
	case *invalidUnmarshalError:
		return "recipient"
	case StructuralError:
		return "structural"
	case SyntaxError:
		return "syntax"
	default:
		panic(err)
	}
}

func goLeanRecipient(kind int) (any, func() []int64) {
	switch kind {
	case 0:
		value := int64(11)
		return &value, func() []int64 { return []int64{value} }
	case 1:
		value := true
		return &value, func() []int64 {
			if value {
				return []int64{1}
			}
			return []int64{0}
		}
	case 2:
		value := []int64{11, 12}
		return &value, func() []int64 { return value }
	case 3:
		return nil, func() []int64 { return nil }
	case 4:
		return (*int64)(nil), func() []int64 { return nil }
	default:
		return int64(11), func() []int64 { return nil }
	}
}

func TestGoLeanASN1UnmarshalBounded(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_ASN1_UNMARSHAL_BOUNDED"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	output := bufio.NewWriter(file)
	marshal := func(x any) []byte {
		out, err := Marshal(x)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	add := func(kind, param, mode, displacement int, x int64, flag bool, xs []int64, trailing []byte) {
		list := marshal(xs)
		sequence := bytes.Clone(list[2:])
		if mode == 3 && len(sequence) != 0 {
			sequence[0] = TagBoolean
		}

		data := marshal(x)
		want := []int64{x}
		if kind%3 == 1 {
			data = marshal(flag)
			want = []int64{0}
			if flag {
				want[0] = 1
			}
		} else if kind%3 == 2 {
			data = list
			want = xs
		}
		switch param {
		case 1, 2, 3:
			class := [...]byte{0, 128, 64, 192}
			data[0] = class[param] | data[0]&32 | 3
		case 4:
			data = append([]byte{163, byte(len(data))}, data...)
		}

		fullLength := len(data)
		if mode == 1 {
			data = nil
		} else if mode == 2 {
			data[0] = 4
		} else {
			data = append(data, trailing...)
		}
		testWrapper := func(useParams bool) string {
			recipient, value := goLeanRecipient(kind)
			before := goLeanInts(value())
			var rest []byte
			var err error
			effectiveParam := param
			if useParams {
				rest, err = UnmarshalWithParams(data, recipient, goLeanParam[param])
			} else {
				effectiveParam = 0
				rest, err = Unmarshal(data, recipient)
			}
			expectedError, expectedValue, expectedRest := "ok", goLeanInts(want), trailing
			switch {
			case kind >= 3:
				expectedError = "recipient"
			case mode == 1 && effectiveParam != 5:
				expectedError = "syntax"
			case mode == 1 && effectiveParam == 5:
				expectedValue, expectedRest = before, nil
				if kind == 0 {
					expectedValue = "23"
				}
			case mode == 2 || (!useParams && param >= 1 && param <= 4):
				if effectiveParam == 5 {
					expectedValue, expectedRest = before, data
					if kind == 0 {
						expectedValue = "23"
					}
				} else {
					expectedError = "structural"
				}
			}
			if expectedError != "ok" {
				expectedValue, expectedRest = before, nil
			}
			status := goLeanResult(err)
			if status != expectedError || goLeanInts(value()) != expectedValue || !bytes.Equal(rest, expectedRest) {
				t.Fatalf("wrapper kind=%d param=%d mode=%d useParams=%t data=%x: got %s %v %x want %s %s %x",
					kind, param, mode, useParams, data, status, value(), rest, expectedError, expectedValue, expectedRest)
			}
			text := goLeanBytes(rest)
			if err != nil {
				text = "-"
			}
			return fmt.Sprintf("%s:%s:%s", status, goLeanInts(value()), text)
		}
		plain, with := testWrapper(false), testWrapper(true)
		recipient, value := goLeanRecipient(kind % 3)
		wire := append(make([]byte, displacement), data...)
		off, err := parseField(reflect.ValueOf(recipient).Elem(), wire, displacement,
			parseFieldParameters(goLeanParam[param]), 0)
		if err == nil && mode != 1 && mode != 2 && off != displacement+fullLength {
			t.Fatalf("parseField ended at %d, want %d", off, displacement+fullLength)
		}
		field := fmt.Sprintf("%s:%d:%s", goLeanResult(err), off, goLeanInts(value()))

		decoded, err := parseSequenceOf(sequence, reflect.TypeFor[[]int64](), reflect.TypeFor[int64](), 0)
		seqText := ""
		if err == nil {
			if mode == 3 && len(sequence) != 0 {
				t.Fatal("sequence accepted a mismatched child tag")
			}
			got := decoded.Interface().([]int64)
			if !reflect.DeepEqual(got, xs) {
				t.Fatalf("sequence got %v, want %v", got, xs)
			}
			seqText = goLeanInts(got)
		} else if mode != 3 || len(sequence) == 0 || goLeanResult(err) != "structural" {
			t.Fatal(err)
		}
		fmt.Fprintf(output, "%d %d %d %d %d", strconv.IntSize, kind, param, displacement, len(data))
		for _, data := range [][]byte{data, sequence} {
			for _, b := range data {
				fmt.Fprintf(output, " %d", b)
			}
		}
		fmt.Fprintf(output, "\t%s | %s | %s | %s:%s\n", plain, with, field, goLeanResult(err), seqText)
	}
	for kind := range 6 {
		for param := range goLeanParam {
			for mode := range 4 {
				for _, x := range []int64{math.MinInt64, -129, -128, -1, 0, 1, 127, 128, math.MaxInt64} {
					add(kind, param, mode, int(x&3), x, x&1 != 0, []int64{x, 0, -1}, []byte{5, 0})
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, uint64(strconv.IntSize)))
		for i := range 16800 {
			list := make([]int64, random.IntN(5))
			for j := range list {
				list[j] = int64(random.Uint64())
			}
			var trailing []byte
			if i%2 == 0 {
				trailing = []byte{5, 0}
			}
			add(i%6, random.IntN(len(goLeanParam)), random.IntN(4), random.IntN(6),
				int64(random.Uint64()), i%2 == 0, list, trailing)
		}
	}
	if err := output.Flush(); err != nil {
		t.Fatal(err)
	}
}
