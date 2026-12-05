package reflect

func GoLeanRtypeMethod(t Type, index int) Method {
	return t.(*rtype).Method(index)
}
