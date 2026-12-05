package runtime

import "internal/runtime/atomic"

func GoLeanBlockRate() uint64 { return atomic.Load64(&blockprofilerate) }

var GoLeanProfilerTicks = ticksPerSecond
