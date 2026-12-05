# Independent review of `time.Time.Before`

**Verdict: FAITHFUL**

The strict ascending comparison uses signed ext only when both operands are marked. Otherwise it uses wall seconds then nanoseconds. The theorem checks the two-marked branch and controls include mixed flags and nanosecond ties.

The review covers raw wall and ext words in the pinned Go 1.27.0 declarations, including strictly synthetic words and fixed native locations. It exercises 18,769 fixed rows, 60,000 sampled rows at seeds 17, 2718 and 65537, and 9 independent literal controls on darwin/arm64. Private methods run through a test-only bridge with nonnil receivers. The scoped Lean axiom audit found only permitted dependencies.

The shared reviewer control distinguishes four mutations. Decoding zero by instant coordinates disagrees on 1 row. Unsigned monotonic comparisons disagree on 1 row. Always comparing wall coordinates for marked pairs disagrees on 2 rows, and choosing ext when either operand is marked disagrees on 2 rows.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/time-compare/review
```

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/TimeCompare.lean) · [Comparison](../../../difftest/time/time-compare/check.go)

Evidence SHA-256: `c4ad80bb1b0317ccf21c29627f889a0ec32c00c590907cec4425b24857456e5b`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48a697753917a668e59aefa10eae16ab29816dde4b32b08ef5a962c7c0371500`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a408789d04aff05f4bdf8705cfbd8eb6a5dea3491fe3c8da63955975de6fe45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e0a7fd0c2a4b56aa489299b9e9b6ccdc761647745471de1aa52bfa0de9c45b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2092967a3c18c4a134744f2574ead912c62751970e98f26330cb1472d851fa0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `652ade30e4096c87c5803c3e70e02296a43c0f2496e231b8ea2f45ce252dbd80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99252e54852479d2fecc24f0c5235ba0fd2ef4a024265f3f65ba1a955cb2b3b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da1bf1d39bd04b70ed9f3146baeeff9df8ace251a9cdf641a07a1c712c7a11cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb779adcbf05e0f919a05a210b7ab983d03507d44987283ec6c1dd120b392678`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bc28c1971f4a3ea9cbac04f09978d9fd050b560c9df4901d81b3984bd4e80f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ddaa7c23051f9977938101a3ba0d71083523ea3ee71c240fff8641706922ba4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a950e56cafab1658254f1dad0cc03f571e56b85cd7f67acd091255776f3abe9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec20d5b5cdb21840a8d947bb8d17ccf03acdefe4935bb7286f064485da238fe7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84c49881604ea25b8c2bb8aa87e8a3032deb0e04119ee999566fea7572371917`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d145484bbcf29f1b0d5c789e4d0b5bbdacb32d1417a64acf6466ea64cd0bd091`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41a3bca570def9537b067c4f6b20c85731fff1e24f62d4e2bf9449b9403d2f9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d31641316b1c82ddda59ec1c651a4dfaeb2df7bff5b2027d538dc387c28a03a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5753e2d640ced6270bf97599c0d58476a78a9ff9e308c88b140ab18604799e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80cc48f7f64ae0d2417b3d209a813a1b5e433f6acec01df95defd9d5359740e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b43af9e6ff886f431bcf6b8889e2043511aa089e470a8e5e2892b99505d75c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c552d7255a214c5f87331d95a05a59679cc492ceaf272c6e5730e310e4b15f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77e2676e3928d538fd576cbb8317ac231660fd6c32a0a57f500ed5036a9f43d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd7e42cfda7333333d8ed3132a3e55ae6f3e9b7964c41e672ce548c6eaf32842`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f450bd4d92b07fd2f7afa3c73a4ab45adb261cc00c327762ba8141cbb13a8130`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6123f1f4b1db007f40667b6d1ab9919d9f8147d7d5110dc72aa9bdf62df2864b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `504aa798b3f90890ca15df5b46e0d87a68ee31576f67d10d391421a415a54541`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model compares signed ext readings only when both operands are marked, and otherwise compares decoded wall seconds and nanoseconds. The order control distinguishes unsigned readings, packed wall priority, and comparing ext with only one marker. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 18,769 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `a2d40c22cc07f95e02ed9d4491cb9d1260f59b60403d76a694c34bd667490a04`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
