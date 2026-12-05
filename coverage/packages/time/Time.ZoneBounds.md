# Independent review of `time.Time.ZoneBounds`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ZoneFields.lean) · [Comparison](../../../difftest/time/zone-fields/check.go)

Evidence SHA-256: `b35e3fc3c11258b5fd7cd7df6391aaa2feb3a67066dd4cf0c0c978124ed04d98`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `216ecbe78da6ced350ff74db8aed41de7a0b0d1bcc2bc85ee699a8b059556cfe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36d50993b94ebb43b484df7f4f024fead56ca628bccca846f5ac5b49cedb1d17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c646703f2f144718c58b352053bae4fcc1875544b5aff84e5ab64a1039c94482`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c87f0cede788382a1d035e817eae00259eb0b85f8f59c1261c03f6d2d0dae2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `217c1871102d6fea07e72fb1934b369f7e003add3905868b522b88f28e7d5238`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `feee1e5de00cca853f164781847398504f91bd1b81ffc09172bb5b34e842f29e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83a82aafe4c7a15d8a263cb775db447456149de62d6a675714fa57cf7605bbda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `edbe5e514abf1335feb4263033f983a910a8bab4d3b82f24ac3e9e8f8b2d5f18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b34c23cbc2f51bd46758cc9bdd2327f37346044a038dbd68efc44b7f97e15d44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `223c2d52145de38fba702ca89d54bc275d23b9f8a62ad2f5fc6e702e471d394a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fd13b8185f17094f3fe1dfa5faec84e7085b0667a922e0a58694ee31551b418`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4282c7b5f938de0280569814d9476d715252bb0631bdb502550fcf0446688fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fcd5e18fd8e3b241fc99bc431ae956cfa9fbb233587c51619ab127a418e2c510`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fad5d97fd6e85c95bdbbe76c57458f0391db425e1d1ef43cebde81c7471fa07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ed541af12272786db5409e3becd5fb7eeae3ccba69f8d2a575f0c8bda26b6fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8523c9515d68033460971a2e451751e2707bb97c3810525c45cb962e8fb69a21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d21ec4b68d9a8edd2b4b31b4c8a6ec767ed2f047799f2f754356ee57d5ccc28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbbfcebe29db6eb0dba004b1fa751e2dee93cea6567daf90bae709a56cafb65e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c335ce9394d7430619a51d65bfcd72b1f9e842243f62a178335bab46bd162b89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b6043273228c15b577bbb1916e92fde927c20bd97f429596b72113172079da8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f91ce22e454cc3c29b2dece482adb332c7cbbdc4a30bf6664886d03935a06b70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `151c6e3b4d862c2d038a2b91cac7b4e0e1727c7a0a9e7fceb283c05886bf6f8c`.

Returns the resolved zone endpoints as times with the original location or zero Time for sentinel bounds. The pinned source uses the resolved location fields for zone queries. A missing bound produces zero Time and a finite bound retains the location. The legacy functions convert between January and March epochs modulo the unsigned word width, use a zero-based day of year, and ignore the full-date flag.

Pinned Go 1.27.0 and compiled Lean agree on 1,452 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Four independent literal fixtures exercise UTC, the epoch and a zone transition, finite cached bounds, sentinel bounds, and leap day. The reviewer checks reject a changed result for each declaration. Native fixtures use fixed locations, and the Lean model receives the resolved lookup result. Environment-driven Local initialization and general zone-table lookup are outside the claim. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/zone-fields/review
```

Previous evidence digest: `1c62cb4d79f3586a0a5321fa059ef845b5aeeb749a17cffa43116cfc5e57842b`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. Finite endpoints are reconstructed in the receiver location and each sentinel leaves a zero Time. Treating both endpoints as unbounded failed three controls. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 1,452 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `0f782dcf156183181fc90b167f017107caf6c6b8c1edc43203c9f68bf5396856`.
