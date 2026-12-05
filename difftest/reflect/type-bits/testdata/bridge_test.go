package reflect

func GoLeanNilRtypeBits() int {
	var typ *rtype
	return typ.Bits()
}
