# Independent review of `math/big.Float.Mul`

**Verdict: FAITHFUL**

Evidence SHA-256: `d0fd13a40a56b4c1a633ddd009cd2a54901e527519eba8cb95eb6c039d379fa1`

I independently replayed 8,192 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The independent control passed. The scoped Go driver, Lean model and controls match the isolated files. The recorded width and input limits still apply. Previous digest `ed35f651653ffb9fe703a4482f37e2f40f1126150bd933a2ffed01e55afd165b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50dd9a116d7bd70541d43c5cf81e47856a0087470cbdc5f3a952ffba141d9459`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f89ae54bc4abc8a3a317734cb61b2fcdb5a00d82c972926352527c221d9a978f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd579951a9b298223cc7d234bd520241063e3076de4f8735d2ea385617ec3105`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c6a364bdc8808b1d5edc966f80ea42f406cd6abe1e1586c872f56d2504c0129`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cc4c2d8e9c0654dd67d449ade46ab5d2418462e7cb97ed8abd8687dc826c3c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b331e28fcd35e45fa4bf8049352c44dc04776a81df4cbc43246c3d5a0a09a06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a49a652da2351ef57e3d0b5b8226b8a00bb6dc56118d55f5bbe173a6cd140fd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e008e6bce2594179e2111f01b56540e7adbadafde43e144f8b9b60acc83c6b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d1b33a6b1862b516bc2138cc75c104587417dedab6073dc6956f45763843fb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `705b665227bb7013181de0ba9028471905cb4f4471ebd031641228d7741e3a4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91f984194864210ce5e14b91666104b4abfca1ea340cd8619193855ed4ef1354`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dadf8186b89d4e9840696b2fa66c600908573021e0842568797a6a8871228e43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `143a548d385e0cd3795fde41481da679b84698fd22fbc72abbf0266e08ed71d5`.

Multiplies exact dyadic operands then rounds with the receiver precision and mode, inheriting the greater operand precision when needed. Uses sign XOR for finite, zero and infinite products and raises ErrNaN for zero times infinity. I checked exact dyadic arithmetic, the receiver precision and mode, signed zero and nonfinite results in the pinned source. The native observer compares sign, value, accuracy, panic type and message, post-panic receiver contents, returned pointer identity and preservation of distinct inputs.

Pinned Go 1.27.0 and compiled Lean agree on 8,192 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Seven independent literal fixtures exercise directed cancellation to negative zero, directed precision rounding, zero minus a rounded number, all alias profiles, and distinct infinity error cases. The reviewer checks reject a changed result for each declaration. The claim covers the registered exact dyadic range and signed zero and infinity. Exponent underflow and overflow are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/math/big/float-arith/review
```

Evidence SHA-256: `Evidence SHA-256: `11993e1c731d4954e5d985a917c470a50f5a69a72d05778de3ebbd4641fca1c6``
