package gcm

import (
	"crypto/internal/impl"
	"testing"
)

func callGCMGuard() (raised any) {
	defer func() { raised = recover() }()
	checkGenericIsExpected()
	return nil
}

func TestGoLeanGCMCheckGeneric(t *testing.T) {
	defer impl.Reset("gcm")
	impl.Select("gcm", "")
	if raised := callGCMGuard(); raised != nil {
		t.Fatalf("generic implementation panicked with %v", raised)
	}
	t.Log("generic guard returned")
	const want = "gcm: internal error: using generic implementation despite hardware support"
	for _, name := range impl.List("gcm") {
		if !impl.Select("gcm", name) {
			t.Logf("%s unavailable", name)
			continue
		}
		if raised := callGCMGuard(); raised != want {
			t.Fatalf("%s guard panic = %v, want %q", name, raised, want)
		}
		t.Logf("%s guard panicked as expected", name)
	}
}
