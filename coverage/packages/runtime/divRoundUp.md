# Independent review of `runtime.divRoundUp`

**Verdict: FAITHFUL**

Evidence SHA-256: `71826c6b05f1a5daf872c6533518947d254172aafbf734c488dff4a3749e38b2`

Go 1.27.0 computes the numerator with native-width unsigned arithmetic before dividing by `a`. For nonzero `a`, the Lean sum minus one is nonnegative, and reduction modulo the native word size matches the Go wrap. The theorems cover a zero divisor, the quotient when the numerator fits, and the 64-bit wrap to zero at maximum `uintptr` with divisor two.

The registered differential called the pinned Go declaration through a runtime test bridge on darwin/arm64 and compared it and Lean with a widened arithmetic oracle. It matched 166 boundary cases and 60,000 sampled cases at seeds 17, 2718 and 65537. The native fixture recognizes the runtime's integer divide-by-zero panic.

The reviewer control passed eight literal cases on native Go and eight cases at each Lean width, 32 and 64 bits. Floor division failed three cases, overflow-free ceiling failed two, and replacing the zero-divisor panic with a zero return failed two at each width. Run the control with `go run difftest/runtime/div-round-up/review/main.go`. The 32-bit control was replayed through Lean.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
