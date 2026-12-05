# Independent review of `time.now`

**Verdict: FAITHFUL**

The native linkname returns the real wall seconds, nanoseconds and monotonic counter from the runtime. The test brackets both wall samples with the host syscall and compares the monotonic readings to a real counter window outside the synctest bubble, while the public clock is advanced on its fake timeline. The controls include a nonzero subsecond advance, a crossed second, and a two-day fake advance.

Pinned Go 1.27.0 and compiled Lean passed the shared suite of 22 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64, including 60,006 direct clock receipts for this declaration. Six literal controls passed and rejected six altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/time/native-clock/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/native-clock/review`.

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/NativeClock.lean) · [Comparison](../../../difftest/time/native-clock/check.go)

Evidence SHA-256: `70f48a586661a35c2f0b6f98c3437657fe433171271d43acb5ee493ec3adebea`
