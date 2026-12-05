package unique

func GoLeanRuntimeRand() uint64 {
	return runtime_rand()
}

func GoLeanRuntimeRandTarget() func() uint64 {
	return runtime_rand
}
