# Independent review of `time.Time.YearDay`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/LocalFields.lean) · [Comparison](../../../difftest/time/local-fields/check.go)

Evidence SHA-256: `6a381e8252bde4aaa40ef09b1b2f9fb949fc04b809291e0366bbe6ce92b15f5b`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76fe8d62e0285a6b5d5d433a077b1896809149d951ec76f55d29e4e5cd65222d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f574294ed40972e986a9c6cee219fc51fb79c1b0e3f0e937ffb2e9abf3944c35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `360747d9414b56166905d95b11d291ac6bc51ad22ba1b3a8c6e93cee51f3c4cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4d9da69ba1828de8330f5942be4c32b1e3896c6085de3a43b7ce5b17ff7b094`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94abf16466c5e353fe4a871c6ffb9834d4c9c6a643d620868a20f74f2769a95f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3853f465eefd4704582188dbeac124d1e1e7be524081a2d4da3a0d97e6226ccc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `988761f88b95217150afe6f8c9354a7b927118fea19e7fab3c6f1de0cd766570`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54c2a9b1ef445c98c36b5f97ef4ff56d099c26243f4cc53efcd83e58cccc60b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ef2b6fedeeb6737cb2145139965e9eb819c554d4253655008b269e0d1133660`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93decf64e90fe4365ea6003268985c977b01002f6569c16cd18eef28153d3309`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a28afa536b19f47a82a4a4dd6efbad2743895318782dbbd1692222c127d2debd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bcea0d7fc010b1586a007db8fe4ab8922a00f59bc362481deeaa582b0db2dd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a4c121af4de94b608e4b615f03be48f2cce226108db4504f114951c2b0cd509`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffa4d26fa0f7521c49b552dbad4082a786603012ed1725c97a8c1da466807053`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8efcecd39abc1a54a511176e940c25356b4f37ecee210d316ba706b3ac6f1686`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb59b5c2ad5b246372b37fc3dd245c565f83e2f30979036ad9923a4c2476be04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33cf6522eea71eb0486ed977a105f45f701127a1915fff10d55ec032bb5eaaad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `deecb9596225242f9af2356e6c78e62ddc298d0555b3ad6f8b263dc2de822659`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4da261036c235bdd579e45329d18a5f894736a24d4f1a1fbd29ee61286ed3737`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e1128eaed7d2dc9786415ffe5c7fd6917ee60bd5363a463312d39d3fcca722f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77a0de34c44ae561756a4dd4da63c4a46ebb90c86b5b63e3cd7422af8822dae7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c33bad98d6bada9c6ce159513a4e7c440221ed0de41fc25105c2caa3541aa3b9`.

Returns the local one-based day of the year. The pinned source selects UTC or the cached/resolved offset before unsigned March-epoch conversion. The calendar and clock fields use the resulting local day and second. I checked the half-open cache bounds, native integer conversion, and the correspondence of this field to the registered model and theorem.

Pinned Go 1.27.0 and compiled Lean agree on 3,672 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Five independent literal fixtures exercise UTC, the epoch and a zone transition, offset crossing of a day boundary, and leap day. The reviewer checks reject a changed result for each declaration. Native fixtures use fixed locations, and the Lean model receives the resolved lookup result. Environment-driven Local initialization and general zone-table lookup are outside the claim. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/local-fields/review
```

Previous evidence digest: `80d7c93c15460a809534a266ca37fb8ae8f0c845ac26c85146011143ed3a05d2`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The ordinal comes from the local absolute day and is one-based after the leap and January rollover corrections. Independent fixtures distinguish the local ordinal around the epoch. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 3,672 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `fcf7c07f59c192bc04a80e8bd4e07353a9209bb102688e5faf693895a7d130be`.
