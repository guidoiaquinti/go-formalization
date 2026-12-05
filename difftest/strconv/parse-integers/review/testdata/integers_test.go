package strconv_test

import (
	"fmt"
	internal "internal/strconv"
	"strconv"
	"testing"
)

func TestGoLeanReviewIntegers(t *testing.T) {
	bigInput, max := "9223372036854775808", int64(9223372036854775807)
	if strconv.IntSize == 32 {
		bigInput, max = "2147483648", 2147483647
	}
	for _, test := range []struct {
		fn, input  string
		base, bits int
		want       int64
		status     error
		causeText  string
	}{
		{"ParseUint", "", 1, 65, 0, internal.ErrSyntax, "invalid syntax"},
		{"ParseUint", "1", 1, 65, 0, internal.ErrBase, "invalid base 1"},
		{"ParseUint", "1", 10, 65, 0, internal.ErrBitSize, "invalid bit size 65"},
		{"ParseUint", "256\xff", 10, 8, 255, internal.ErrRange, "value out of range"},
		{"ParseUint", "25\xff6", 10, 8, 0, internal.ErrSyntax, "invalid syntax"},
		{"ParseUint", "0x_F", 0, 8, 15, nil, ""},
		{"ParseUint", "0x_F", 16, 8, 0, internal.ErrSyntax, "invalid syntax"},
		{"ParseInt", "1", 10, 1, 0, internal.ErrRange, "value out of range"},
		{"ParseInt", "-1", 10, 1, -1, nil, ""},
		{"ParseInt", "-2", 10, 1, -1, nil, ""},
		{"ParseInt", "-129", 10, 8, -128, internal.ErrRange, "value out of range"},
		{"ParseInt", "-\xff", 10, 8, 0, internal.ErrSyntax, "invalid syntax"},
		{"Atoi", "-42", 0, 0, -42, nil, ""},
		{"Atoi", "+", 0, 0, 0, internal.ErrSyntax, "invalid syntax"},
		{"Atoi", "4_2", 0, 0, 0, internal.ErrSyntax, "invalid syntax"},
		{"Atoi", bigInput, 0, 0, max, internal.ErrRange, "value out of range"},
	} {
		t.Run(test.fn+"/"+test.input, func(t *testing.T) {
			var native, public int64
			var nativeErr, publicErr error
			switch test.fn {
			case "ParseUint":
				n, err := internal.ParseUint(test.input, test.base, test.bits)
				p, errPublic := strconv.ParseUint(test.input, test.base, test.bits)
				native, public = int64(n), int64(p)
				nativeErr, publicErr = err, errPublic
			case "ParseInt":
				native, nativeErr = internal.ParseInt(test.input, test.base, test.bits)
				public, publicErr = strconv.ParseInt(test.input, test.base, test.bits)
			case "Atoi":
				n, err := internal.Atoi(test.input)
				p, errPublic := strconv.Atoi(test.input)
				native, public = int64(n), int64(p)
				nativeErr, publicErr = err, errPublic
			}
			if native != test.want || public != test.want || nativeErr != test.status {
				t.Fatalf("internal = (%d, %v), public = (%d, %v), want value %d and status %v", native, nativeErr, public, publicErr, test.want, test.status)
			}
			if test.status == nil {
				if publicErr != nil {
					t.Fatalf("public error on success = %v", publicErr)
				}
				return
			}
			wrapped, ok := publicErr.(*strconv.NumError)
			wantDiagnostic := fmt.Sprintf("strconv.%s: parsing %q: %s", test.fn, test.input, test.causeText)
			if !ok || wrapped.Func != test.fn || wrapped.Num != test.input || wrapped.Error() != wantDiagnostic {
				t.Fatalf("public error = %#v, want NumError with message %q", publicErr, wantDiagnostic)
			}
			if (test.status == internal.ErrRange && wrapped.Err != strconv.ErrRange) ||
				(test.status == internal.ErrSyntax && wrapped.Err != strconv.ErrSyntax) {
				t.Fatalf("public cause = %v for internal status %v", wrapped.Err, test.status)
			}
		})
	}
	t.Log("16 focused profiles passed on both public and internal entry points")
}
