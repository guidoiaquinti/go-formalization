package reflect

func GoLeanKindDescriptor(t Type) (kind uint8, flags uint8) {
	descriptor := t.common()
	return uint8(descriptor.Kind_), uint8(descriptor.TFlag)
}
