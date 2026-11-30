# Independent review of `math/big.Float.round`

**Verdict: FAITHFUL**

Reviewed author commit `d5e790f` against pinned Go 1.27.0. The kernel theorem checks the nonfinite accuracy reset. Replay exercises the finite path, including half-even ties in both signs, sticky increment, truncation across the word boundary, and a carry into the exponent. The MaxExp fixture verifies that overflow returns before clearing the residual low bits. The scoped kernel audit passed.

Pinned native Go, compiled Lean and the rational oracle agreed on 1,944 fixed and 60,000 sampled cases using seeds 17, 2718 and 65537. Ten independent state fixtures reject eleven incorrect observations. Native replay used darwin/arm64, normalized windows of up to four words, positive precision, six valid modes and sticky values zero or one. Allocation, malformed input and other native word-width profiles remain outside this replay.

Run the [reviewer control](../../../../difftest/math/big/float-round/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/float-round/review`.
Evidence SHA-256: `ce74f7e0af283f92c8b98e146dae2fd9f198efd8b79cf7570aa1098bd1848021`

I independently replayed 1,944 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The independent control passed. The scoped Go driver, Lean model and controls match the isolated files. The recorded width and input limits still apply. Previous digest `5134f093581769a0c8f646a3b77fd659e17e689cec12081f5d74aedab2636073`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8c3fd5cbb8a3cef61ce91c72c25a96b4da1182ee0663d93644ab150cbc4054b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09d9a01c3af927ba0d8483c254fb4c3b7051dcfe0e508a46b8d65e78621fe5e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54970212e8f07c740c9f2052a99806068c75cbe93b94004d4db4bc6d239bf4af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46c60ae482a6d5ef2079f9ba0938470a55274b8d78054b9561349f5c72c43d66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e9eae5dd2fa3d4dd37b2d9f57f6ba3ed0282535e02319d22f9d5390a17e0c35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6745e34a5765e839a345b45d68fdb721f95590c909a957df7b3114b104a46186`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d6278f4a30e07355030d27bfe7d97dd707d46183b204bdfb14347f62de1ecb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fe93113725e78a04d790fe8a058b2ea76ee22b7678df2d7be7472ced46a4397`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `276c5d4a22a92b60225409feb63f6eb84d87c67de6badad25560d27ae88eeba7`.
