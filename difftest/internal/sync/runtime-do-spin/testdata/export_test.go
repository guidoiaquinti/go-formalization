package sync

func GoLeanRuntimeDoSpin() func() {
	return runtime_doSpin
}
