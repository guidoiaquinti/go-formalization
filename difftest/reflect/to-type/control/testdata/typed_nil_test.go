package reflect

// A typed nil demonstrates the interface distinction without constructing
// or dereferencing any nonnil ABI pointer.
func GoLeanControlTypedNilType() Type {
	return (*rtype)(nil)
}
