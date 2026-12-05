package reflect

func GoLeanTypeComparableMetadata(t Type) bool { return t.common().Equal != nil }
