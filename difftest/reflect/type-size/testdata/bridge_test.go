package reflect

func GoLeanSizeMetadata(typ Type) (size uintptr, alignment uint8) {
	descriptor := typ.common()
	return descriptor.Size_, descriptor.Align_
}
