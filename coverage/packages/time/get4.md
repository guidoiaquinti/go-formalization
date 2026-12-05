# Independent review of `time.get4`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/DataReader.lean) · [Comparison](../../../difftest/time/data-reader/check.go)

Evidence SHA-256: `1c86ef633ddf8ae11ff1b4db61c30849f7d63c8ed063cefae79905899eb880b6`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfafae6600227d7e7791caeef785f5ab9f7dbb1b82f95930dcbe0bf610a50ce4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0749a16847357a1fad4d0f15ee8198d81b7cd72f10c3790d7969f4328d5a60dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cc82fd80330b75a13eab65dad9a56b4f35374a8ad8886104e763643b7e421e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21cb9c627feabe583171ca7011e8f6600b83ec713ca229348efe8c4580c87023`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea9ae54a00ea82978bdb651341079b5060b0d52bb3b3988467b3b20ea75dee5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e85ef4fa6dcedee92bead49ab05d1b6c4cba074c8248ec7b3862a1f0cceaca10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4650c5840e60d9097b86099eae92f4f9c58ad18487ea61ef527382e71dc319d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb2f00183083be41e84c57e1da28eb79d6b5d44c02f5f11dfb12ba25521247bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a247fde63e80d306ffb39c25d5a8a773eaa863c34bfa8a63d9b919e7055e9b9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8f219036508b72f3ca9fa2c1b7bc1ac3e616247af43ed06a1d4f0f5daa81276`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d385fb2a58f9022a793257ba0ef2679d54e4227796200098630638ac4effe717`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f20c634441a0001966978d2c5edc1cd258952e5fa6cd46ffba474b2d0e80100`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `931dc0fc1daaca812bfb0d3aea87c4a6ddb96ceb66ed42fd2e47ad8ef8c6f10d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1a490e79c48bbdb6dba2786aab9df26ca9882778bead3a9584d4195a2abb007`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c514d2dea2a26be2c885249d754007d16810b50e2a41c27fcaafb5413d102b03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79bc4693fd7c5085abe120ed2d1a1977aaf4003fb8649ad14e3854373f8afac8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49454c6f80c3f9685cf7e933010b8dcc7c60aed49ab8f1ce2be30132d4863e8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c39639d0f6fc1d9c22859b002f384316ac388a19c2cd07e9cd74df75e55c9432`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3674936556fb15fa348fed4a7e8e52edb1d6a8bc7d0a4dbfa88826ca614c8d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39ea1c680f3b6d943d433bc7a15482e5852eae6925d0e44cdb510afc74915e4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54fef5d22879ad69024c6a6e7efba8a465b732d300c6bf60b9f0639b733eb2fb`.

Returns the little-endian four-byte native int or zero for short input. I checked native nil and empty slice handling, negative-count bounds panic before mutation, consumption on successful reads and sticky failure on short reads. Integer assembly uses the documented byte order, and string rendering preserves raw bytes through the first NUL or across the entire filename as applicable.

Pinned Go 1.27.0 and compiled Lean agree on 23,040 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Four independent literal fixtures exercise a preexisting error on successful reads, a short second big4 read, a negative count, nil versus empty, and signed native int conversion. The reviewer checks reject a changed result for each declaration. The claims cover bounded in-memory inputs. File loading is outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/data-reader/review
```

Previous evidence digest: `7f6b38f62c0db2209150afe7bd6a0d9a082ff1f959aeae95c96cda9c2d118c68`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The helper returns zero for short input and reconstructs four bytes in little-endian order at native int width. The fixed controls include the high-word boundary. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 23,040 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `ee09da03ae72834862fde04f9cfa2f4999d8f7b9a309b0f38a14f0633aa71af0`.
