package runtime_test

import (
	"fmt"
	"os"
	"reflect"
	"runtime"
	"testing"
)

//go:noinline
//line runtime_descriptors_fixture.go:101
func descriptorOrdinary() int { return 1 }

type descriptorReceiver struct{}

//go:noinline
//line runtime_descriptors_fixture.go:201
func (descriptorReceiver) method() int { return 2 }

//go:noinline
//line runtime_descriptors_fixture.go:301
func descriptorClosure() func() int {
	return func() int { return 3 }
}

//go:noinline
func descriptorCapture(pcs []uintptr) int {
	return runtime.Callers(1, pcs)
}

//line runtime_descriptors_fixture.go:401
func descriptorInline(pcs []uintptr) int {
	return descriptorCapture(pcs)
}

//go:noinline
//line runtime_descriptors_fixture.go:501
func descriptorOuter(pcs []uintptr) int {
	return descriptorInline(pcs)
}

func TestGoLeanFuncDescriptors(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_RUNTIME_DESCRIPTOR_OUTPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	if !runtime.GoLeanNilFuncRaw() {
		t.Fatal("a nil Func did not retain nil pointer identity")
	}
	entry := func(f any) uintptr { return reflect.ValueOf(f).Pointer() }
	var pcs [3]uintptr
	if n := descriptorOuter(pcs[:]); n != len(pcs) {
		t.Fatalf("captured %d return PCs", n)
	}
	frame, more := runtime.CallersFrames(pcs[1:]).Next()
	if !more || frame.Function != "runtime_test.descriptorInline" || frame.Func != nil {
		t.Fatalf("pinned inline fixture did not produce an inline frame: %+v", frame)
	}
	cases := []struct {
		entry, pc        uintptr
		name             string
		ordinary, inline int32
	}{
		{entry(descriptorOrdinary), entry(descriptorOrdinary), "runtime_test.descriptorOrdinary", 101, 0},
		{entry(descriptorReceiver.method), entry(descriptorReceiver.method), "runtime_test.descriptorReceiver.method", 201, 0},
		{entry(descriptorClosure()), entry(descriptorClosure()), "runtime_test.descriptorClosure.func1", 302, 0},
		{entry(descriptorOuter), frame.PC, "runtime_test.descriptorInline", 501, 401},
	}
	for _, c := range cases {
		f := runtime.FuncForPC(c.pc)
		if f == nil || f.Name() != c.name || f.Entry() != c.entry {
			t.Fatalf("expected genuine descriptor for %+v, got %+v", c, f)
		}
		desc, raw, info, low, high, module, matches, line := runtime.GoLeanDescriptorIdentity(f, c.entry)
		wantLine := c.ordinary
		inline := "-"
		if c.inline != 0 {
			wantLine = c.inline
			inline = fmt.Sprint(c.inline)
		}
		wantModule := c.inline == 0
		if desc == 0 || raw != desc || info != desc || module != wantModule || matches != wantModule || line != wantLine {
			t.Fatalf("%s: desc=%#x raw=%#x info=%#x module=%t matches=%t start=%d",
				c.name, desc, raw, info, module, matches, line)
		}
		if _, err := fmt.Fprintf(file, "%d %d %d %d %s|%d %d %t %d\n",
			desc, low, high, c.ordinary, inline, raw, info, module, line); err != nil {
			t.Fatal(err)
		}
	}
}
