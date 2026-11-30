# Independent review of `math/big.mulAddWWW_g`

**Verdict: FAITHFUL**

A maximal incoming word advances the maximal-product high word by one and makes the low word zero. Dropping the incoming word changes all four fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean agreed with the shift-and-add oracle on 3,430 fixed and 60,000 sampled cases using seeds 17, 2718 and 65537. All registered theorem pairs passed the scoped Lean kernel audit. Four independently derived literal cases checked the native and Lean entry points. The restored executable passed after the injected faults.

Scope is valid native words and equal-length word vectors in the recorded domain. Native checks exact alias modes, unchanged disjoint inputs and spare backing. Offset overlap and other native assembly profiles are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/word-multiply/review
```
Evidence SHA-256: `38042f4db0c847730e614c9a48721cb802fc09eb88ec0d91f7b0e6ee7fe59ef9`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2c83bde9f8b76f706d095830daa71584390e9f399387f7b8fee1e53756b0cb1a`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e49de54a3961ce47bb081bfd441a2af7b7453a458f6c964a803b75bacfa30f76`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `af813adc607acb4cda58d9567141694af008274a56e451066c67dcebb9560fdf`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4731e30a1ca6b4afa48b49f77c5f2478bad6a01748e00bf7378f64a88bcc436a`.

I independently replayed 3,430 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered independent reviewer fixtures passed. The scoped files match the isolated replay and retain the native word-width and alias limits recorded below. Previous digest `fc8e0cff804c63452e1686552fbbbb4869ecda4e350d1fd95d2b6177dd99320a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a071065313d7dc0a13c47c003e375fb7bb1f623685973c8e9121ef9b880db84d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4b0a01cc00c1cf58ec5845b2d24d3640fda340045ccbffdd4279a6521d6f162`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5e03cb906da1deb2df4508ef5276259b054e4105686fce0230595d6515cffea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebdc310675292fc1fae7d4767daa68df6d93bfb136cf4376bcbb9c42e59be351`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0942892ad313d669334038d585f28b170e7f43ace81c83210becbd8601cc38c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc56e67e4cef3e8d6ea76d3379bc5f98b851651818937a11b1f75d88556e7bfa`.
