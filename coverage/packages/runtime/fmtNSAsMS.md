# Independent review of `runtime.fmtNSAsMS`

**Verdict: FAITHFUL**

Evidence SHA-256: `ab3b43854449e7f7eb3381b2e8b59703e2de3530268db4eaf059d7c208b38180`

The pinned formatter truncates nanoseconds to whole milliseconds at 10 ms and above. Below that threshold it truncates to microseconds, then uses one, two, or three decimal places based on magnitude. The zero result starts at the beginning of the supplied buffer. The Lean equations establish each precision range and the output position. Go verifies the bytes, their alias into the buffer, and preservation of unused bytes. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/runtime/mgc.go#L2232-L2251) · [Lean model](../../../lean/GoLean/Runtime/NanosecondsFormat.lean) · [Comparison](../../../difftest/runtime/nanoseconds-format/check.go)

The exact check passed 60,057 cases on Go 1.27.0 Darwin arm64. PCG pairs were (17, 0), (103, 0), and (2027, 0). The independent Go control checks eight literal results around each threshold. Always writing at the end violates the zero case, and rounding would change values immediately below precision thresholds. Undersized buffers and GC integration are outside scope. [Control](../../../difftest/runtime/nanoseconds-format/review/main.go)

```sh
make diff TARGET=runtime PACKAGE=runtime SYMBOL=fmtNSAsMS
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/runtime/nanoseconds-format/review
```
