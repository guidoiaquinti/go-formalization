# Independent review of `math/big.Float.Abs`

**Verdict: FAITHFUL**

Abs rounds the signed source before clearing its sign. The downward negative result becomes +6 and retains Below accuracy. Negative zero becomes positive zero. Keeping the input sign fails three fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 4,536 fixed and 60,000 seeded cases using 17, 2718 and 65537. The scoped Lean audit confirmed all six registered properties mention their models and have only permitted axioms. The runnable reviewer control compares five independently derived literal outcomes against the pinned same-package overlay and compiled Lean. A separate temporary Lean driver build injected one plausible fault per operation; the restored driver passed all fixtures.

The registered scope covers ordinary initialized finite, zero and infinite states, all six supported modes, and observable receiver/source behavior. Exceptional exponent overflow, storage capacity and unsupported modes are outside this scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/float-state/review
```
Evidence SHA-256: `5eaa6f2bbbc8a95ae7dcf281a269d9ce1b02d15887f17a740eac084ec6f68444`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3e51e96cb83f804dd1d1c8b9e4e83efd6284a62ae7b0b5acccb717616057eb8e`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `145da9024f93a75b79913ae6db85c17a9473fd70d4d8e04b27e4b209cb57a8fb`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `10a2cda21f93b3aa2a517701cab585816981dd91a9fc10c5fb86c68d3aca1a0b`.

I independently replayed 4,536 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The independent control passed its fixed fixtures. The scoped model, Go check and control match the reviewed files. Previous digest `dd4549ff657832754148df2fbd52be2a9d8ac505d403d2fe8dd85c2d9dfd16b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9084f96e40d2fd86ba05435731a7b064fe9eca190be2f2c23c57adf8801fe647`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e4ba5a386c3c3ba0443c4ca26480f58d8d90069d4c4a873595cc965824e2d59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83dae619674119638683c903a803ac947575a9a4dea87bbcbe5c75608393cd68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ed60edebe29dba5b5d98dfa406c71a3405bbd6180d1b0e4f0fbea10cd07e4a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `633c57b6cedffc636d2cfdf39b93e1185d452cff71bedec814eca584e94fed81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4862df66eed704ee2cb8730da08e0b363202975858d831f35c4f67dceb292caf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e116a58fd20426958ba5a7f388cd79308cc7e721509da2503ea702ce2b88b130`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16f15fb770ce4648ed1861e60f3d62a8152cda6c8701206f852e63949b54e8e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ceafd266574f8b7001cbb0618e07b957c90a88e8ea69fd7d1063ea408079f468`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bed4c3ac649c6897d995da9e16aa30b5b8446ba84236e74f911e7f4ff79f0d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `851e75f2fa899169bf99030b6f7663bf3d10655757e94055b881cb03190a0757`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79186e0174637caee4348fc4f9e9314013341c8c0e56de717096169de3f5ec3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fee9c4e06166337b550e8991563e732e50a6ed53acf57772c6128c493280f1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a96d731dd3a58acdf39b8c29a3ef30e21736488e9e7c67ae36416c255fabf08a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de56967a6633ae45683115730dcdc9263f74a23b51905ca39caf24b54e1fe20d`.
