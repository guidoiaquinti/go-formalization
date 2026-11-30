# Independent review of `cmd/compile/internal/syntax.tokStrFast`

**Verdict: FAITHFUL**

The direct table slice agrees on the configured valid index domain, including punctuation and the empty sentinel.

Pinned Go 1.27.0 and compiled Lean 4.35.0 matched the lexical oracle on 8,514 fixed and 60,000 generated rows using seeds 17, 2718 and 65537 on darwin/arm64. Seven independent literal fixtures reject nine mutants. The scoped kernel axiom audit passed. The scope covers portable numeric IDs, valid fast-table accesses, signed rune carriers and ordinary ASCII identifiers with at least two characters.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/syntax/token-helpers/review
```

Evidence SHA-256: `aa3048c1d0dea4cf58d036c414d788e8e8bdc2107a72cffc4fb9679e3321c1f5`

## Independent review, 2026-11-28

The helper directly indexes the generated token spelling table using the proven index range. Returning a constant hyphen fails three valid-slot observations, including the empty sentinel.

The pinned same-package Go overlay, lexical oracle and Lean matched 8,514 fixed and 60,000 sampled rows under Go 1.27.0 on darwin/arm64. Seeds were 17, 2718 and 65537. Seven reviewer fixtures passed.

The preceding digest was `aaca8791d938c97b5bf3e4a1293a4ee86c82203dbf27c2f41df4447021bd43e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3683ecbe1cde8848f4e190b741d43264c29b7eadc2a5de7f0a9ac5deda26fab2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2ac8cb11d4188c1ad677a79641a7d99fb4749b5fa3d54f1182e74b82c8ea32f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74b9164847e0147b64c02ad21891d09af9aba691a17ce476e81a59f6f755b9c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `181f6b19099ff90b11e4eae4911f52a854a4f41cfafa9510aa35ef90a3a0db27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59a839eced38ba7308244a74e8f0d64e8aa3ffe4015751bc5cf8fe977d159871`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `598d76974396b3ed0923f7317e0cbd5d83542f38e6ca28ed408a448c839c68c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8d5548d208deeb21c72d2261339ac3989d43f5951ab33d2ec823bbf0686a5a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b32cd074f4954cd5dd51815e4c38585dd3c52d785e842fd52683014661f3a21e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0cd595bcd20fab91fd51a2661616cf565ca195c4f258a07a7c677e6987e29d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bab668b3125f5fd84fa8643cd4cb06cffc7701ce17f721455dc953c8d880ec9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18c91506a3fd98008246c23c4132dc2782a66d1ab8bc37d42eb37d8528279b93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85a50e4425482a431b14233833323f5386c63a2a34d59315747651e1c5aa3812`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a78fff51d99fc188416fcfad67ec2829b6a93199453153089276f493c2aa22d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e959a966bd5dc51939cadf5d73dfb479b594a53e4d32e16f847d874c8fbdfcee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f88b8edb3fe6e075d31bda40b0b55ea2a66ea749af33f38ab3d6dbbe2d6e44ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44ea9c70c24d5a485c730537ea72519af42d22bff932e862c9f0a02f08f90e0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5afee61c82bed68ba137331e17074a4667658c0477ab6d297b61a29c2abd4857`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3370636facf5c90e2fb85236a704847e117dc8df29231683d5495794fab8c4b7`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
