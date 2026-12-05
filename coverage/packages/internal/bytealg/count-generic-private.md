# Independent review of `internal/bytealg.countGeneric`

**Verdict: FAITHFUL**

## Pinned replay

The full `internal/bytealg` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Internal/Bytealg/Count.lean) · [Comparison](../../../../difftest/internal/bytealg/count/check.go)

Evidence SHA-256: `2f1e3d9ac3e9bd2d4990aa743dba276d99f814f585bb7159f3d3a17ccdf53766`

## Independent review, 2026-11-28

The pinned Go backup ranges over the slice by byte and increments exactly when a byte equals the target. Lean's scalar fold models that step and proves filter cardinality. The direct overlay compares 3,587 boundaries and 60,000 samples and detects both a first-only result (five fixtures) and counting runes (six).

The registered differential and strengthened reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The preceding digest was `f5163c3eb19844914aa181bbcd4adf1f07906716e96bfd46f2c5c28cb3118663`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d9bcad0cea063f5e32bf4ed90288904078049decaf25bdb5bdf667b04000eb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5544b784973dc5ba6bf585ccf723048cdc59e3fde260756b11918d944f1af140`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06fcde4e7fe2d772b839e2d6e790c25ef0f4a566523d19214654a0de6b4071cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a72aa27419b6f8b9b387a878074f7617ce33c380246456db81d6533cad70aa07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3586dfa9840e363c8bac7221033081c780294d1b0af58d221b4daf05ce21ab8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `329e24a9a564d6a2342e08c85cec07a1e0ec98f9a205dbd3f27c424053337b63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b5dcb7376543ee2d0e98d7051e6e869a20ff1019cd0e10743de2cf09aa110d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c17d939511b5d6d083e7248529dc73511353e9e508f218b5516b896b3a397abd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2be092966520474587be3d3c160d063f701c787251b5fcbfb8ef4fb2a208db0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `416020d398cf622cba2286c0de48c5039fb107fb62cf3756f95f09bdc3cf51fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f1b12043946a5379165829d364b9bebc3a0e70a4d40d3549f4e2e806b2fa8be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `accbd9c563f63f837f5a9aa6cb466b87a15d9421f3ce3432fda826ba95f394aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `179c4644e300a248bd2a8b7a7ee18228529aab07c2d16c887ecf25e38c59a43f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8100734ba7805bb1531680e078b66a7709b70c74a60651a5076120366780fe20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad6804d54bb21aa694eb2b8c33ac33756b2f04d3ecc1f58981098e853ab21870`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64ae9331ee3b5bfd3dee04f90031c6004d61059873c062dd8020c2ade4e1ab6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12f0698359b34b506cd8f1f4f2f2919d640718640a46a6637a2403a09fdab691`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35885b28a35123b81e528ccaf61374f7cf480c9012510a06bdefa819666c4e77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56de8b690a15287ec9178c21ddd29c2e885db61428b4a25e4df6a9dd9f5cd1c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `349cc00f1cb37c03998bda2409be8684cef0fd4918f77663c642169f0b122b7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71d30444d504b777322ce4b00dc3ce14997ac09f587e6064a14c64bd44fc16e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8302a8ddcc0f9efed22140a98b80d864ad9c71b8ece8cf370872d367342ea90f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `938a0086c5ec9fa7b319aab9be8b819a1d123ff2618dc401daa599765119af17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab360f5093ccd7f19c278dc3b42e83fd7d4ec7438107eb8d89738b6d1b4b88b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37f2e8f2a940bfac608368aee4979b6af0f3bbaf9d2120c24d88f8b60037390e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a898c82a7251a166858648a4c177b85ccb15e430372a9878e41afcacc7bc49b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c053412f665e447121171a753dcc78bea566e3e8a0b19af013f5c69e0cc266a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f94c66ed8397dd876ce09e8b1d0babb99c01d5d3a029b25e0bb4d2a9257b129`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a9c46adea535ab2bd2e8658012bdd90f9d32d07892989ae8ef69be5cb6bfd00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3b4a52a785f7313099aec2ada392c07d5993d4a70c21321304afcab6c2ff393`.

Reviewed 1abf5ea against Go 1.27.0. The pinned Go fallback ranges over the supplied byte slice and increments its counter on exact equality. The Lean fold counts the same raw bytes, and its proof identifies the result with the length of the matching-byte filter.

The independent control checks ten fixed inputs through the four actual pinned entry points and the Lean models. It covers nil and allocated empty slices, byte offsets crossing the scalar and vector thresholds, a malformed byte adjacent to valid UTF-8, and target-filled backing outside each view. A rune scan fails the C3 witness. Counting capacity rather than length fails the empty offset view and the vector-tail cases.

The full independent replay passed 3,587 boundary cases and 60,000 samples from seeds 17, 2718 and 65537. The verdict concerns exact count on the directly exercised Darwin arm64 profile. Assembly layout, memory access traces, timing, and unexecuted architectures remain outside scope.

Run the shared reviewer control from the repository root after building the Lean executable.

```sh
GOTOOLCHAIN=go1.27.0 go run difftest/internal/bytealg/count/review/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=internal/bytealg`. The verdict applies to the recorded scope.
