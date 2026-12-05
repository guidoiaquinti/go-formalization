package reflect

func GoLeanCvtIntString(src Value, target Type) (Value, bool) {
	result := cvtIntString(src, target)
	return result, result.flag&flagRO == src.flag.ro()
}
