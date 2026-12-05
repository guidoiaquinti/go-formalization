package reflect

import "unsafe"

func GoLeanStructFieldByName(t Type, name string) (StructField, bool) {
	return (*structType)(unsafe.Pointer(t.(*rtype))).FieldByName(name)
}
