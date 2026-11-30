package time

func GoLeanNow() (int64, int32, int64) { return now() }
func GoLeanInterrupt()                 { interrupt() }
func GoLeanNativeMonotonic() int64     { return runtimeNano() }
