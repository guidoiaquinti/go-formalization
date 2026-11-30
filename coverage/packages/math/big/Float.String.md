# Independent review of `math/big.Float.String`

**Verdict: FAITHFUL**

The pinned direct method calls Text with general format and precision ten. A direct nil call panics. Literal fixtures distinguish shortest output from ten-digit output at both an exponent cutoff and a longer significand.

Pinned Go 1.27.0 and compiled Lean agreed on 62,240 shared fixtures on darwin/arm64, including 2,240 fixed and 20,000 sampled cases per seed for 17, 2718 and 65537. The independent control passed seven literal cases and rejected six altered expectations. The scoped kernel audit passed the registered properties. Scope covers bounded exact dyadics, signed zeros and infinities, nil receivers and arbitrary initial byte prefixes where applicable. [Independent control](../../../../difftest/math/big/float-text-wrappers/review/main.go)

Run the control with `go run ./difftest/math/big/float-text-wrappers/review`.

Evidence SHA-256: `0b7cfad6ff3e5fe32aa906aa2c2b728cc12a85e1af16f9eb0b39e8512f082549`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `088e40bcc4445b06163fe2479fbd759f6053b6a0b2a7afceb57039a777f7a565`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d474d60caf11d8ccb0e4810e15d8a3acc5ef130a181c2cb62e551be126f8a268`.

I independently replayed 2,240 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed, and the scoped files match the isolated evidence. The previously documented input limits remain in effect. Previous digest `7f8fceeaac688d07b3d95d1a19e80ef4fe165f9d717f2d45698a72562a367dc5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53ff399c26dee87c3e4c1760f7456875016e9758b938694fe3cd1f2eeea220f1`.
