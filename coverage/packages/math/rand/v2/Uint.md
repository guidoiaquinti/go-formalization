# Independent review of `math/rand/v2.Uint`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/GlobalWord.lean) · [Comparison](../../../../../difftest/math/rand/v2/global-word/check.go)

Evidence SHA-256: `c8eb995e3f331ea343e1e6266e655698004125dc3e48a3b19101a05d5a5abe71`

## Independent review, 2026-11-28

Go delegates to the current global Rand Uint method, which the Lean model proves by reduction. The overlay uses a serial injected source and captures exact bits, a single pull and callback failure. Incorrect uint16 truncation fails 49 controls on darwin/arm64. The comparison covers 1,152 boundaries and 60,000 samples.

The registered differential and strengthened reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The preceding digest was `21aa82b25711a3a25184e1b3c60ec91ab38780453ad850438df4113e5354ed16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e06d88bcd361540bd76bfde3dc3886fb8a35f23253ece1ec148c218a6787832`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3445548fca732910f5b53c8d3c6d7a5c2c07abeadd01163a74ff729052e522e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9bfde5f494a9c57747d3ea99070b6d41a92526665649482afde11c97d4cf9bd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f26046e45b6c2da254c4247bc9d3c5f9f1a2a21c52241510dbebabdee0319c2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0d18a099c4f6774cb56e34d4ff65adf203d30f9eb994a2b6380f37d7379f262`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36b91c587bf0e8cf34b29063b069322889ed17839235f42fef37ad8b0d684b47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33dd949a8e375e797f9935320b68df9d4662fab30cd87bf45ff21f2ad15a9ce4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89be1d4eaea1ceef81a49a04e3aa8485a4d0fd8aabd37629c2b25ff421a2f4fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7cd30c4985a84bb4f7fd9d3e844e9300e3d170f71d5167432bfa834af96e7b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65561fccc7a9ad5aa5478936cabf8ac2af7b063cc7c362d07f45c1891a80476a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `436ca7789004e2fb11777a4ef3295a17a821056737cdd4cefb8a9bb9bd3881f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a8d1a0ca6662b99a85c984bcdae7fd1480d5c69816ba29561a0af78bef63319`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc7090293570f12ad25625f1f552fcba700204e0a252013e826737ad4127797a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca2ccfa3becd10fa7c598a28a880dcd31f7ffa69371ac83a975a204630ad6a9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe8188b9bb959baa90f562ccb291ed23507c4b7a5c905ec6d0b24213919b7372`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da435c9ca065b2b440b44403d836a6a502ec7e56e7433122f14ff1f332c7134a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4832776e25efc3ac920a809c4aa9be728ff38e2e3288f4ab5cfe9867be3cc2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32a557ad87a382481045ed04d78fe2320943a7aab24f07aed6ffbb4601de5cc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd3955da61767357b5d7ee278e1fa3034b5ff166499b90093763ce5c53f469fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e33e27fa971da493a6116d7129045095270fd6c4a6a6f3eac404ac5d7c81a5ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29d1944cc210ceb1f0c3f9cc1616ad99b4fba97a69e174f3e2a704cd2b16fbd1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bdb5dad3fb043d3f14b9198931d45de105d74b95118ba1a7bd660338fbfc26a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f38301779d8ae654cfa3359d15241ceca15feca22d34bca7d6c388c396d2b5d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc4df877a90f2bf11839f89ad042dbf2670a7364bcb625a8c657703200637336`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1202769347ca3a676e68ddf1a89d9b1cb5d8dd07fe0c16c81c3ed4be02a4413`.

Returns the low native unsigned word. Direct native calls with a temporary serial test source verified one draw, exact source panic identity, and a nil source failure before drawing. The overlay restores the global source after the observation. All 61,152 author cases and 68 independent native and Lean cases passed. Author seeds were 17, 2718 and 65537. [Model](../../../../lean/GoLean/Math/RandV2/GlobalWord.lean) · [Comparison](../../../../difftest/math/rand/v2/global-word/check.go)

The review checks the delegated result and source effects on native 64-bit Go. Runtime generator output, concurrent mutation of the global source, and native 32-bit verification are outside scope. [Reviewer control](../../../../difftest/math/rand/v2/global-word/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
