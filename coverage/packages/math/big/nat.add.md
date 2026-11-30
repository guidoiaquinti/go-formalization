# Independent review of `math/big.nat.add`

**Verdict: FAITHFUL**

Adding one to the maximal word in a same-start aliased destination stores the carry in the extra word and returns a two-word result. Dropping the carry changes one fixture.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 2,700 fixed and 60,000 seeded cases using 17, 2718 and 65537. The scoped Lean kernel audit passed for all three registered properties. Five independently derived literal cases checked pinned native and Lean observations. The restored executable passed after the injected faults.

Scope is canonical magnitudes, valid fixed-length addTo windows, and the recorded exact alias and separate storage cases. Native compares the logical length, nilness and observed backing. Partial overlaps and insufficient windows are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/nat-add-sub/review
```
Evidence SHA-256: `e89d1903398a31685b6e35d8a9283880315cc134cdfcbd5d8df83ec153231f3e`

I independently replayed 2,700 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `741170e896e3a5669e5699ffbc87e728f5480dcab7d28999ac6500045a5c07a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e4f14b65771f7ca3073d1e68da8f146f4b90d2839ce29a58ea8f835c8a1d330`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a5f98e8b06af67d174f167e7504ba2266a0d1a514f38f9fd54a41b5fe2a866e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6034648dd63efe414de0bb099463c13b286501a5ed52f29827df76a5881166c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f25c50b633a78cee294c4fc073cdaec9dc71627e26c19eba9addf2fb01566b06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4befbe0aa372af887f1ef0312c916bc38e9233e86a84effea021c9410248a496`.
