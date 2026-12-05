package rand

// GoLeanWithInstalledRand installs a source for one serial overlay test call.
func GoLeanWithInstalledRand(source Source, observe func()) {
	prior := globalRandGenerator.Swap(New(source))
	defer globalRandGenerator.Store(prior)
	observe()
}
