package abi_test

import (
	"bufio"
	"fmt"
	"internal/abi"
	"math/rand/v2"
	"os"
	"testing"
	"unsafe"
)

type descriptorOne interface{ A() }
type descriptorTwo interface {
	A()
	B()
}
type descriptorThree interface {
	A()
	B()
	C()
}
type descriptorImpl struct{}

func (descriptorImpl) A() {}
func (descriptorImpl) B() {}
func (descriptorImpl) C() {}

func TestGoLeanABIDescriptorLayout(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_ABI_DESCRIPTOR_LAYOUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	width := int(unsafe.Sizeof(uintptr(0)))
	emit := func(input string, actual, expected string) {
		t.Helper()
		if actual != expected {
			t.Fatalf("profile %s: Go returned %q, want %q", input, actual, expected)
		}
		fmt.Fprintf(rows, "%s|%s\n", input, expected)
	}
	pair := func(base, tail int) string { return fmt.Sprintf("%d %d", base, tail) }
	for _, a := range []any{[0]byte{}, [1]int{}, [8]*int{}} {
		descriptor := (*abi.ArrayType)(unsafe.Pointer(abi.TypeOf(a)))
		base, tail := abi.GoLeanArrayDescriptorSizes(descriptor)
		want := int(unsafe.Offsetof(descriptor.Len) + unsafe.Sizeof(descriptor.Len))
		emit(fmt.Sprintf("0 %d", width), pair(base, tail), pair(want, 0))
	}
	for _, c := range []any{(chan int)(nil), (<-chan byte)(nil), (chan<- *int)(nil)} {
		descriptor := (*abi.ChanType)(unsafe.Pointer(abi.TypeOf(c)))
		base, tail := abi.GoLeanChanDescriptorSizes(descriptor)
		want := int(unsafe.Offsetof(descriptor.Dir) + unsafe.Sizeof(descriptor.Dir))
		emit(fmt.Sprintf("1 %d", width), pair(base, tail), pair(want, 0))
	}
	emitFunc := func(ft *abi.FuncType, ni, no int, variadic bool) {
		base, tail := abi.GoLeanFuncDescriptorSizes(ft)
		encoded := no
		if variadic {
			encoded += 32768
		}
		// The result-count field is last and the following data is pointer-aligned.
		end := int(unsafe.Offsetof(ft.OutCount) + unsafe.Sizeof(ft.OutCount))
		aligned := (end + width - 1) / width * width
		emit(fmt.Sprintf("2 %d %d %d", width, ni, encoded), pair(base, tail), pair(aligned, (ni+no)*width))
	}
	emitFunc(abi.TypeFor[func()]().FuncType(), 0, 0, false)
	emitFunc(abi.TypeFor[func(int) string]().FuncType(), 1, 1, false)
	emitFunc(abi.TypeFor[func(string, ...int) (bool, int)]().FuncType(), 2, 2, true)
	emitFunc(&abi.FuncType{InCount: 65535, OutCount: 65535}, 65535, 32767, true)
	emitITab := func(it *abi.ITab, count int, implemented bool) {
		flag := 0
		slots := 1
		if implemented {
			flag = 1
			slots = count
		}
		emit(fmt.Sprintf("3 %d %d %d", width, count, flag), fmt.Sprint(it.Size()),
			fmt.Sprint(int(unsafe.Offsetof(it.Fun))+slots*width))
	}
	var one descriptorOne = descriptorImpl{}
	var two descriptorTwo = descriptorImpl{}
	var three descriptorThree = descriptorImpl{}
	emitITab((*abi.NonEmptyInterface)(unsafe.Pointer(&one)).ITab, 1, true)
	emitITab((*abi.NonEmptyInterface)(unsafe.Pointer(&two)).ITab, 2, true)
	emitITab((*abi.NonEmptyInterface)(unsafe.Pointer(&three)).ITab, 3, true)
	emitITab(&abi.ITab{}, 0, false)
	for _, ptrSize := range []int{4, 8} {
		emit(fmt.Sprintf("4 %d", ptrSize), fmt.Sprint(abi.ITabTypeOff(ptrSize)), fmt.Sprint(ptrSize))
	}
	var it abi.ITab
	emit(fmt.Sprintf("4 %d", width), fmt.Sprint(abi.ITabTypeOff(width)), fmt.Sprint(unsafe.Offsetof(it.Type)))
	backing := make([]abi.Imethod, 1024)
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17000 {
			ni, no := rng.IntN(65536), rng.IntN(32768)
			raw := uint16(no)
			variadic := rng.IntN(2) == 1
			if variadic {
				raw |= 0x8000
			}
			emitFunc(&abi.FuncType{InCount: uint16(ni), OutCount: raw}, ni, no, variadic)
			count := 1 + rng.IntN(len(backing))
			implemented := rng.IntN(2) == 1
			local := abi.ITab{Inter: &abi.InterfaceType{Methods: backing[:count]}}
			if implemented {
				local.Fun[0] = 1
			}
			emitITab(&local, count, implemented)
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
