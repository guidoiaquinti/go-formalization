# Independent review of `cmd/compile/internal/syntax.Pos.Cmp`

**Verdict: FAITHFUL**

Evidence SHA-256: `dac71743b33283919aa6403cb4cc2f518c33dd05ebc3d48e50b9d48c42ca0915`

## Independent review, 2026-11-28

The source orders the relative filenames lexicographically before stored absolute line and column. Returning equality for every pair fails two fixtures.

The pinned same-package Go overlay, independent position oracle and Lean matched 1,800 fixed and 60,000 sampled rows under Go 1.27.0 on darwin/arm64. Seeds were 17, 2718 and 65537. The four reviewer fixtures passed.

The preceding digest was `0f3bdc8e45a4c53369be076d946d18dd64aad4dcb84bf38bf1eefb9c3a091519`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b951e2279cf9311d9a18b4f4429192cbe0924af1d0ebbf2eb7ed6d51d0c39493`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df271aafe1c2067b0373240b01d6eb9b084d93fc2056f0040669d21733058810`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c85b077d2f794a82409dfc2bbf015f54ab785ffb44d0457ee60e86e17a50358`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45f9fb22d2e3b40b9d44e3ed82b71bf0ace095ca5a696833d71e682703a5a073`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d79f5e446433f1d747176cd442fc826d4d2b40dd91c510215dc9b64ddc8d23fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6315453fda7c12a69b9d752047bbc274aa37d5eb49c67b58f7421877bfbcbafe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b59e76fa6d2dba7f720240f3fcc4139e2cc5a30a3eb7699550a5a054d5d4b5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46212421b560bb69bc188f10d8177962c8799371be46baa27d4f4344ce8b1971`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fcc837cdb6f4c78d40f99a9f678cd788940c3c9de9c4991c6959f2c7baa26ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `841f977ff8d0353eb557c0df10160e11eb1d3932ecf7e0d00eaf0fd735d1c607`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a59bc0d571485f7f44c62c06d61463fb4150e2b605dbe5a3f4ed65f4f5ed2fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f196eae901bc85ef2e050d26e7b848a034e2bdeceb884c9af093fc6faef828a`.

Orders by relative filename first, then by stored absolute line and column. I checked native position saturation, self-referential file bases, nil defaults, and immediate directive anchors. Display uses relative coordinates and adds the absolute bracket when the rendered fields differ. Comparison uses relative filename and the stored physical line and column, so bases with distinct identities can compare equal.

Pinned Go 1.27.0 and compiled Lean agree on 1,800 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Four independent literal fixtures exercise the saturation edge, nil and self-rooted bases, nested directive identities, physical column ordering, and the UTF-8 rendering witness. The reviewer checks reject a changed result for each declaration. The claim covers the declared ordinary in-memory position profiles and coordinates at or after their anchors. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/syntax/position-display/review
```

Evidence SHA-256: `Evidence SHA-256: `2d76db6829955a9523d37e1aa1345c5008a4ce9ae22767b47b0d927352435183``

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
