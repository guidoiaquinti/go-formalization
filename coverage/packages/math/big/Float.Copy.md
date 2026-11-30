# Independent review of `math/big.Float.Copy`

**Verdict: FAITHFUL**

Distinct copy preserves the source precision, mode and accuracy even when destination settings differ. Self-copy retains stale accuracy at negative zero. Replacing copy with set fails five fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 4,536 fixed and 60,000 seeded cases using 17, 2718 and 65537. The scoped Lean audit confirmed all six registered properties mention their models and have only permitted axioms. The runnable reviewer control compares five independently derived literal outcomes against the pinned same-package overlay and compiled Lean. A separate temporary Lean driver build injected one plausible fault per operation; the restored driver passed all fixtures.

The registered scope covers ordinary initialized finite, zero and infinite states, all six supported modes, and observable receiver/source behavior. Exceptional exponent overflow, storage capacity and unsupported modes are outside this scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/float-state/review
```
Evidence SHA-256: `7178b3efbdfc952101ed6aaed013cd2b2544ddbf6216df8f47dd64075a6e142a`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bf54c5be8925cb47562fcc4d0261060dadc9193bfdd5139d7e9b88daa8e9535c`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e7688b55364cee671c86ff1b96b4a732bef10d8cd0868ee4aeda853332f2318b`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f0769221b15fc372b0cb7adda84d5136d6d0078d68e628f181c9a062c84b473c`.

I independently replayed 4,536 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The independent control passed its fixed fixtures. The scoped model, Go check and control match the reviewed files. Previous digest `57f636d9d487feb1f80a5cef225500780769484ffefe0aa164962fc6152d768b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdc025ad1cdca0150495af4d4b471e635e1bcd018910040f4ad494bc0a7453d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05132dd9ec150ec6f7eab0001b226585cefa3674f85fbc63acc69618bda83270`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bdc5f39a1b46fa63a61692da17ef5592ac12735d5922ef7ce1b3dae181fdf447`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae6ef635b0ea8dcf5759d442ea31ef19fb7fce2008ed687e48c91969f3247a2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30cb2e27e16b189bf672550b42e8734cbd8c5cf3c6f6eccdb24cf26793eb09fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b0f57bc420b54141450371d942e7a69565b1b00fae11ef065c8babc4c5d4f06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3aa971be5bcdd83f189bb85c8d22ad64eee414927c56fbee8d228fae5ccaf616`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8294991a38a2191e94bb1da86b23ef21e0d49f23ce6aab4636a726c235603a6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f2498975f0bc8b11a079e6e7ccc02fc83082af2cd4a0427adae2f37d61dd4db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cde9e96c36e9b1126949b407dd451b5d4703d441ebb1ddc6cd28163d96fc531e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3dcb297553f6322a55a98bc1e03e6ec883a255f37f4905ebc584ca767f97517`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf761d9df91faa7d74f235e3655a803a6d326a92c1d72f8daf7f285500673002`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9bf4fd97dbc5cbede880f52bef4a414c240def1cbc204d48d25cc17b21ccc61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a066515184bad19c4e60cb4f7e47fed4d3de09fbb8e0e2729df3334a0d6853b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83db8dbf8547b0230da2a885c10a805c72f4eec39304612606bea42e630ae23a`.
