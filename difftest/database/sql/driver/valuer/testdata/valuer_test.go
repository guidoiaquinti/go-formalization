package driver

import (
	"bytes"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"testing"
)

type goLeanValueReceiver struct{ invoke func() (Value, error) }

func (r goLeanValueReceiver) Value() (Value, error) { return r.invoke() }

type goLeanPointerReceiver struct{}

var goLeanNilPointerCallback func() (Value, error)

func (*goLeanPointerReceiver) Value() (Value, error) { return goLeanNilPointerCallback() }

type goLeanSliceReceiver []byte

func (goLeanSliceReceiver) Value() (Value, error) { return goLeanNilPointerCallback() }

func TestGoLeanDriverValuer(t *testing.T) {
	var rows bytes.Buffer
	sentinel := errors.New("Valuer failure")
	t.Cleanup(func() { goLeanNilPointerCallback = nil })
	observe := func(kind int, value int64, fail int) {
		t.Helper()
		calls := 0
		invoke := func() (Value, error) {
			calls++
			if fail != 0 {
				return value, sentinel
			}
			return value, nil
		}
		goLeanNilPointerCallback = invoke
		var vr Valuer
		switch kind {
		case 0:
			vr = (*goLeanValueReceiver)(nil)
		case 1:
			vr = (*goLeanPointerReceiver)(nil)
		case 2:
			vr = &goLeanValueReceiver{invoke}
		case 3:
			vr = goLeanSliceReceiver(nil)
		}
		var result Value
		var err error
		panicked := false
		func() {
			defer func() { panicked = recover() != nil }()
			result, err = callValuerValue(vr)
		}()
		fmt.Fprintf(&rows, "%d %d %d|", kind, value, fail)
		switch kind {
		case 0:
			if panicked || result != nil || err != nil || calls != 0 {
				t.Fatalf("nil value-method receiver: %v, %v, %d, panic=%t", result, err, calls, panicked)
			}
			rows.WriteString("nil\n")
		case 4:
			if !panicked || calls != 0 {
				t.Fatal("nil interface should panic before invoking a method")
			}
			rows.WriteString("panic\n")
		default:
			if panicked || result != value || calls != 1 || fail != 0 && err != sentinel || fail == 0 && err != nil {
				t.Fatalf("kind %d: %v, %v, %d, panic=%t", kind, result, err, calls, panicked)
			}
			fmt.Fprintf(&rows, "%d:%t:%d\n", result, err != nil, calls)
		}
	}
	for kind := range 5 {
		for fail := range 2 {
			observe(kind, -1, fail)
		}
	}
	for _, seed := range []int64{17, 103, 2027} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			observe(random.Intn(5), int64(random.Uint64()), random.Intn(2))
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_SQL_DRIVER_VALUER_ROWS"), rows.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
}
