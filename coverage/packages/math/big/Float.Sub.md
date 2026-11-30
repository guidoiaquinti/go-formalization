# Independent review of `math/big.Float.Sub`

**Verdict: FAITHFUL**

Evidence SHA-256: `10f7820a5f4676db8d400b28a928fa650485c5cc1f9956ee9d9a3988ae6068ce`

I independently replayed 8,192 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The independent control passed. The scoped Go driver, Lean model and controls match the isolated files. The recorded width and input limits still apply. Previous digest `7295e8e2904875c15e5c5208b510c981e929c53cc6496b20af5628985d9dc8b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2899ea80508c3782dad4f14cdf2aa0f583ea899d448f6245e7dc6f347b969453`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c5ea728db559934733f690ae609486a16d7dbdc18af9ca9f5026c1279d8741e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f74087d0ef6453b7aef1137c5760a7fc6a382cde0fd70967cb3ee4edf9bd2df5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c20909c69fafd23ba5b7c8553f70ab565fff74a680e6713dfe2486ae66fe2ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b29f24c25573a8b546e692c7dc87372646a29d312749dfa4f799081e634e69dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cabce5ae82c0890ad3b3e160879f598913f4584c0c85d46a9c3ba377f0f4e18f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e320f2fc8b028b114dec6ee097530257f487d3434d27d4cf8727cb9a90ea42cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57fd4c08a8fd809ed6758f8a9e293c46b830b831df96cb4c20d73201eb3f935d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7b02b2a7c9c7d7787330453d59b2c9537919d8773185efe765e2ab3e49ee512`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9366b292dbc22a1ffd6d221f433892f85aae11fb1d65663c73a7137074dc23a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b80a4ac0b26435486f148f04ae10745ce56dc63863dd5f60aab4bc69596bd87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f67515f87832d421fa070a1a74f5190a19452409c6eb954e422f27be323c13ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36903136f5d21d01198d6dce170f803320ac292ffaf057c7ea51b7cc85c6d74b`.

Subtracts dyadic operands at receiver precision with exact signed-zero and nonfinite behavior, including ErrNaN for same-sign infinities. For zero minus a finite operand, preserves the accuracy obtained before negating the rounded input. I checked exact dyadic arithmetic, the receiver precision and mode, signed zero and nonfinite results in the pinned source. The native observer compares sign, value, accuracy, panic type and message, post-panic receiver contents, returned pointer identity and preservation of distinct inputs.

Pinned Go 1.27.0 and compiled Lean agree on 8,192 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Seven independent literal fixtures exercise directed cancellation to negative zero, directed precision rounding, zero minus a rounded number, all alias profiles, and distinct infinity error cases. The reviewer checks reject a changed result for each declaration. The claim covers the registered exact dyadic range and signed zero and infinity. Exponent underflow and overflow are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/math/big/float-arith/review
```

Evidence SHA-256: `Evidence SHA-256: `e0d0a8924f066e798acadd81765a317a84e1f7cf9b49a6f1e72ef1e46f2a0bfe``
