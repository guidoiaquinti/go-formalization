# Independent review of `time.Time.IsDST`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ZoneFields.lean) · [Comparison](../../../difftest/time/zone-fields/check.go)

Evidence SHA-256: `68f33f580e088495e5d64300486b96b4de7d3b7e29489074bad6bdc9875b15ba`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d7d8aa8c48cd3b8daad55f14bee439a10896da865876891d7531069e043062c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cedf18494f79f8b97efb3ad47fd1119cfe9347df91ae90a6850969022f06d103`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2792ecaee78f260b32dec8a1714682d0e3d965d54661eb4ba87c63e30a9578a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `277d812b333a58efb9b2938efe02e2958b0f8817a2abb7e856bc95ed2fcc6d8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b14a147adb8443b1577d2565de5248d75be1d8079181bc74f41219d66964c01d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef74592e2465b67948fa407ea72f87f6e7a7329f7fdba65bc6fc021b97c92a63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19a1f6069d79dbafa217fa77c4c433f9a130ad70ad71e5a20c246c79c85d4fd2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebe7e70e877a32143b40e03fc99d2ebe38f9247aeb997265568e93f2594d9dbb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51c86781dbe5ec51d40b5d8b9b2ca2c6627866357a857bf666f11fe07cfcc140`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `821219d65c65994c57f34f5180c399366513267cd7a792bf1abcf9d463ae6e48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24be93e740180c3c18706a23bc1311927b7ec4526cfe2135bf8d6e18f665dd65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ecfe725727deace109f921bc713a05e857c55bf0b086cc9508aabae081e21028`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e492a361d9f9826307fad0ec5087b658e84167814fe64051596b3b647a81557b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b6e6b68ca3704be1d67bb06159ef29b99886e8db82f0beb6efe044f76bfc215`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee75e13b048573186c95bd16b7e27a0af1b0d2c503e7359dd5400a2cf737ee85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4023ea827f82dc1268bb833c9ecd72af6cd9866b8e631dc5f0bfdc393745fe4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e9accc4d448ef18ef1e8272fe3782aeaacdc12babe284449eb6766b4d164e1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e569eaa33ce604bd83dc1905bf407adcdd0632033ee4e9382c4c507197e12f74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12d69ffea0fa275df13713dd7d989da9c9ab591130517e52efd43417bdeb76ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8550ef281900b164dc6047e34c766192d0040e9e76e6d4591521098e0c2c2e8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc62bb76495396c86d524bddbe247febdf499b200c243adc7e6cba01748e8ad7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e56849498e35c0cf60709968e9faa1d332cf8e3e87eaeeeb258de54d09082ba8`.

Returns the resolved daylight-saving flag. The pinned source uses the resolved location fields for zone queries. A missing bound produces zero Time and a finite bound retains the location. The legacy functions convert between January and March epochs modulo the unsigned word width, use a zero-based day of year, and ignore the full-date flag.

Pinned Go 1.27.0 and compiled Lean agree on 1,452 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Four independent literal fixtures exercise UTC, the epoch and a zone transition, finite cached bounds, sentinel bounds, and leap day. The reviewer checks reject a changed result for each declaration. Native fixtures use fixed locations, and the Lean model receives the resolved lookup result. Environment-driven Local initialization and general zone-table lookup are outside the claim. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/zone-fields/review
```

Previous evidence digest: `5fefd32831b93d210acc32a581c0adf102bac6f6dfde67446b0c259fcbd4f579`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The result is the daylight flag from the resolved zone. Always reporting false failed two of four independent fixtures. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 1,452 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `01e0880455953b29d853dc4c899be4b6748bb811579456639ebc63e9acec4639`.
