# Independent review of `time.now`

**Verdict: FAITHFUL**

The native linkname returns the real wall seconds, nanoseconds and monotonic counter from the runtime. The test brackets both wall samples with the host syscall and compares the monotonic readings to a real counter window outside the synctest bubble, while the public clock is advanced on its fake timeline. The controls include a nonzero subsecond advance, a crossed second, and a two-day fake advance.

Pinned Go 1.27.0 and compiled Lean passed the shared suite of 22 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64, including 60,006 direct clock receipts for this declaration. Six literal controls passed and rejected six altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/time/native-clock/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/native-clock/review`.

Evidence SHA-256: `c51a01bc75707b4fd365d42a4d80d644d59ef3ab3a263d3892fb20beea2333b5`
