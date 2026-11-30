# Independent review of `net/url.PathUnescape`

**Verdict: FAITHFUL**

Evidence SHA-256: `a772b6e211c2dfd422e22433018b38bcbbb7ea061441093476a0fa78c9c5e52e`

Go delegates to unescape in path-segment mode. The model decodes valid percent triples and keeps a raw plus. The comparison checks exact escape payloads on rejection.

The current replay passed 71,168 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 9 fixed reviewer fixtures passed against Go and Lean. Applying query-plus handling changed a fixed path result.

Previous fingerprint `8855cd3d50965d27773e4f82ea8adb293289c0351b1b3f1e53c2ec673fe240a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4537231253872697105ca4c6ee4a8c919e8d7800903b7dd87587d3afd464cba6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f122f83179fb203cc386118e5340b9f6c50e0e148e73e7b6f3319d747bd754d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84366a4924b1363b8e606452ed1eaf4ed6777a9b0fe937b699d784b685ac7e2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec3eadc67910c9d50bac027a942c2e033d670c324b378ab6633b9bb935a5dbbe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8300223ad39a69464a1653daac42fd315c45d0ca5e83c7a3ff8a54265bd6a0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5fa69f83c80458dc01f61a0994cd52ba4a3e2d5ac3a99726e893a45c31feaae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6738323e4df31f1a67edd1706a290738115e54951ee5a8b21af1b663209216e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02a1202f2e8c294a648e7c7da78cb2f0cbe804fdbd872c453fecabf0518c268e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0c2f9645a3a065623bd5fa2fa9f018b65efd741b32bf8852d83e7afe3bbbeba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c4a548391732231ed5b1ef261ec0932fb30c9bccce320b1e198db27331b682d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b5bd88c6cc1013dbf173af2bd4c871b5fc103ce1fdc308765deba28afc3f6fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01aa57e0c5de989a93865f87099b3d08be104bf1a97523f2e478b48c9edb64a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8880abd4a40b12d7e28d2a944a03cd4722ac4539c8a9bd4fe00fa9b61715e524`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fed3133c902f60f9ada10faa0962cb31f50b05fe694f78504c20b400f6a146f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae13753bf3165c427ea7c8dc0e584daeed9e4d7245268392e6f583bac14d368f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `863b6b20f47e3cff7f49dcf3eb08489ecddccca669750e40c6969393ed5c638b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92cfb55fd9fc24c46f708521e191e355a70d4ea861d708f8e3e41ac470d3e2fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `839a1036f1e4b433e486905d1f9eef5a2ed430931f041e0da5d17edecfb84af8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7fc97bad518168bc64d56d5441b091b8d2b3f88291e80d66082326ad203733d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3490beb01adf376012b7f1afdeae5b929e4bf06bd94a8afd96e2d1a8f3f18c2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9e8ec6a329f9d3e960e223feba2b06bf47c4d88856c105dfe6bb89d2f8f4e6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce759a3d2fac55a5b5f5ca6c4778ab5b7cd8bb81f72e01c25a0aa0a38767e0c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f22398244c575ed093e84037deb5102659e9ae8c0f1c9f31674cb598413e7297`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5b68f3a95cdae53b0dfd4b4acea08ffba39b92d7e5c323795e66b4125d5d229`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4897dc3fd0764f7fcc75cea9bb949099a9ff40bbadf88924c2102f3c92fdc52`.

I checked the pinned Go 1.27.0 scanner and byte reconstruction against compiled Lean and the exact private or public Go call. The path wrapper decodes percent pairs and preserves literal plus. A malformed sequence returns a typed error and empty output.

I ran `go run ./difftest/net/url/unescape/review` on darwin/arm64. Nine independent literal rows matched all three native outputs and compiled Lean, including typed errors and raw payloads. Four mutation witnesses distinguish converting a path plus, keeping too much error input, accepting forbidden host escapes, and rejecting an escaped zone space. The author comparison passed 71,168 boundaries and 60,000 samples at seeds 17, 2718 and 65537. [Reviewer control](../../../../difftest/net/url/unescape/review/main.go)

The domain covers raw byte strings, observable decoded bytes and the first error type and payload. Error message formatting and allocation behavior are outside scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
