package reflect

import "unsafe"

func GoLeanStructFieldByIndex(t Type, index []int) StructField {
	return (*structType)(unsafe.Pointer(t.(*rtype))).FieldByIndex(index)
}
