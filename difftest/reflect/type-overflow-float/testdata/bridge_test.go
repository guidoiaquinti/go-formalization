package reflect

func GoLeanRtypeOverflowFloat(t Type, input float64) bool {
	return t.(*rtype).OverflowFloat(input)
}
