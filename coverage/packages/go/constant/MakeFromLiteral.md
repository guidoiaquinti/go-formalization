# Independent review of `go/constant.MakeFromLiteral`

**Verdict: FAITHFUL**

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/FloatLiteral.lean) · [Comparison](../../../../difftest/go/constant/float-literal/check.go)

Evidence SHA-256: `4230f5cdabac9d12471fc8d8c51bf4ed993f417722e3feec657944eeb16c5e84`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d5e071f0e0b7e41784242c3923c634eb372a39b690387133b2f6bd1d839634df`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2dc0cc8d427802f57f562a3f3ccdfee1f4aed8022c20e10e2dfdbb80d52aa157`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d26c96724d7e9bdfc18a250d4c696819a2da377ce626b5efe979807ed4086c93`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `21f23f6b7f7aaf21b476a760cc8d6e666ff24a48a62a2b72001a9e4e29e113ce`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c4b56c1da9f66ab0b6b05d540eb35d6ba37c74b76aad9ddc54d49334b1c38129`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2db90d8b0ea3e364874ae4576405727156c50963a544e0cc07dfd98db2ee7464`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `334dddbca2860721e7320d6050eac1c9f8bcafee04a90f41c82c7660a4eb8e4b`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `974163fd549b8ca18e7b7f71f3cc4dd01b8d57c6f7b0ac68f34c6102e118165f`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `62009bc6f6dfb0ddcb5df6ae7bba613df1378deca67ba3c27b83549fb2a556e0`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `175423909bdf97a2fa5918a34f63feceb7228538144a7d31cd7621171610f149`.

I checked the token dispatch, reserved-argument panic priority, signed integer fallback, imaginary suffix, and delegated strconv unquoting against the pinned Go body. The fixtures distinguish nil private parses from public Unknown, malformed octal and imaginary spellings, and the preservation of invalid UTF-8 bytes in a string. The character-token fixtures capture the source's delimiter slicing and first decoded character, including 'ab' and axa. A pinned-source overlay requiring all interior character bytes to be consumed failed the 'ab' case. Eleven independent fixtures passed against Lean and Go. The differential matched 1,146 boundaries and 60,000 samples at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. The model delegates the unquote operations and covers their dispatch and returned values.

Run the registered control with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/float-literal/review/main.go`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
