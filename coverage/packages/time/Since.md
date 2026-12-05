# Independent review of `time.Since`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ClockRuntime.lean) · [Comparison](../../../difftest/time/clock-runtime/check.go)

Evidence SHA-256: `97bc5736ed2dd404deae7c335f51c5a3849e384f0fdccc5a81ab1037e271f282`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `925419504c032cee539705b0eb60a53017d4ab6563b20e61043df6fe70b00cca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69833a9ec28b57a14fc13a6b464ef0ca742324709e0d10b9fa12198deebcb63d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b629e1b38bcd4602d8de362622a87b0a91e7be8e0b30ba1d2607a6cc9eaae5f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66e470915646347058c76515e32fcb6c62debe2eecdd6f7b3450f0ed13f75604`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66f9e51fd71a44821739866d8c765e4d03d7b8db1bdb5f39e7ab733f6b89b6d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `339f63607293d73af7af95e4a5ae9b82781076fef38203ab09b18f08445ef5fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fe3883900a8c61061545ab1b2ea5e5842e42360e27b0a6ca7e8e2c1119ad3b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ef48529c79a7d12a8b66cbee3c82ab6cecbba7aa624acc52a8fa779d274a197`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a66cedc005e0239daf56aa65e2d9d6235c78a1e5b47d819dec97cf5a74a8ebd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17a7af5d291a9f8d8d74cb55aeb7788bf37a758ab708efe60e7e7c190c0ad8d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d51d00395305c3e4891b0ddbe8988aa7bdd7c677b1064dd0d6bf91463857b15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92fb4ca591dbb8d7ad1c2c77a3a2dfdde593c98d7b99655e8678d32c5c59228b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4bfab86bd072057ce141b578449454f58e59983fecb0eac9ede9d5987a1176d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cd7fa8f64be6d1d687bc60c1faab41a83f70b57552a0661fd37f0c722ed802a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `986f286e50dfd05d8ca9f89edef75f69fe23b92d815c92941fe84063cec99e8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1129052490071265cd65d2dee44dc0caab4a52d6dfa9f553140fcf9f9014eab`.

The bubble takes Now().Sub(target), including when only the target carries packed monotonic words. The independent controls check exact signed differences and both duration saturation endpoints. Native tests stay inside the deterministic bubble; the live monotonic shortcut was inspected at source level.

I inspected Go 1.27.0's pinned `src/time/time.go` and `sleep.go` and replayed `go run ./difftest/time/clock-runtime` on darwin/arm64. Native Go and Lean agreed on 588 fixed and 60,000 sampled rows using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/time/clock-runtime/review` checks five literal observations and rejects seven mutants across the batch. The native observations use serial fake-clock advances inside synctest, including nil, empty and prefilled channels. Platform clock sampling, asynchronous scheduling and runtime timer integration are outside scope.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The source uses the wall-clock subtraction route inside a bubble even with a marked target. The control covers signed-duration saturation and a target whose marker would produce a different result outside the bubble. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 588 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `7ad519c524014a55afa0ea0577499b656ebda943b6b3f4b89f0b61c1bddad081`.
