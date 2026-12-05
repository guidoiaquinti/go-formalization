package reflect

func GoLeanRtypeOverflowComplex(t Type, input complex128) bool {
	return t.(*rtype).OverflowComplex(input)
}
