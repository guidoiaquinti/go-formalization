# Independent review of `time.dataIO.rest`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/DataReader.lean) · [Comparison](../../../difftest/time/data-reader/check.go)

Evidence SHA-256: `f7cc049c332125e81e20e9d26855bf9d3f86a27b6c3527e24150e2da171af1aa`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94f010ba7c29cb87530c5d9e386326ada9d700ab00bb91e9ef8fed0c4db31d11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46bdba238bd1aee9dd3ee0a5587277435f5d38f37b326cfda93ffa304cd58510`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77095aadbcf627fdf2c59e4bbafc6f948949568ad5cb7b07319dcc8f530d0aa3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `705ab7e9b44b7de1554aa9e2d7cace7535099bc35616ab36a87c3342546173b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c803ff69032318d0975ae39a6695e2289c8eaed1520cab3b6c75c9b8b2c457e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6173f4677890f0048579ee8710479b063314dd5f102b3478e48977212e4c9db3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed2057989913413573968f5ee287eb4da084fd0fbfa09cbc4df893bbb9cebe91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04258d535cc7813aeafadee972ed15e5347d30ba6915a96b289c74f30e1e6896`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b46a36d89ed499d85b7cd4e06a7d9068e976b8e8f571f291946e3c09af2b76d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18a406533630dd222fc4b46c48ab24f1ad4e336647216f568dcad06d8fbc6407`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56893895925a855c7adb7c5e8e8228ba0f96619eb0b369533c6a9e8f3000b2f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22e976540267e6cc0c022477072e88fbafc4c1df41d473ea854023157530f0fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e4b91d32e470225f23eac3b831bc5ff0d66bf84226d78f5c54604bfd05b50b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d53a9212b11a50c8e5eee898672ca77710cb0f71dea7c3ce17b740b60daadcd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea93a5b3b4d14e9556a1a80207c4c82586319f1e309cd0503dfa68f6dbfc2d62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d17a7eb5d7b984ca70cb4f8e07c74bcd0213d5bb702ccb6c7335d583ebdc206`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3fc6975ac061b2f5f893cfc51458d3735950f5fae6dafb1683e434a9a0626ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a0d6ee96cbf5e60820567dbeb800cc7f5e5855e9924d32cf099851d835c785e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6802146f5af4760ac4e773e6d211119a69c279b595b13dcff9165bb3852f4f5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19adf9d240984681c06a0d818adef90b46403a2eb9465dd9d378c9e6df1b2977`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7ded19ee1a8bb7fca7db39bae6f4225e60385fe4c0fede60c14e5628d0c0b58`.

Returns the remaining slice and clears the cursor while preserving the sticky error. I checked native nil and empty slice handling, negative-count bounds panic before mutation, consumption on successful reads and sticky failure on short reads. Integer assembly uses the documented byte order, and string rendering preserves raw bytes through the first NUL or across the entire filename as applicable.

Pinned Go 1.27.0 and compiled Lean agree on 23,040 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Four independent literal fixtures exercise a preexisting error on successful reads, a short second big4 read, a negative count, nil versus empty, and signed native int conversion. The reviewer checks reject a changed result for each declaration. The claims cover bounded in-memory inputs. File loading is outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/data-reader/review
```

Previous evidence digest: `a8fee8c2746fc181c77e41c1fc39336f9a336bc6a607b02faaa924a1935557ae`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The helper returns the exact remaining view, clears the cursor and preserves the error bit. Native controls check nilness, retained error and positive-length backing identity. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 23,040 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `ea46b2f7bea4248a480605882911ae81db2b0c427ab234db5b6bc3174681b994`.
