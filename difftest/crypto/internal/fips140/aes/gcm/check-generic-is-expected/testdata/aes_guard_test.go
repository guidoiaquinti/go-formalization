package aes

import (
	"crypto/internal/impl"
	"testing"
)

func callAESGuard() (raised any) {
	defer func() { raised = recover() }()
	checkGenericIsExpected()
	return nil
}

func TestGoLeanAESCheckGeneric(t *testing.T) {
	defer impl.Reset("aes")
	impl.Select("aes", "")
	if raised := callAESGuard(); raised != nil {
		t.Fatalf("generic implementation panicked with %v", raised)
	}
	t.Log("generic guard returned")
	const want = "crypto/aes: internal error: using generic implementation despite hardware support"
	for _, name := range impl.List("aes") {
		if !impl.Select("aes", name) {
			t.Logf("%s unavailable", name)
			continue
		}
		if raised := callAESGuard(); raised != want {
			t.Fatalf("%s guard panic = %v, want %q", name, raised, want)
		}
		t.Logf("%s guard panicked as expected", name)
	}
}
