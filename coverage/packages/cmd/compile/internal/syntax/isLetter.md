# Independent review of `cmd/compile/internal/syntax.isLetter`

**Verdict: FAITHFUL**

The ASCII letter predicate includes underscore and excludes an ordinary decimal digit and non-ASCII numeral.

Pinned Go 1.27.0 and compiled Lean 4.35.0 matched the lexical oracle on 8,514 fixed and 60,000 generated rows using seeds 17, 2718 and 65537 on darwin/arm64. Seven independent literal fixtures reject nine mutants. The scoped kernel axiom audit passed. The scope covers portable numeric IDs, valid fast-table accesses, signed rune carriers and ordinary ASCII identifiers with at least two characters.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/syntax/token-helpers/review
```

Evidence SHA-256: `30e317312d9350af0f1729677485a02cc783c9ca4290c8d7dd114ebd489a0fa8`

## Independent review, 2026-11-28

The ASCII range test uses the helper's folded bit and includes underscore. Returning false unconditionally fails four controls, including underscore.

The pinned same-package Go overlay, lexical oracle and Lean matched 8,514 fixed and 60,000 sampled rows under Go 1.27.0 on darwin/arm64. Seeds were 17, 2718 and 65537. Seven reviewer fixtures passed.

The preceding digest was `b60a24e4e1222a0e01f70d4e27b76d1c08f3a1d1d25ccd11e6ecf5e68921dbcb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1c623273fc5bf13e53b8b56369ef6d7e58d4464086af07bffa539217c0d0838`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01fa5bb33ed1878ed284da968fa5ae44f6aa2eab0355e446966b340970a14a00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53813ca61e3ff24429983b9b7915e9f7c78934d85519fac95e1a16037565767d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58a04cd0aa12b0c2ba0242c69939a8f03c2627c66e096948a9259d8826236184`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21f4509a3409b4e73d4e0f6746a332ad2a1490b91faf602dc0fc8af2127d2033`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14ccf47f451feafc563042ce41739d9de1d50345f5cfbcea5d8dc04a9b3fabe1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00337169fecb60c18f594d69c3e43f8fde1be4ac9c117662e8b6b24a21c0d097`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a2fd6d57eac38cd77175aba7b73bd0388f772bba648cf4837c0dadd68a8f158`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90260f28bd7aa0ff96048ee20cca435bf6dbca759609bac036bce014e4d385d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d7fb4953d910ee18cbf75009deca1cbad009ea2e442998dfa55250ec151e5c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9bb6828da0631c9a20d1c7850ece9de5df24e02c1852656451427edb40ab0ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `860cd8da4d2ff405d994c51170f631e7f82806eefd807978e5dec821e15933d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a8016c504c849a8d42357c69042a40238814f19e0e6f5408f95b739b801ce2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a549a42529f1e4b180b3755b998f4054f16fb602fa4531e46f250c98f6db362`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `962232d8e07d18b6899662bd09f510aabcc46ac7085bb6c77a81e53136a5b5f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a9c41c8afe36724a204b458013804e65b52851978312e5914985284a4450db5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e079022eaf2b5bab5b1d89591f8905fee33e9ac959686c8d105db70da3606508`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4686a2d1317bb192aeec9a8eb060e802c19c5a6dcab05d11db29258fd6e69a3`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
