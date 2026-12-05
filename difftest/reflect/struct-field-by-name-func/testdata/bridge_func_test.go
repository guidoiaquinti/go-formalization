package reflect

import "unsafe"

func GoLeanStructFieldByNameFunc(t Type, match func(string) bool) (StructField, bool) {
	return (*structType)(unsafe.Pointer(t.(*rtype))).FieldByNameFunc(match)
}
