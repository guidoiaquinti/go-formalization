package runtime

import "unsafe"

func GoLeanDescriptorIdentity(f *Func, entry uintptr) (descriptor, rawAddr, infoAddr, low, high uintptr, module, matches bool, start int32) {
	finfo := f.funcInfo()
	want := findfunc(entry)
	lower := uintptr(unsafe.Pointer(&want.datap.pclntable[0]))
	return uintptr(unsafe.Pointer(f)), uintptr(unsafe.Pointer(f.raw())), uintptr(unsafe.Pointer(finfo._func)),
		lower, lower + uintptr(len(want.datap.pclntable)), finfo.datap != nil, finfo == want, f.startLine()
}

func GoLeanNilFuncRaw() bool {
	var f *Func
	return f.raw() == nil
}
