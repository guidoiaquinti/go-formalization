package runtime_test

import (
	"encoding/json"
	"io"
	"math"
	"os"
	"runtime"
	"testing"
)

type custom文字列 string
type customBool bool
type customInt int
type customInt8 int8
type customInt16 int16
type customInt32 int32
type customInt64 int64
type customUint uint
type customUint8 uint8
type customUint16 uint16
type customUint32 uint32
type customUint64 uint64
type customUintptr uintptr
type customFloat32 float32
type customFloat64 float64
type customComplex64 complex64
type customComplex128 complex128

func TestGoLeanPrintAnyCustomType(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_RUNTIME_PRINT_ANY_CUSTOM_TYPE"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := json.NewDecoder(file)
	for {
		var fixture struct {
			Slot       int
			A, B       uint64
			Text, Want []byte
		}
		if err := decoder.Decode(&fixture); err != nil {
			if err == io.EOF {
				break
			}
			t.Fatal(err)
		}
		var value any
		switch fixture.Slot {
		case 0:
			value = custom文字列(fixture.Text)
		case 1:
			value = customBool(fixture.A&1 != 0)
		case 2:
			value = customInt(fixture.A)
		case 3:
			value = customInt8(fixture.A)
		case 4:
			value = customInt16(fixture.A)
		case 5:
			value = customInt32(fixture.A)
		case 6:
			value = customInt64(fixture.A)
		case 7:
			value = customUint(fixture.A)
		case 8:
			value = customUint8(fixture.A)
		case 9:
			value = customUint16(fixture.A)
		case 10:
			value = customUint32(fixture.A)
		case 11:
			value = customUint64(fixture.A)
		case 12:
			value = customUintptr(fixture.A)
		case 13:
			value = customFloat32(math.Float32frombits(uint32(fixture.A)))
		case 14:
			value = customFloat64(math.Float64frombits(fixture.A))
		case 15:
			value = customComplex64(complex(math.Float32frombits(uint32(fixture.A)), math.Float32frombits(uint32(fixture.B))))
		case 16:
			value = customComplex128(complex(math.Float64frombits(fixture.A), math.Float64frombits(fixture.B)))
		default:
			t.Fatalf("unexpected named scalar slot %d", fixture.Slot)
		}
		if got, want := runtime.CaptureGoLeanPrintAnyCustomType(value, len(fixture.Want)+16), string(fixture.Want); got != want {
			t.Fatalf("printanycustomtype(%T, %#x, %#x): got %q, want %q", value, fixture.A, fixture.B, got, want)
		}
	}
}
