package reflect

import "unsafe"

func GoLeanInterfaceNumMethod(t Type) int {
	if t == nil {
		return (*interfaceType)(nil).NumMethod()
	}
	return (*interfaceType)(unsafe.Pointer(t.(*rtype))).NumMethod()
}
