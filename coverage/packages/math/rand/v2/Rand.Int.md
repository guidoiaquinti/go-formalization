# Independent review of `math/rand/v2.Rand.Int`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/Word.lean) · [Comparison](../../../../../difftest/math/rand/v2/word/check.go)

Evidence SHA-256: `6807ace3f1133d71558e10e75fae12bf5b1ba28cb5b616db8854adf3d4eec2d5`

## Independent review, 2026-11-28

Go first narrows the source word to uint, then clears the native-width sign bit through shifts. Lean proves that reduction and records one pull. Keeping the sign bit fails two native-width controls. The comparison covers 1,536 boundaries and 60,000 samples.

The registered differential and strengthened reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The preceding digest was `118507056e493577fb423e289555dd1b0e45fb5c44f8b0e18f39fdf9296602dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d549b0d7569841446d2baa01e3574c155e53db3b97a9f5e71180b41570e4ad3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbc5b962b23656e2fd12760fef02889e04107fc81535a77fe384c9d716ce7328`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `026c839a8bd8e75ae01aadf3731871caf60875e4cb33ba80748d8d22619253d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68f035ebcaa1654e90ca41a28dd0a57da4484a967510905cadf1338309d70a79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb2db88d97f432f798abd89263bef23f29a0e68149ef8b286efc59f8c3441388`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8a053636e93a58fed94ad582e046229e36cde666effe379e7315be9076b29f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c869ae347c1d112276cf34b120107e0abacd453a0ee27f7ebbc0c1401ef8f8a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b947dd51fb73aa3690c595d00f1c0c3613a57e7581de7e495e3c77bdd5c1339`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5878421ef1fa446ec99bf6deff4af8c1e048d90224c2923628cd8fa0a74db936`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a39b4611a4f3b287b093ce39a005eb51ad479cf25a9ad05a7c8a8e039bc2d58d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3777dc9a52a532f94b2d33d13c22e333854ecfba927984e4e69d991f5d1d9196`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b88bde1079502fa9007e05862c31d673a11c9db8d670f674cc2e7b3e802cd5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62b4443987b5c21722c0474f6a2e9853a6c8b2789b448ac916fb285a78d17b5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4243a5cbd0e7c65326124120d6d543a2f0b28f7963dd7b1968a31298da40edd2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c7cfefcb12089178deb0457a49ecf8988323036877a0e5488a00373232e0eef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `323f751aae80731198b3db85861f855d3f5c0a1d365f9bef6e8d00a7f52b9f15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b25f22e6b570a1e90f8a6470ddb34c0c54ad85f9b191fe892f4b61fcda7f8e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75cfe9306fc7f8128dad4e38b94fbc4f7aa520a9fc2a420a405678602b828ea0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69107ff2ec86079a6a847aee79aa796fc5f270ea3489662a99d7d8b2fab3e825`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3f689963d94bbcdc713cca368166f27aaf0cac07370403a9212b0232be1f2b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5b2b80f3f258805ae488dba237f92283383e173763d1faf8bff57298805d6d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cef045fe54c1afe37a59f4f1e8869a6b5302ac4a2a2171cebae242e104c9991a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4becc94227ba83b0dddfba3732ce1f2d4e7943b4381f846c6a1871a4adbc33e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e302af093f153c26cede985b29ca53a8185a813894921eb4adf355ca4ce5f6a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ecd4f73565db728073ef477bbaeef15854055633939c72e60067a2ee7c2b452b`.

One draw takes the native-width low word with its sign bit cleared. The native replay used a 64-bit int. The native controls verified the identical source panic object after exactly one pull and nil dereference without a pull for nil source and receiver. All 61,536 author cases and 69 independent native and Lean cases passed. The author seeds were 17, 2718 and 65537. The reviewer control includes zero, all ones, and all 64 one-hot words. [Model](../../../../lean/GoLean/Math/RandV2/Word.lean) · [Comparison](../../../../difftest/math/rand/v2/word/check.go)

Native 32-bit execution and arbitrary callback effects are outside the review scope. [Reviewer control](../../../../difftest/math/rand/v2/word/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
