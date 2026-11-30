# Independent review of `cmd/compile/internal/syntax.PosBase.Filename`

**Verdict: FAITHFUL**

Evidence SHA-256: `0ff4a44185f157052140d0c701ec69e3f610bc56ee875dd215298c74c8b26f3c`

## Independent review, 2026-11-28

The getter returns the stored filename or the empty string for nil. An always-empty result fails three literal cases.

The pinned same-package Go overlay, independent position oracle and Lean matched 1,800 fixed and 60,000 sampled rows under Go 1.27.0 on darwin/arm64. Seeds were 17, 2718 and 65537. The four reviewer fixtures passed.

The preceding digest was `d7eb097e6fdb55986622692557e61836aa7266d55cadbcea17036119359f1a0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3c0d519b256e72008c23a35c1045f5e2e6dc79260c166d124ae8352f52bdea1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `098b2c2b2956c093576144b50761b4c5237eabf8e99f96139d22b0833d2b65c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cc74e56c2fec9cd45557b49b4e6e03778e0ee0e664d4368efe7acf192b7681c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c06d5b4424e1a1f0d065f86d49909198def06810a891a75d0586669f7a1b48d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e1e6f386a52c2807841d847f2b2620a6d78e9866f77c93cb0358647f9c73b51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fe8793ba0b9928c8ab1790fcd2a121b10260a60dba7262bb25373dc5f249883`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66e6eafe66ee541dda5c65e361f0bfde4849c70554d9a4b4823a8785448a8d5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `feaf517c9f0e63f3da92ce0da54b05cf4a96b99435b90f1fec0bc831bbf17acb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbbf31f14cb20db1a7be360defb289b654201940415a2ebeb65a225ca9daecb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a497ec839cb1629308bb250f9f3a09e39266af12295f302332729c90e17d854b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc31df8a74e4f52361d27d23f91a38aee3d8cf200a91241dcae5422dee2add9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `540b58a76853964c3e9579ba2ae87d7d404ce4e07898b29a813eac42142f9318`.

Returns the stored filename or empty for nil. I checked native position saturation, self-referential file bases, nil defaults, and immediate directive anchors. Display uses relative coordinates and adds the absolute bracket when the rendered fields differ. Comparison uses relative filename and the stored physical line and column, so bases with distinct identities can compare equal.

Pinned Go 1.27.0 and compiled Lean agree on 1,800 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Four independent literal fixtures exercise the saturation edge, nil and self-rooted bases, nested directive identities, physical column ordering, and the UTF-8 rendering witness. The reviewer checks reject a changed result for each declaration. The claim covers the declared ordinary in-memory position profiles and coordinates at or after their anchors. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/syntax/position-display/review
```

Evidence SHA-256: `Evidence SHA-256: `7dcea993ca5bb7ef86eaa08a9f02e502af40de85e1561934f2cb3c06cde11b33``

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
