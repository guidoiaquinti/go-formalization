package reflect

import "unsafe"

func GoLeanStructField(t Type, index int) StructField {
	return (*structType)(unsafe.Pointer(t.(*rtype))).Field(index)
}
