package fnv

import "testing"

func checkReset[T comparable, P interface {
	*T
	Reset()
}](t *testing.T, want, nonzero T) {
	t.Helper()
	var zero T
	for _, initial := range []T{zero, nonzero, want} {
		state := initial
		P(&state).Reset()
		if state != want {
			t.Fatalf("Reset from %#v returned state %#v, want %#v", initial, state, want)
		}
	}
	// The model's domain is nonnil receivers. Observe the native nil
	// receiver behavior separately without constraining the panic payload.
	defer func() {
		if recover() == nil {
			t.Error("Reset on a typed nil receiver did not panic")
		}
	}()
	P(nil).Reset()
}

func TestGoLeanReviewReset(t *testing.T) {
	const (
		basis32      = 0x811c9dc5
		basis64      = 0xcbf29ce484222325
		basis128High = 0x6c62272e07bb0142
		basis128Low  = 0x62b821756295c58d
	)
	t.Run("sum32", func(t *testing.T) {
		checkReset[sum32, *sum32](t, basis32, 0x80abcdef)
	})
	t.Run("sum32a", func(t *testing.T) {
		checkReset[sum32a, *sum32a](t, basis32, 0x80abcdef)
	})
	t.Run("sum64", func(t *testing.T) {
		checkReset[sum64, *sum64](t, basis64, 0x80123456abcdef00)
	})
	t.Run("sum64a", func(t *testing.T) {
		checkReset[sum64a, *sum64a](t, basis64, 0x80123456abcdef00)
	})
	t.Run("sum128", func(t *testing.T) {
		checkReset[sum128, *sum128](t, sum128{basis128High, basis128Low}, sum128{1 << 63, 1})
	})
	t.Run("sum128a", func(t *testing.T) {
		checkReset[sum128a, *sum128a](t, sum128a{basis128High, basis128Low}, sum128a{1 << 63, 1})
	})
}
