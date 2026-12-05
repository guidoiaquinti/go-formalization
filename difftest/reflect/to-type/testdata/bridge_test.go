package reflect

func GoLeanToType(input Type) (result Type, sameDescriptor bool) {
	if input == nil {
		result = toType(nil)
		return result, result == nil
	}
	descriptor := input.(*rtype).common()
	result = toType(descriptor)
	concrete, ok := result.(*rtype)
	return result, ok && concrete != nil && concrete.common() == descriptor
}
