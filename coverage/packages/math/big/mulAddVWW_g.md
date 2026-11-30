# Independent review of `math/big.mulAddVWW_g`

**Verdict: FAITHFUL**

The carry propagates through two maximal limbs, while an empty input returns the incoming word. Dropping that word changes all four fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean agreed with the shift-and-add oracle on 3,430 fixed and 60,000 sampled cases using seeds 17, 2718 and 65537. All registered theorem pairs passed the scoped Lean kernel audit. Four independently derived literal cases checked the native and Lean entry points. The restored executable passed after the injected faults.

Scope is valid native words and equal-length word vectors in the recorded domain. Native checks exact alias modes, unchanged disjoint inputs and spare backing. Offset overlap and other native assembly profiles are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/word-multiply/review
```
Evidence SHA-256: `bc798ffdf0625ac9b22d884d3e3352a18f7233b7824419fca77c854c33e4d428`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `026b2f8e7402b82052eb1d9ae99393c83d836e721112cb304a10cd5c1b1ceb5d`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d5bf8352f74daa54224d5511729a1c5debefd68b3c2aec702b0ebea15ea809c4`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5bf16d7053bc6b4a56ef13cb6acf4bc5490afa1816409285088a4731f2c32a0e`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d076c1ce628734f26808ecbd763eef325608e4f65086aec717b87365ec1950a4`.

I independently replayed 3,430 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered independent reviewer fixtures passed. The scoped files match the isolated replay and retain the native word-width and alias limits recorded below. Previous digest `d51a802f282bbaef33706e0442cfc05651cd7b10a7284b82055fe07e99ae1932`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6551e3c4ee969505ef2a4d9614e40649625a880fe988ed352f38a7231e19961`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a121c07afe4ad05a1a02720820d90bed49c7aadb0eae0f7a4926d26bd7bc9b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2f95ecf4aeb156c7d21a2c739b5ab06cd00a5fa501d2c38c9038eda09ae3b74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d36b14a4510ff875803f376e0a2572f900e40c0d40ee2bf3d758bd7036f12004`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2febe751b7dcef8ecb8c6fefa43c80621c41bfea4baf1ed159bb811ccccfbacb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a1fc09474cb085071726e9832ca2c85905bf168dab62c13a3ec2b0d327a259a`.
