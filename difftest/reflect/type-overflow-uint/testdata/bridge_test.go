package reflect

func GoLeanRtypeOverflowUint(t Type, input uint64) bool {
	return t.(*rtype).OverflowUint(input)
}
