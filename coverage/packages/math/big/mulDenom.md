# Independent review of `math/big.mulDenom`

**Verdict: FAITHFUL**

Empty denominator storage acts as one on either side. In both-empty storage the product magnitude is one. Treating empty storage as numerical zero changes three fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean agreed on 4,096 fixed plus 60,000 sampled cases using seeds 17, 2718 and 65537. All four registered theorem pairs passed the scoped Lean kernel audit. Five independent literal fixtures passed against pinned Go and Lean. Native exercised disjoint destination and destination aliasing either operand on both multiplication helpers. The restored executable passed after the fault checks.

Scope is normalized magnitude storage and independently supplied sign fields, including unreduced rational values and empty magnitudes. Distinct objects whose raw slices overlap and allocation behavior are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/rat-internals/review
```
Evidence SHA-256: `6f05929de53368cf9f6db69646fc1b18a07918bc8cef4aaa07485d7c9a1ad325`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1f6eb1b7798a3f19f3bead0297c6bca16a92dbb39911311eb03346111735dd92`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `228ac4e8ec56892a25910cce7ad3ef94d6460643302af7a7eff077c889b3b000`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `22a7cc11c816b167d32d1a176f4324e6afab67c16ddd4ef8d15055aeb865ffc1`.

I independently replayed 4,096 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The local models, Go drivers and controls match the reviewed files. Previous digest `882f2467f1c6b005f99d620be436508cd601701867feff5ad798a8a0be288666`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2b6f9b04aec2a46696a894f743d0497acdc7352e5d185bf2e33eb814f5c6aaf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1099fd2e853c9cead3ad5cdf403adc713ec764280e17ffc114e1a3a6143951c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f2f86c072dfda57af1d7502975559e819cd8a92d21c8f32f44c4056884791ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61bcdf9f886a669fb90963f3e3dba3719c4d4c56ad3c2b7b11193a1bc2a80c84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f32b544bf5cf879646be4cb0a8b439770207fe5185984fb7704b1ec9b38b5ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72348d7e44f06e9def5c34468805d6db4584b03b47207b669884bd912adb26ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46a6a820fd01c1da984c861f8634c166e9352bb809dd31977fe98db50bf42d00`.
