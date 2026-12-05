package reflect

func GoLeanMakeString(source Value, text string, target Type) (Value, uint) {
	result := makeString(source.flag.ro(), text, target)
	return result, uint(result.flag)
}
