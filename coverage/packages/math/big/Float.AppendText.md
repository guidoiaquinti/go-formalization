# Independent review of `math/big.Float.AppendText`

**Verdict: FAITHFUL**

A nil receiver appends the literal <nil>. A nonnil receiver delegates to shortest general formatting. Both paths return nil error. A literal binary prefix survives unchanged under both sufficient and insufficient capacity, with reuse observed for the sufficient cases.

Pinned Go 1.27.0 and compiled Lean agreed on 62,240 shared fixtures on darwin/arm64, including 2,240 fixed and 20,000 sampled cases per seed for 17, 2718 and 65537. The independent control passed seven literal cases and rejected six altered expectations. The scoped kernel audit passed the registered properties. Scope covers bounded exact dyadics, signed zeros and infinities, nil receivers and arbitrary initial byte prefixes where applicable. [Independent control](../../../../difftest/math/big/float-text-wrappers/review/main.go)

Run the control with `go run ./difftest/math/big/float-text-wrappers/review`.

Evidence SHA-256: `44672156380ff30c36ed85388b6f715306f677bdbb0ce5cc0621de77bce0d3cd`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5481a0c220725a5df71786d78449aaca066d76c01adbd2d4653a236b497150f7`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3f00d3447c8c57d6d17780b2a6635e0b0c90824038a5a207b215d657ab05859f`.

I independently replayed 2,240 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed, and the scoped files match the isolated evidence. The previously documented input limits remain in effect. Previous digest `743ee75b07e9c80d98f8bc1eba01383c3731800a3d9fd5db44997a9bce7679ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc0410a63aca0758a797d60b85705dc8a0e498c36558659efd78ae87d612fd90`.
