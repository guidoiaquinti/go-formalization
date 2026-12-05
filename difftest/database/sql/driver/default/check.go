package main

import (
	"database/sql/driver"
	"errors"
	"fmt"
	"log"
	"math"
	"math/rand"
	"strconv"
	"strings"
	"uuid"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type profile struct {
	kind int
	word uint64
	data string
}
type signed int64
type float32Value float32
type float64Value float64
type namedBool bool
type namedText string
type byteElement uint8
type namedBytes []byteElement
type valuer struct {
	value driver.Value
	err   error
}

func (v valuer) Value() (driver.Value, error) { return v.value, v.err }

type pointerValuer struct{}

func (*pointerValuer) Value() (driver.Value, error) { return int64(7), nil }

type decimalValuer struct{}

func (decimalValuer) Value() (driver.Value, error) { panic("decimal values should pass through") }
func (decimalValuer) Decompose([]byte) (byte, bool, []byte, int32) {
	panic("decimal values should pass through")
}

var delegateErr = errors.New("delegate")

func (p profile) input() any {
	switch p.kind {
	case 0:
		return int64(p.word)
	case 1:
		return signed(p.word)
	case 2:
		return p.word
	case 3:
		return uint(p.word)
	case 4:
		return (*int)(nil)
	case 5:
		n := signed(p.word)
		ptr := &n
		return &ptr
	case 6:
		return uintptr(p.word)
	case 7:
		return namedBytes(nil)
	case 8:
		data := make(namedBytes, len(p.data))
		for i := range len(p.data) {
			data[i] = byteElement(p.data[i])
		}
		return data
	case 9:
		return namedText(p.data)
	case 10:
		return namedBool(p.word != 0)
	case 11:
		return float64Value(math.Float64frombits(p.word))
	case 12:
		return float32Value(math.Float32frombits(uint32(p.word)))
	case 13:
		return valuer{value: int64(p.word)}
	case 14:
		return valuer{value: int32(1)}
	case 15:
		return valuer{value: int64(p.word), err: delegateErr}
	case 16:
		return (*valuer)(nil)
	case 17:
		return (*pointerValuer)(nil)
	case 18:
		return decimalValuer{}
	case 19:
		var id uuid.UUID
		copy(id[:], p.data)
		return id
	default:
		return []int{1}
	}
}

func wire(s string) string {
	fields := make([]string, len(s))
	for i := range len(s) {
		fields[i] = strconv.Itoa(int(s[i]))
	}
	return strings.Join(fields, ",")
}

func floatBits(f float64) uint64 {
	if math.IsNaN(f) {
		return 0x7ff8000000000000
	}
	return math.Float64bits(f)
}

func (p profile) operands() (uint64, string) {
	switch p.kind {
	case 3:
		return uint64(uint(p.word)), p.data
	case 11:
		return floatBits(math.Float64frombits(p.word)), p.data
	case 12:
		return floatBits(float64(math.Float32frombits(uint32(p.word)))), p.data
	case 17:
		return 7, p.data
	case 19:
		return p.word, p.input().(uuid.UUID).String()
	default:
		return p.word, p.data
	}
}

func actual(p profile) string {
	got, err := driver.DefaultParameterConverter.ConvertValue(p.input())
	if err != nil {
		if got != nil {
			log.Fatalf("error with non-nil result: %v, %v", got, err)
		}
		switch {
		case err == delegateErr:
			return "error:delegate"
		case err.Error() == "uint64 values with high bit set are not supported":
			return "error:high-bit"
		case strings.HasPrefix(err.Error(), "non-Value type "):
			return "error:valuer-type"
		case strings.HasPrefix(err.Error(), "unsupported type "):
			return "error:unsupported"
		default:
			return "unexpected error: " + err.Error()
		}
	}
	switch v := got.(type) {
	case nil:
		return "nil"
	case int64:
		return fmt.Sprintf("int:%d", v)
	case bool:
		return fmt.Sprintf("bool:%t", v)
	case []byte:
		if v == nil {
			return "nil-bytes"
		}
		return "bytes:" + wire(string(v))
	case string:
		return "text:" + wire(v)
	case float64:
		return fmt.Sprintf("float:%d", floatBits(v))
	case decimalValuer:
		return "decimal"
	default:
		return fmt.Sprintf("unexpected result %T", v)
	}
}

func reference(p profile) string {
	word, data := p.operands()
	switch p.kind {
	case 0, 1, 3, 5, 13, 17:
		return fmt.Sprintf("int:%d", int64(word))
	case 2:
		if word >= 1<<63 {
			return "error:high-bit"
		}
		return fmt.Sprintf("int:%d", word)
	case 4, 16:
		return "nil"
	case 7:
		return "nil-bytes"
	case 8:
		return "bytes:" + wire(data)
	case 9, 19:
		return "text:" + wire(data)
	case 10:
		return fmt.Sprintf("bool:%t", word != 0)
	case 11, 12:
		return fmt.Sprintf("float:%d", word)
	case 14:
		return "error:valuer-type"
	case 15:
		return "error:delegate"
	case 18:
		return "decimal"
	default:
		return "error:unsupported"
	}
}

func main() {
	var edges []profile
	for kind := range 21 {
		for _, word := range []uint64{0, 1, 1<<63 - 1, 1 << 63, ^uint64(0)} {
			edges = append(edges, profile{kind, word, "\x00\xff"})
		}
	}
	check.CompareSamples("godiff-sql-driver-default", edges, func(r *rand.Rand, _ int) profile {
		b := make([]byte, r.Intn(32))
		r.Read(b)
		return profile{r.Intn(21), r.Uint64(), string(b)}
	}, func(p profile) string {
		word, data := p.operands()
		row := fmt.Appendf(nil, "%d %d", p.kind, word)
		for i := range len(data) {
			row = strconv.AppendUint(append(row, ' '), uint64(data[i]), 10)
		}
		return string(row)
	}, actual, reference)
}
