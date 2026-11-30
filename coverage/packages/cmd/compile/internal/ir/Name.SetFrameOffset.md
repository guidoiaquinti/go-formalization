# Independent review of `cmd/compile/internal/ir.Name.SetFrameOffset`

**Verdict: FAITHFUL**

Reviewed author commit `6fe481d` against pinned Go 1.27.0. The setter replaces the signed offset and leaves the builtin operation, pragma and OTYPE node operation intact. The registered projection or replacement theorem passed the scoped kernel audit.

Pinned Go and compiled Lean agree on 147 fixed and 65,536 field combinations, with offsets sampled at seeds 17, 2718, 65537 and 104729. Four independent literal fixtures reject nine incorrect observations. They distinguish a nil receiver, separate same-valued receivers, unsigned high bits and independent field changes. The native replay covers raw metadata on darwin/arm64. Later compiler behavior consuming those metadata fields remains outside scope.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/ir/name-fields/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/name-fields/review`.
Evidence SHA-256: `2ca6c3027839c84e7c6612cfb230db130b69e7f2fe049d5f7f11df80e69eaf0c`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `f5bb10f206979987bad266a46f6b2f4f5d46d910681822521595e38121d448a4`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `4383b8e4f91255fede0104cdb4310c66a1e3dee639cb7a2370874432f182c7e7`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `0ae0d722c12b775d233e3727958cce09e1b0ee2ea8faed2eb74eadec57c5d0d1`.

The method assigns only Offset_. The model proves the exact replacement and the overlay verifies all neighboring metadata.

The replay passed 147 fixed rows and 65,536 further rows spanning the pragma and operation widths, with offsets sampled using seeds 17, 2718, 65537 and 104729. Four literal controls passed on darwin/arm64 and rejected nine changed observations.

Previous fingerprint `d22457d5089ac63f7a08ba1a7679a100bb3266522236a8e28696e4d1861810ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f7307ad9c043a564aeb43593c30f2b68b08c41d91a8a0034c386022f73201a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73209002b9a11e4182c428e173133cde41b2b3dabf94f729aaf7c6d9fa7b0309`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0eb23173ec6033d174cf39b6f71082cd45e48fe13a5d4602a748c52abc77f08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cf4c543dc85384e100c4b611dd8adc7485dfbbaf7269ee003de86852f74b758`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `720887d2c6557f5654a76639aeafbbe2bf9c0ce0783ba7fd14e65ee32732b71e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `883cafc7f2703906c169d1644fea6c2c6b0b510cb249257fdcc882e06d1c47c1`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
