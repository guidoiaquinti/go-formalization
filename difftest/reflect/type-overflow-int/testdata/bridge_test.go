package reflect

func GoLeanRtypeOverflowInt(t Type, input int64) bool {
	return t.(*rtype).OverflowInt(input)
}
