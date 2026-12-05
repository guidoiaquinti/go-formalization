package reflect

func GoLeanPackedNumOut(t Type) uint16 { return t.common().FuncType().OutCount }
