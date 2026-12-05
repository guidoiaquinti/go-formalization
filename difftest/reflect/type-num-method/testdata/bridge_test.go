package reflect

func GoLeanRtypeNumMethod(t Type) int {
	return t.(*rtype).NumMethod()
}
