package sync

import "runtime"

func GoLeanRuntimeProcUnpinYield(depth, releases int) {
	for range depth {
		runtime_procPin()
	}
	for range releases {
		runtime_procUnpin()
	}
	// In the partial-release subprocess, yielding while pinned should
	// terminate with the runtime's holding-locks diagnostic.
	runtime.Gosched()
}
