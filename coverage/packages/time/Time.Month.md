# Independent review of `time.Time.Month`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/LocalFields.lean) · [Comparison](../../../difftest/time/local-fields/check.go)

Evidence SHA-256: `ad7b186a7299ebfbf842e4f4ec0b5aae9282eadf50e80ba37fa788f66854b5a2`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `667ba6a97191a9ac1c5392f722e7144c798a2dc09ea2bd8c838c30137864ab91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `effba113931e5084c6498c615d18cb2e6e8f844972f13a8f6aee34bdef84a77a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ce54d0963996bf0d9ac3e4b112da9656c94bbf4c49f5f7163f2394bc3a69827`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e3651676a3a910cf843a9884036f0e73e653de5a6eb15c4b5e16c55055b0f5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee010697d584e2e4c0a9f69792d18c04bb5ba6a9d3d3d2efa005877d3dc77e1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c41b8ff8675c51c77ae78adea3c9708bf7b1957c5b7b3c6ea4ecab8b50c2a43a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eeb3c450298c928a38fe16fadfff2b8e54c8d82759b1cf920665e2263a456fa2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d80f58b86d9f4ebd751567cb965e7a10888239011e52aa1d8709fb95469b0d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ca91f87339a59010e8f4ff394fd60207296131d016c607e6758d25d8cc2cc3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `107702fca90107f3a85a59470ccb2e082f47ce327f966c8bebe7ba8374772dd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61d223f85e78908c7354072f3e9152cda70e9a2a3eb7d5f813d28ef9296ea3f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb129041bff84128504104c85e76c9751ca8a31e1ffd7f7cf103298d92bc8673`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa7a8ec2f40ef2e65235278856f30255934ecdf4a7889261b89ebf60c135ace8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65c5b3a29943ef69e380f67fcbb5a942e25705e322fd17aa93629c24a00f3cb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab1f156a9ebe134c48cdbd7603426187dc89296813953f97aad99fbac16fb54c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd2a258969a365f46bca8e6d959c0d05c5312a6ed29fc84c7760a03be3f0d5f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca0145feeee7e1ff27347a54eafb5e9f8e97c320fcdb137c5e50101f736ee10c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ebccc7842857e6767c3e2ba992fb669c45225d5d824a87877c382983a0a3c63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18d7a5f9fe33dedf354eb63a69b73dffdc3e22d4fff215828313653694a1263f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba4760783fef8048ec43f40f0a5c7fc53d861913c6e17c0a3ccdb90f3237e37d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f841bb4628dcaaf603fbdccc7c420890cd0f1b89970af787361091a5d9617a3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c219d801a46b74eb9f701e79c4a2e4845e23cd931b90eb1de4f76c1b43fbd517`.

Returns the local civil month. The pinned source selects UTC or the cached/resolved offset before unsigned March-epoch conversion. The calendar and clock fields use the resulting local day and second. I checked the half-open cache bounds, native integer conversion, and the correspondence of this field to the registered model and theorem.

Pinned Go 1.27.0 and compiled Lean agree on 3,672 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Five independent literal fixtures exercise UTC, the epoch and a zone transition, offset crossing of a day boundary, and leap day. The reviewer checks reject a changed result for each declaration. Native fixtures use fixed locations, and the Lean model receives the resolved lookup result. Environment-driven Local initialization and general zone-table lookup are outside the claim. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/local-fields/review
```

Previous evidence digest: `087eecdce1d1b7554b74fad941c3a5363a80583144d553ae1c38b3ff7cb2d98b`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The month uses local day-of-year and adjusts absolute months 13 and 14 to January and February. The control observes the local boundary separately from the UTC date. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 3,672 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `afcfd4fba5f02745a3caaa920e8b4f9b7af9d7698a3f31cb58db1126367752fc`.
