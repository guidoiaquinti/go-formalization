# Independent review of `math/rand/v2.Rand.IntN`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/Bounded.lean) · [Comparison](../../../../../difftest/math/rand/v2/bounded/check.go)

Evidence SHA-256: `4ec7e6dbd1cd8be70e2fecd300709542a3dee61672cd54cfd4ab99e68fe48ae4`

## Independent review, 2026-11-28

The Go receiver rejects nonpositive native ints before invoking the bounded draw. Lean models the native signed width and proves the zero behavior, while the test overlay checks negative and positive cases for the 64-bit host. The comparison covers 1,536 boundaries and 60,000 sampled states. The shared controls distinguish accepting the first rejected draw, retrying a draw exactly on threshold, and miscounting a source panic. They also distinguish failing to validate a zero bound before pulling the source.

The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `fa7acb402b6d56006e4fd0d3ce4647e424713658af699e2ae437339871755132`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fed26ba626105a352a21017699412d0e8a49472740fc9001dabd9d185f8e4f31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b361898acf74b8f009528a9c487d5a13d58a59abe87ab4b8875e8a09c69b03d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59f99db01b18a709cddfe06557bb0641f57c1d1af2f475def55eba87473b0c36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bd2cef1cb8b9b9d6781b330cf0359fb4cc2c87c1db71d391d8489e8019c0f34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86642bd3c874ba7593c16272dc80d3af8bb45e0f44ff21fe3137f218f7a5d3c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c75432304f96cdc5f62e096b35a9d4ff1a3010f88cde66a2a3b55d8b95035073`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10aac29ba1b2fbaed60bc3a57c3ad772746c7e1eec0e7793b23d3a100ccd1d5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a96c70aff570f13c66043df9483bb5cbe94293d8e040871fe2e3c885535cc5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3770c83673d97022c82b7270cebf8625ea0248fdebe1e9fa88701ab79c0e926a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `938a0b2d4cd644d16f8f9ea5475bd83560a39a4352b6d409a79332631d02f620`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70ec32abe32c735f956e844867a2795953cac8fd0b570989b6530a94796c69ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ead161e52f7472dfbbcc6ece862b0dd53f31cbbac54a99623f6fda294f2e8e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c15c154ed1eead9bf2c4e601bf7078410b3e93de992913ca022dbd77a7c03f70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5e39adfbd13be840e0881f0974f6c244a98f2f231123809b5cea52bbfe62f1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e75356c5f1508ebe161100a6ef39fe4cb4a6b8d47da2e98e29bb874b32f61a39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97553470f53003aab5d73b9fc3a79b186b3eab3ab23fda1380028795116b71ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b9379de679b00d903c4e470421b830c46238caa0dc3c9e88b6b63891a9dc72d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `352ce6d9c38d6c9771db56d8bd693824ec4c9b623bcf02ecd2d47acf6ba5e820`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca74ade7b07aaa438f063797d3f01752beb2c88c475261be32ccf8ec3cb84acb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eace47e3e13c64efb63ca5eefe2daae272cffb35e23dd0cb1b933f7c900e856b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4611b6636c2fc37540f946011810f1db6ad89ccf240a189b4f11736ec44b8f0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f008ef3990bd882dd07d36a7c9e908c1a52885f1431450cfbc9db72cdc9d80e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23bff4da934b96a341c91d2f3f9d91ff7c1ca34547b5b2b7a9174f9f148d7c04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7050c5e8eb00bf95c30b5d95a924b9a20322b6ee72932ec32bf5ab5e09cc7d63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba83159fa6fc56c6c904650280d8fcb772d191a2ae3031173255e081fe20ee75`.

Native signed interpretation rejects zero or negative bounds without drawing. Positive bounds preserve exact bounded values and pull counts. Pinned Go, Lean and an independent big-integer oracle agreed on 61,536 author cases per native instantiation at seeds 17, 2718 and 65537. [Model](../../../../lean/GoLean/Math/RandV2/Bounded.lean) · [Comparison](../../../../difftest/math/rand/v2/bounded/check.go)

Eight independent native and Lean fixtures passed. The shared control rejects skipping rejection, rejecting at equality, undercounting the exhausting draw, and treating checked zero as a valid one-draw bound. The review used native 64-bit Go. [Reviewer control](../../../../difftest/math/rand/v2/bounded/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
