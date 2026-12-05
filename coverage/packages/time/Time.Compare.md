# Independent review of `time.Time.Compare`

**Verdict: FAITHFUL**

The source picks the pair of signed monotonic readings only when both operands are marked, otherwise comparing wall seconds and then nanoseconds. It returns one of -1, 0, 1. The theorem checks the two-marked branch and controls exercise all three signs.

The review covers raw wall and ext words in the pinned Go 1.27.0 declarations, including strictly synthetic words and fixed native locations. It exercises 18,769 fixed rows, 60,000 sampled rows at seeds 17, 2718 and 65537, and 9 independent literal controls on darwin/arm64. Private methods run through a test-only bridge with nonnil receivers. The scoped Lean axiom audit found only permitted dependencies.

The shared reviewer control distinguishes four mutations. Decoding zero by instant coordinates disagrees on 1 row. Unsigned monotonic comparisons disagree on 1 row. Always comparing wall coordinates for marked pairs disagrees on 2 rows, and choosing ext when either operand is marked disagrees on 2 rows.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/time-compare/review
```

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/TimeCompare.lean) · [Comparison](../../../difftest/time/time-compare/check.go)

Evidence SHA-256: `fad488ec0d2f819a00f0cd5d0075d41b3c8ffc4a1a56d3788155b68c555b5930`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82303e82226479860bc8367ecacbdf267d68209324c29cccd20a2e3990c2bff7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b589476bfd109c1c7567f3f8dd45db501472f0ef36092094cfc45ef1cfcae61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80f71e1041ab420295a44ae4589af6410fd72c73b266d3d752dfab69f772f558`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9556fbb9a1cf34034a8f577553ed722ee5fd8f83a9b43b68f9dde945825c62c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `696e75c51c3fd8c1e70d3f6ac7b85ab94925d7ab0bf5bced1878fb87d6eda57c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `553e219935457dbc047563e9584b999352815c98175dd77f534a9e22922b1e7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b5001fc2223924a8985128ea9c9b07b307eaa84bc224d2413d731b4c31194ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c58e07c2c72f1fe53723f7f7df6fe2e2b7df18a6227a5e77f0a12c1d2d2e0d2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c205f56a76c3f5a27c9d8470010132d8cb035b09671c6f709c688e4aeb90880`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a539d063af75b17987f7a54db64963fb36589434393ea8d64c92c0c47b4d569d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c526301193bfa0634fb7589fd977a3389301d30ac4bc53639955d7db4dfd4b97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d698992fab838ee049c3c85097eb50889eeecad66a0327614de9129e6ba45d6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e99dce609f5cd548af4241dce72c74144f5ccc3878c4b87a27f382d9d2d838c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7481051d568a8bfd5d38584eba4e947c7ad92edd58822eadc65967a8b764942`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15b25a11cef2451cc8bb20bcf0f04cbd4f62c51c2773a370196fe9dc603a49e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49b71a8c85e742a59a48f21b605b58e4891d35b4c5f2e69f631073a760bd7379`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d271cfb52094fbb1d500472115d242799061b536c8904fff460ff15430e5465`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73654a776ba6d67f92c83eabaaa76803c078aa337ebcdfe5fbb3a3df7cce6da0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee64b0b4877e4f473abedbd034f94e0d72385454179fa6dd1eae04d9597ef7ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5f9e69f08c6c7f308b1934bddc53d98586abe4a28fa5df5ea879d11e9033e30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `283ad43974fd2cd9f089cce83c55e87b34e4616fdeb380d237aa251152796c01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1192f929a2f9a301c0880dcab61fec2b88004be25351eb08cfa0609bf2899dd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c25884408c8b15790910ee3598cd2a539871763cb367524529a95c3ca660a17f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8b3186bc64548b06d27e5685e37b2b86ae5104d2f537a9bea889bb29db8ce56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ae1c3dccb46d546d10d411eab05962d372e41ec32d73d1e520bad75cdfb6125`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model returns the three-way order using signed ext only when both markers are present. Controls distinguish unsigned ext, packed wall comparison, and using ext on a mixed-marker pair. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 18,769 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `0497a0ea65fd7e384f6b5d9ed95836d47c9da18cfe0974bade374d3a09dcda76`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
