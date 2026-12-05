package reflect

func GoLeanMakeInt(source Value, bits uint64, target Type) (Value, uint) {
	result := makeInt(source.flag.ro(), bits, target)
	return result, uint(result.flag)
}
