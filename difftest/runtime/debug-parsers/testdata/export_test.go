package runtime

var GoLeanRuntimeParseDebug = parsegodebug

func GoLeanRuntimeDebugTelemetry() (int32, int32) {
	return debug.tracebacklabels.Load(), debug.profstackdepth
}

func GoLeanRuntimeSetLabels(value int32) { debug.tracebacklabels.Store(value) }
