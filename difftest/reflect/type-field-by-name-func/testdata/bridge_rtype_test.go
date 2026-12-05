package reflect

func GoLeanRtypeFieldByNameFunc(t Type, predicate func(string) bool) (StructField, bool) {
	return t.(*rtype).FieldByNameFunc(predicate)
}
