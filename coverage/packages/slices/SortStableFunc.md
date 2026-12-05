# Independent review of `slices.SortStableFunc`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/PublicStable.lean) · [Comparison](../../../difftest/slices/public-stable/check.go)

Evidence SHA-256: `5680d4d13e3edce6332ef948d2f807000eadd1129cc63b78ebe203c3708a124b`

## Independent review, 2026-11-28

The pinned stable sorter preserves comparator-equal occurrence tags and prior writes on typed callback panic. The native control mutates tie handling to force exchanges and verifies the order differs on the tagged fixture. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `6c52815df39626e6119cb182cdc9e8ce16e4a2ad21fb2a9b40e8a704d94984eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27e4264f1c0aea1a0451c83670aa3544ddc6d85484a361001746e57c664b85ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `052debf6cbe3d76d60607b434ece4326d53850fd15b33cd02ebffc21e77cf4a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `038b63b367da0bdfcdeb024a33c7d14f0237752e10cab0a2d4da8eba55c8719b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0bbeded1b55dc94255d2e7672b8eb0a1f88e6a03794e8024e2362e3638ca328`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d56fbca939ed77b8e07636115cc0b09b2472a8bf56cc5aca7c795412e808aee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ad019a9251b53aa6efdac2d88d3cede998f28c7376e0544272532256556efb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1304452322ebcf05cd981894813f4a047da7efaeb367dd1cec190b1c629ab9d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbdba640c0cebc3cfc078bb4ff920854d32dd6670b36025a73e9d215049632e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f451eab973317be0b5a4aa91de6b7ba315606c32740014caaf7554ba0b8b1d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8bc28a3d13a2be6e24bb7f022963ecdc1044b3d7e4104875378550c1fbcee3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e12a7a9b4f507f22a90ecdc1a9f3a78fe2a20237b39d855314220d45a5e926e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb2a26e34c6bf3600f9ed4fb26db8b8af3d95e0c36506ad25b0f5616d0c6f0c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ad8ee74a7cfb7ced467458d8bd9c9969b204b3d97784c0f14d84cb5ee37143b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a49021f5994d6f55719f19fe734eb986f919e3dec598318e47992ab569120c20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3bd8284a9698f543fd54fed5e1e93a9b9ac94b9aceb8fa61844cb142a0be653`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27d88d162e21a06a7fb8243ab2a36fc34a47ed11fd25a6e9967da682565e143c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ea85a1eb24b441b40d3e71beb221b6d08b417667012b109a97eab463bcd4bbb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ead325aa74591c3f9a5b3f3d9a51c7aeb1fc719999d87c37636c064c62b978d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81c7c9e84d84366468c90f6ee2350af1ed32b3628cbcef4281e177172200937f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24bd7e23c46d594bf23454908f5f7191e6be72f360d99b658bccd54e2e674ca5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6afbc910f8d7751188d534872d4d63371c2464d7a52be9bb9386048973402177`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5a770a2fd2e5838e9580dedc93795f11b49f9968ac0505fc644070bad9110dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1efe76c2b72eb0871a8d6447be144fbba610169bd2bb6a411181908b9c31d71a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24398a1868d883e94f3016ce5a7fb9730bd31e3f3c3c77ef2a216a8e84db1ef6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83d90dd2181f405b30f9d50dec087b9dd894913f8cf310f2482a5beb383952b2`.

I checked evidence commit `68ee474` against Go 1.27.0. The public wrapper sorts the caller's slice with the pinned stable helper. The model retains the post-panic backing and exact comparison trace for the registered scripts.

I ran `go run ./difftest/slices/public-stable` and reproduced 3,287 boundaries and 20,000 cases each at seeds 17, 2718 and 65537. The independent `go run ./difftest/slices/final-trio/review` checked four literal stable-sort Lean rows and matching pinned native observations. The tagged [513,256,512] fixture must sort to [256,513,512], with 513 still before 512. Exchanging equal keys reverses that tie. A panic on the second comparison observes the same first completed exchange, which rules out rolling back to the original backing. The scope covers the tagged int64 corpus and fixed scripted comparators. [Independent control](../../../difftest/slices/final-trio/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
