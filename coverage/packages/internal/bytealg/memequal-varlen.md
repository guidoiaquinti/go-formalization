# Independent review of `internal/bytealg.abigen_runtime_memequal_varlen`

**Verdict: FAITHFUL**

## Pinned replay

The full `internal/bytealg` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Internal/Bytealg/MemequalVarlen.lean) · [Comparison](../../../../difftest/internal/bytealg/memequal-varlen/check.go)

Evidence SHA-256: `97fc5b4f077eba7bb7cd3b2670bf1e149c2337957bc50e6ed79a340543b10fd3`

## Independent review, 2026-11-28

The arm64 stub obtains the byte size from closure metadata and forwards to fixed-length equality. The native fixture verifies the compiler-created equality descriptors dispatch to the actual runtime function and exercises initialized readable windows. Lean proves equality over exactly the modeled size and covers zero in the model. The comparison covers 2,496 boundaries and 60,000 samples over thirteen descriptor widths. The controls reject comparing the whole view or dropping the final byte, with two failures each. A native compiler-generated zero-width descriptor was not exercised.

The registered differential and strengthened reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The preceding digest was `029a4dda50af698c7d88e06fba7624fbbb62cf7da29b5c2afc1605d23dad683f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14ea782308a44f6058de6f488614ec6438f7e7860b7ba644d3ddf130a002423c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e64e9c430f590f9448f0d776058fb8908d30e5e1e29d472760fc72d0a4e3ee22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df424f00e15726afc7b9e0a170a2c5ea898f3bd44623fc3ec0d0ece7c513b6af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef9fd6b09a15a7091b9b0b09c108b99af5ec1389651411712d17252c7be31582`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e031a5b10a23b3b0d9e0c0d39f75c451ca9611a85a827e40077ca4078bfe3657`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7081f0e6eb1a492c8dcd0e5244b6d987b83cb7e5a01a0449af12d7eb05999085`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a88864f41f0da2243ef0efdd5fb08e6bea68afa894faeb922148daea71ff5041`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92cb3736110795be01f8ea4c19dd366fa792479707587420dbb42f6b6df2df8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b32a506f52010bf487b66ae815ef7f31423eefc468e2d407ced595188adbe1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1141edc4a424928c9448a89e4d91e6809382e837d6df3b8669b42788eefbff3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a3ef4e9028f47a8abe6096a1726f16e1bea0c035a0ed67d29b8b5cdec9db64d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2803c1401a900f8242c4466cb438a9232c976eb95d08c6cbb67d951cf3dc42e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8875e2f22df7283423766ca4a0bd411d733b69e625d86b7ba4cb33f2238ce34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19b0fe83755ce9082d5b0925f660cff84144ef3f3d7c6662b657ff49f7aaa7cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b6fcdc2573da1f687e00b13f086c265cb994386067219bf80646d4f4ed21f95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `904660fa59d720b7f979fe90ddaf38449526ea1ac6a24e0a59ed7b185a318b44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `063c8b423149107b061971b531fd9030f22df04a0b0c46954d5c0178211c9254`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bec597234ba81dd72bfaa03428ce1e06a5bebecc68fbb13dd5192c17a811d0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1aaf71831c686f90fa8cb6a11dd9eb36107a6f8fc3c9a53edc1fbf497af80380`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f87878c8e8054bb1d250c03ab8acd95874a3eaf02a1aa01eb2c423ffa6dfe404`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9dad4c2289a419aebcee57e7c334d244ae4e98f84bd6d83cddcce2d7a535a36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `819a87566587c3d25a40f29210b6a3c67b36472ca1a4c0d922010fd4bebe5482`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a641fa0c0a640a6db0252e92386505d0b6582286b0e9452bf6a9898fddc0988e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4958e22f23860855a736367ad14b34695c5444a3f0d10f483fe31efe904b8a8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd8aed5e3de78b4b55f5bc7a5ed42e165ddc850de75437ecd4d74c89033d1566`.

I checked the valid closure and readable window scope. The comparison
uses the exact byte count stored in the generated closure. The native
fixtures verify the compiler descriptor's entry name before invoking it.

Seven independent native closure fixtures and eight Lean observations
passed. They cover displaced initialized views, aliasing, a difference
at the last included byte, ignored bytes beyond the window and a
synthetic zero-count model row. The author's 2,496 boundary cases and
60,000 seeded cases passed using 17, 2718 and 65537. Zero-count closure
generation and native execution on other architectures remain open.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=internal/bytealg`. The verdict applies to the recorded scope.
