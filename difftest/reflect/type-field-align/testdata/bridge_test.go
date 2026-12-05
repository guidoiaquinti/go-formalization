package reflect

func GoLeanFieldAlignMetadata(t Type) (variableAlignment uint8, fieldAlignment uint8) {
	descriptor := t.common()
	return descriptor.Align_, descriptor.FieldAlign_
}
