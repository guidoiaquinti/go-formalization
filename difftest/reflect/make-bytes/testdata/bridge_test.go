package reflect

func GoLeanMakeBytes(source Value, bytes []byte, target Type) (Value, uint) {
	result := makeBytes(source.flag.ro(), bytes, target)
	return result, uint(result.flag)
}
