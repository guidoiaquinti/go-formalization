# Independent review of `cmd/compile/internal/types.Type.IsSlice`

**Verdict: FAITHFUL**

The pinned predicate returns exact stored kind equality, as checked with positives and independent negative cases.

Pinned Go 1.27.0 and compiled Lean 4.35.0 matched the oracle on 60,600 cases with seeds 17, 2718 and 65537 on darwin/arm64. Thirteen independent fixed fixtures reject twelve mutants. The control also compares 60,000 full-width nonnegative array bounds at seeds 59, 149 and 307. The scoped Lean kernel axiom audit passed. The review covers ordinary initialized type metadata and the valid kinds for each accessor.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/types/composite-access/review
```

Evidence SHA-256: `5683abb3b54e326550d2ed211fc2a07d00b6c0555419bc2ecccb6af9069ad72f`

The current Go 1.27.0 darwin/arm64 replay passed 60,600 Go and Lean rows at seeds 17, 2718 and 65537. Thirteen fixed controls passed and rejected mutations with counts [1, 1, 2, 3, 1, 1, 1, 1, 1, 1, 1, 2], and 60,000 additional full-width array bounds matched in the reviewer run. The exact element pointer and channel direction remain part of the comparison.

Previous fingerprint `38af622d74c42995ac25710b2294d519b5dbeb1d14edfa6b937b7bb47404f341`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82933e5724ba189b9acf1f3f3bb96ea0148cb2aa7503d48c991f81d7e0d4bf81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78b8f963fc2be93b9b6adef222ecb20edd4e23bbfaad46a2b54bebdf0b95f706`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2afd9560def350968f1b7263a3864f16104cde24c56b59935c54344e5990fbc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `defc7d166e9f013dc6d73465e8c6ec1322b4a26d9cf3b642716f8a1f0964db4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a49b5df1e1187c9384aa3854cfdba646a759e58c3faad5cded3dc5b205d4469a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76ecf48db7cda43970eeae8b8657c6ba60ea7809339f0f6a8f24c70646631462`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a122d613f2e501757bae48f7fb5b2eaea84dc4401066d88a8378f0b7ec4fd334`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `869e2b2baa9a78ffd894e04463595e096ba0ec8cae8a61c8538646095e99f4a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75765d56e3bc16b4e6fbbb508599e67bb0a36c3d34a7ae6b2a4649986c9ed97a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1aa8c8a429e7af5a53217e9ad0cccb4928b40327668d8e5336723812becb221d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4889dcf522edd7768ad641b169aad2b205b54cd7d43b9ca661954edb5238238`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0543c5d6d743244d112fec9afb886a762a52059dac083ef5c4e57fd31705a4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3ac327435a09f62c8b66b950c4b3b3df48a7e1920ad2a40873ca00da71a5230`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f741da04a4733512ed765b732dcf2456629e82c37ad1a660bd8020b16bdce367`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2eebf0b7d85863ad98372c39a750ffcfe3685625e2e9b0ce77a545281ef69654`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3921446e619b39e284535799e59c2ac68993027fdf0aef9f03f9997429ea45d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3f75e1d65b1cfd61995a2fb41fe103ea6f01bddbc4f04b5488551497f924185`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `848d9a288de25d79d631aa686afbc9965f273ea52fd9d0b98e4a5808cc55a4c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `768eb3d882374b75140899a5f52e8a8677a18b72b3731df96b29cbb363c6003d`.
