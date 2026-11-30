# Independent review of `math/big.Float.MarshalText`

**Verdict: FAITHFUL**

The pinned wrapper delegates to AppendText with a nil destination. Literal cases check nil, signed zero, signed infinities and the shortest-format exponent cutoff.

Pinned Go 1.27.0 and compiled Lean agreed on 62,240 shared fixtures on darwin/arm64, including 2,240 fixed and 20,000 sampled cases per seed for 17, 2718 and 65537. The independent control passed seven literal cases and rejected six altered expectations. The scoped kernel audit passed the registered properties. Scope covers bounded exact dyadics, signed zeros and infinities, nil receivers and arbitrary initial byte prefixes where applicable. [Independent control](../../../../difftest/math/big/float-text-wrappers/review/main.go)

Run the control with `go run ./difftest/math/big/float-text-wrappers/review`.

Evidence SHA-256: `50fb529f800544c04e2a00aa4a8cf630716b703d896df47e3a25c4db63560565`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b9fa1df61fa61748f4066f121c0d61b08dbfd12dfd2616883e96d13d1ac143b6`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7190f9f45f12098dc2b1006da6ee790e9471e2f78e2fb49e8b5419082463d100`.

I independently replayed 2,240 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed, and the scoped files match the isolated evidence. The previously documented input limits remain in effect. Previous digest `909f203f03e6fec8601b16f08e6ca58d0e16b45617f67c69805fadc2934e6682`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cfe34d332adf0c7fc08e7349ebfbcedf64a4f8e153ccd9cbf3d1542642d8847`.
