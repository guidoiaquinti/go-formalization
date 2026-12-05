# Independent review of `go/constant.makeFloatFromLiteral`

**Verdict: FAITHFUL**

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/FloatLiteral.lean) · [Comparison](../../../../difftest/go/constant/float-literal/check.go)

Evidence SHA-256: `f8bc6639192daad8a04fae0d46ae15d5a97a5ebab03df516ce53c83a91967356`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `63b5e9dfdf2162551c21300a9d0baa28b1d97f4148ce91cc15ab50c09bdba248`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a42d4410cad97ccbc149e7400fc22bd2514c481d58d931b1c9fba6742d1a9d65`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `aa4ae66257a12ba7a8bb5c5dd62112d45ef1cca66a470e5ec2247183869926fd`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `54f63f77830e2b42d9b7cf5e439249a08b3fc816bc44a1a4f73c929efb97336c`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `68cfe70c44157189ae822777cfb5279b88d8ee5458de76f90442ba9bfb3a9fbb`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c9b30b3bfe1feb0b84497a227e85d0f67f5bcce1147ae0be9e88e019b0bd0bac`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `0f1e1e1516113d2a3d14507b889563f5210bee05009dec9a874a567f34f0f753`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `cfefdc93a1b6141a1a1ed1632810d53e7f8fc07f68666250e8d2370917a44a6c`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `3fd17f9edcb2f0f6c0d30430200d18d5a3e3d866716af444148d1cdd37034f08`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `ec806510d997ce1556745201b9d7e854d73fb2a8ed01741f91efa83b88cd9c86`.

The pinned function first parses a 512-bit float. It attempts an exact rational only when the rounded exponent is strictly between -4096 and 4096. It normalizes parsed zero before the rational parse. The Lean model distinguishes that rational, retained float, unknown infinity and absent parse result. Seven independent fixtures passed against the Lean executable and exact private Go entry point. A pinned-source overlay accepting both exponent endpoints failed on 1p4095. The differential matched 473 boundary inputs and 60,000 samples at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. Extremely large exponents and scaling-limit behavior are outside the claim.

Run the registered control with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/float-literal/review/main.go`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
