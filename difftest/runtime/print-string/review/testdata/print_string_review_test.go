package runtime_test

import (
	"runtime"
	"strings"
	"testing"
)

func TestGoLeanPrintStringReview(t *testing.T) {
	var repairedFailures, nulFailures int
	for _, value := range []string{"", "a\x00b", "é日🙂\n", "\xff\xc2", "\x00\xfe"} {
		if got := runtime.CaptureGoLeanPrintString(value); got != value {
			t.Fatalf("printstring(%x) = %x, want %x", value, got, value)
		}
		if strings.ToValidUTF8(value, "�") != value {
			repairedFailures++
		}
		if prefix, _, _ := strings.Cut(value, "\x00"); prefix != value {
			nulFailures++
		}
	}
	if repairedFailures != 2 || nulFailures != 2 {
		t.Fatalf("unexpected failure counts: UTF-8 repair=%d NUL truncation=%d", repairedFailures, nulFailures)
	}
	t.Log("Five byte-preservation controls passed. UTF-8 repair and NUL truncation each failed two.")
}
