package reflect

import "unsafe"

func GoLeanInterfaceMethodByName(t Type, name string) (Method, bool) {
	if t == nil {
		return (*interfaceType)(nil).MethodByName(name)
	}
	return (*interfaceType)(unsafe.Pointer(t.(*rtype))).MethodByName(name)
}
