# Independent review of `time.legacyAbsClock`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ZoneFields.lean) · [Comparison](../../../difftest/time/zone-fields/check.go)

Evidence SHA-256: `c0440cdf01372ce9a03d184b17d5b0d1e5fd890da2cf326cb9ea70ab5ea729f7`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e77c771a0fb08df9727f1ec46eee30acff41d6bb3c70ee4d44d62c9f688b5c93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca83c641401348ab16febe13a8a5b150212e9a864f19390e764aa79e1e6220fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55731b88a5975752c7f357d8bdf363986e5f8ba62a60c8e689baddb074618080`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4247278dfdfda7e3c21c29ad54f92c568140c965b3f6776cfe1e6708875eab4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d0058ae300ebc51b1746a0ec06be67cd54967f086a6cc87c95e0629de1f64e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a3ac9faac722c445abaf79c1ebc6664f26ff32af8626fcccbbe3a451d027a34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52fe670b51022169ae346bf8276c8545e970e140cb95cbfce2882140e44ec3fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `902d332c112d1b11f9ad36a756e9296ad35403f7e53f31dc381c377dbd0fc676`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e48d9feb9d3fb412dc1bad18ab4b3bb0a686f6a262c96374ea97d2a95eb0acb8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd82c791a391684a29ca5a7633fe8c3de3f945af756e5ba62ebfe4d74b4db689`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f3f33ca81fa617ec6ff78432fa3c4c1b06bc91f67ff8a36c679d48a988babd1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6bd18560712d2ae53b199270199811c14341232a44e1f9961e42246d04374f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbeace7441bf34f6a297efeda160b3fbc487ae804a4c62c716ece263af3ad399`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd220b16f5f42761fd06cffedef7a6551415374417dda9916b04a990cebbce47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec8c54332db3b574104a87608a1d85210ba66179fb70f357ea3cbaa72468e0c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3930c0304bff0c83e9f9b69ed82df610bde8e3528dc9c8afa3d7669ad2247366`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `500957165a11eb51b7374c54dac2e5017f8ed1ec3d57b6e8d9579387a549334c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48849280e49d87571dafd0af9166b5a775d2aaee51347c928fd77fbacb4b1dbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5529721cd03010bbe734dcdfcc920fa08956e90a868f954a78a65532893a243`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83bcce66fbec55add5553b177280e8920c0726f977f9b64a12c5f68eba750185`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77a19b98b5568db007a81756d38f5ca95efe643cea2b421cdfb6ea594cf72aca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f75ccd0b992957758e4a1a91228e2cbff771e30a1c450fad6c937ede2e2ac7e4`.

Adds the March-epoch shift and returns the local clock components. The pinned source uses the resolved location fields for zone queries. A missing bound produces zero Time and a finite bound retains the location. The legacy functions convert between January and March epochs modulo the unsigned word width, use a zero-based day of year, and ignore the full-date flag.

Pinned Go 1.27.0 and compiled Lean agree on 1,452 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Four independent literal fixtures exercise UTC, the epoch and a zone transition, finite cached bounds, sentinel bounds, and leap day. The reviewer checks reject a changed result for each declaration. Native fixtures use fixed locations, and the Lean model receives the resolved lookup result. Environment-driven Local initialization and general zone-table lookup are outside the claim. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/zone-fields/review
```

Previous evidence digest: `965741e0ac04e46d20a9f0cd14118bf5b07e5aa5bec8051f4306abfd52e13835`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The helper adds the epoch shift and splits the resulting clock. The independent cases include a non-midnight result and unsigned edge words. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 1,452 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `a56f3506e994d4446479e67da1ea801d68e32906c02480d5d7544d77967872e9`.
