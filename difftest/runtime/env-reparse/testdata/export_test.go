package runtime

var GoLeanRuntimeEnviron = environ

func GoLeanRuntimeReparseTelemetry(env, defaults string, labels, allocs int32) (outLabels, outAllocs int32, safe bool) {
	// In the owned subprocess this unselected runtime control must already
	// hold its zero default and stay there when unseen settings are reset.
	if debug.panicnil.Load() != 0 {
		return 0, 0, false
	}
	oldLabels := debug.tracebacklabels.Load()
	oldAllocs := debug.traceallocfree.Load()
	oldDefaults := godebugDefault
	depth := debug.profstackdepth
	defer func() {
		debug.tracebacklabels.Store(oldLabels)
		debug.traceallocfree.Store(oldAllocs)
		godebugDefault = oldDefaults
	}()

	debug.tracebacklabels.Store(labels)
	debug.traceallocfree.Store(allocs)
	godebugDefault = defaults
	reparsedebugvars(env)
	return debug.tracebacklabels.Load(), debug.traceallocfree.Load(), debug.panicnil.Load() == 0 && debug.profstackdepth == depth
}
