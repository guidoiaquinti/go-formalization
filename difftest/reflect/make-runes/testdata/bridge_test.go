package reflect

func GoLeanMakeRunes(source Value, runes []rune, target Type) (Value, uint) {
	result := makeRunes(source.flag.ro(), runes, target)
	return result, uint(result.flag)
}
