# Independent review of `go/constant.unknownVal.ExactString`

**Verdict: FAITHFUL**

Reviewed author commit `c483761` against Go 1.27.0 `src/go/constant/value.go`. Delegates to the ordinary unknown rendering and returns the same lowercase literal.

Author evidence matched 150 fixed and 60,000 seeded rows at seeds 17, 2718 and 65537. Nine independent literal fixtures matched pinned Go and compiled Lean. The control rejected returning an empty exact string on 9 fixtures. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/scalars/review` from the repository root after building `godiff-go-constant-scalars`. The replay used native 64-bit int codes.

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/Scalars.lean) · [Comparison](../../../../difftest/go/constant/scalars/check.go)

Evidence SHA-256: `f7106cc59e0d614515a1394bf53b7617198e53c1b0ade5baee4ec96f150ed75e`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `c000bacae8716c026c02ef1eacce8fa7bfcb60f1c7424a605ff50a39654481cf`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `9efd814624c292e0b434aa07b602396fe313f7488b2b99befd0607456a8880f4`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `972505024f7edb0c4b70c1bedc5cbddc165dc890e75b9a28256d9f1e29d8b558`.

The method delegates to String. The Lean equality and Go observation both check that the exact rendering remains lowercase.

The current replay passed 150 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 9 fixed reviewer fixtures passed against Go and Lean. Returning an empty exact rendering changed all nine controls.

Previous fingerprint `09501f8b8e3e151d2864278c7590cebb74f2d2944c4ad1658250f983e9264c6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `675547c2f4c6dbdc17b8d6f74b247ee1902a2fb53ce2c594016c0fc322723003`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ffe09bf10ff351dee46637ecb987f080189dbe301ba15ddd2f22af7cafad2b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00fd51e680f99fc849c44148ed5aacff3688a113a0feea48c834d690d5b0b658`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96d44f7987b83a9d84cc67c6933a0efaddd18f3cd1c3a9ec74649b5b335f638c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bee2d9947f11da48b88fd58953cd5d1392efd381a055647203a1389b65af8b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d52d84a0382511d65a8c1d8e0cf56ad698f9ea6e48ad0a484e2100949fad8a6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c93ea012a24de6d403b00a43fc2b14ac17c3583b746104e560f0d103a5991f10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77ef78837458bb3ed98c83443ff1ec901ea89d824cf374f96b8f220c3efd0c28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42ee7a7099a18df9c6cb77c2285e7b6892a96e0171d3e7b3703949990f48a8dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b37de0c199bfef4d71a58a50a821d0ef3d9608a5a69e4acba706b5e92f5e5cdf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `429f0c0a678a7eca9d1ad1ebc4fa7f187d0aa15b28da24deb81339186ced4179`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce0b8a1b58073cd722f9246b7d2c5ebb3338ddc09f56c0eee81eca9640902d9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b802d206e765f6620bbdfacd243dd3cdfa9c98e3730692ab4c1c8b3d9025c787`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b1d698cc9a4e20a3f81318038d441f4c420f1fb44d352c1e121876e38c42d7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72788e7891f65f2d6fd771b7be85ccf41133eeeacb243af538b63af1bb840bcc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7a3498af381ab97651bae8b846f40ab76b2af84c1e34e675fff5d823d1c08bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `564f4fa8df3300741fb501f066c9e704ef9f94866a32ceb08cbb548435217113`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f190165239268394a5aa8950b2b363e54346a2a4898b66dac5f2352b9bb1a12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6414d83e4cea46b2a656706fa7fe75eed672e13a64fb2bd4523e867eec26a11b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87024cca6b688e21e36107fb4fff5bede564990b63b2a3db8335aa8db18f0e22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfadc2b9abce5f53a5af60f33d13f49897820d1e2ac0d001cc1581fd2b98d54b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f35e4f214691a35c0797677bf3ac55fed9ae68923d6bc8949876817dcc2626b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `deeecb5011881f1b0c7bae9728b61cadc60249cc14ffe7f53f21752647aa763a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f08774501e39c05d103ba35a36697a8b74e995b41c88e75573ae7ba2cca4bce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39b003cb345c00b95dcf4d079b7707fb900fbad877ab3ae573944118c2a9c751`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
