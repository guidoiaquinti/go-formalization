package gob

import (
	"fmt"
	"math/bits"
	"os"
	"strings"
	"testing"
)

func TestGoLeanWireTypeString(t *testing.T) {
	var rows strings.Builder
	record := func(profile string, receiver *wireType, want string) {
		t.Helper()
		got := receiver.string()
		if got != want {
			t.Fatalf("profile %s: got %q, want %q", profile, got, want)
		}
		fmt.Fprintf(&rows, "%s|bytes", profile)
		for index := range len(got) {
			fmt.Fprint(&rows, " ", got[index])
		}
		fmt.Fprintln(&rows)
	}
	record("-1", nil, "unknown type")
	for profile := range 4 {
		var names [7]string
		for i := range names {
			label := fmt.Sprintf("field%d", i)
			switch profile {
			case 0:
				names[i] = label
			case 2:
				names[i] = label + " 節\x00\xff"
			case 3:
				names[i] = "unknown type"
			}
		}
		array := &arrayType{CommonType: CommonType{Name: names[0]}, Len: 2, Elem: tInt}
		slice := &sliceType{CommonType: CommonType{Name: names[1]}, Elem: tInt}
		structure := &structType{CommonType: CommonType{Name: names[2]}}
		mapping := &mapType{CommonType: CommonType{Name: names[3]}, Key: tInt, Elem: tString}
		encoder := &gobEncoderType{CommonType: CommonType{Name: names[4]}}
		binary := &gobEncoderType{CommonType: CommonType{Name: names[5]}}
		text := &gobEncoderType{CommonType: CommonType{Name: names[6]}}
		for mask := range 128 {
			var receiver wireType
			if mask&1 != 0 {
				receiver.ArrayT = array
			}
			if mask&2 != 0 {
				receiver.SliceT = slice
			}
			if mask&4 != 0 {
				receiver.StructT = structure
			}
			if mask&8 != 0 {
				receiver.MapT = mapping
			}
			if mask&16 != 0 {
				receiver.GobEncoderT = encoder
			}
			if mask&32 != 0 {
				receiver.BinaryMarshalerT = binary
			}
			if mask&64 != 0 {
				receiver.TextMarshalerT = text
			}
			want := "unknown type"
			if mask != 0 {
				want = names[bits.TrailingZeros8(uint8(mask))]
			}
			record(fmt.Sprintf("%d %d", profile, mask), &receiver, want)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_GOB_WIRE_DISPLAY"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
