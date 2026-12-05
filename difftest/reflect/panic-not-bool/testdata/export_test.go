package reflect

func GoLeanPanicNotBool(v Value) { v.panicNotBool() }

func (v Value) GoLeanPanicNotBoolProbe() { v.panicNotBool() }
