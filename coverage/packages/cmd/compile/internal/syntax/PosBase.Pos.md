# Independent review of `cmd/compile/internal/syntax.PosBase.Pos`

**Verdict: FAITHFUL**

Evidence SHA-256: `a54ff2ee8a49a736ba8f8f25239bff23a524a594ecbc7af57cf7e834a09a371f`

## Independent review, 2026-11-28

The source returns the original anchor and a zero position for nil. The test distinguishes identity of the anchor base, and returning zero fails three literal cases.

The pinned same-package Go overlay, independent position oracle and Lean matched 1,800 fixed and 60,000 sampled rows under Go 1.27.0 on darwin/arm64. Seeds were 17, 2718 and 65537. The four reviewer fixtures passed.

The preceding digest was `30074ea97e08b1884d4d2cdad91dbc4f6afa73d9b70ed608360575c4a5c3f89e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `981ff34adc626c340375728ad2dcd5702ed9e73ca3bfec3b274d86601ae0fcf4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0b28462317b6dfe717b4dabdc8f684469f286abbe56b3eb7ec3e1ae51ea6368`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bfdf739633f075e7663ab7229a54da3dc430434acfba22b2bbf73d5848178a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc85ee5cbbdc5b591b835ad5d9ca3156675a914e8bab5bf62f0e264fb7a5b24e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23a0979bd397bc4dde619ea115d2d824dfef535701f917655b93019ed0543ea4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `209b510df03b263eac8adbecfd07826aaa65ce02a42c6b429472ae0e677fbb26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06adebbe4fe109397e0c5f3be4c7c76821021c83e465b35ce0141493d106f7d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f79971ac967845129ff2bcf4394b0333d64cd4ceefc5c6dc619e3f113a28ad7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74346162ff2ca2e773fa94ff44cdebb0bfb809c4481dd0d939dc7fe09246dea7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1addda3b037500eb097f8fef1e4186d888a339b0c7dc33c77ecf61c1729327b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ff47864eb973361f00bd8febd3922eefbeea7581910a5fda49d89ab9916bda7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02ae024914aecaaa77808b842e09d29553d3d30d36a2ffaa810bc4a6097bcb06`.

Returns the exact anchor coordinates and base identity, or the zero position for nil. I checked native position saturation, self-referential file bases, nil defaults, and immediate directive anchors. Display uses relative coordinates and adds the absolute bracket when the rendered fields differ. Comparison uses relative filename and the stored physical line and column, so bases with distinct identities can compare equal.

Pinned Go 1.27.0 and compiled Lean agree on 1,800 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Four independent literal fixtures exercise the saturation edge, nil and self-rooted bases, nested directive identities, physical column ordering, and the UTF-8 rendering witness. The reviewer checks reject a changed result for each declaration. The claim covers the declared ordinary in-memory position profiles and coordinates at or after their anchors. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/syntax/position-display/review
```

Evidence SHA-256: `Evidence SHA-256: `79547880183e3ffaa2c009979f18c5bb3d3fe43048ef376064f544f760c20a3e``

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
