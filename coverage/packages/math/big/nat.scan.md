# Independent review of `math/big.nat.scan`

**Verdict: FAITHFUL**

Auto-base preserves the octal-leading zero fallback and records misplaced separators while retaining the terminator. Explicit base rejects the separator as a terminator, and uppercase digit values differ between bases 36 and 62. Forcing base ten in auto mode changes two fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean agreed with the comparison oracle on 2,480 fixed and 60,000 generated cases using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed all five registered theorem pairs. Eight independently derived literal fixtures passed against the pinned package and Lean. A temporary fault build failed as described above, and the restored driver passed again.

The recorded domain is ordinary integral grammar with valid bases 0 or 2 through 62, raw byte strings of at most 81 bytes and strings.Reader behavior. The native comparison checks result values and the indicated stream suffix, plus receiver identity on successful methods. Fractional scanning, custom reader failures, invalid bases and post-error receiver state are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/int-parse/review
```
Evidence SHA-256: `476cc4e90840242508a3c1746633a6552b4bc9e605e1741b2dd9005535794f37`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `67c9200389b2a9f25b89df262727495697f228361d30d7f8e0a90666e54d86f4`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `effcd9e44af0a81e3cef7cda7f87152916efba66e241305d74bf7c6584337662`.

I independently replayed 2,480 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed, and the previously recorded native and modeled profile boundaries still apply. Previous digest `7bca56470c5daa44b25f3bd392a5ec89a058a0b3d036460fc11b43bce3d8365e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e93cd3346d8560da33ace54b5309ad41ad8f4852d06ab602d04c9eea03e75324`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3daa627be9580c8b177b101f9c1a0d668439ea48b5fe3dc2d8a20176107f0bdd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd9fcf0b4650d55600550e0a5a08073461d26b42c9bdc186262ee9f36fc2e5b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9388fb9515dc784e952d75594376815298aec8490cecdf4726346cfe4af2aed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e011aec7fe4f5356a94fe5f45f5244bd704fce00a39f3309e844632b2f5a9af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `069656706ed3a8d783b229e1d3c66b713ad744bcfdd67aaa3ebdea072aef2a43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `310d9a514631ec0f31e593201b0bb66b60f291ec4081c5ff565a20a030cc6c34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d69523d4fc1121feef081f4fbb86047f135a111fa56bd87c21d3b62b55c25739`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa12d3276dda9506c064048bb05bfcbf72dcab08b45efb59e0c528b5272c6c43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8e41ebeb8fd8216ae62c3ad1d4086b0129a00c999ba1f489f3553891aef4313`.
