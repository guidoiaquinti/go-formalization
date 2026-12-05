package reflect

func GoLeanCanRangeFunc(t Type, arity uint16) bool { return canRangeFunc(t.common(), arity) }
