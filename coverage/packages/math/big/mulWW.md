# Independent review of `math/big.mulWW`

**Verdict: FAITHFUL**

Multiplying two maximal words gives high word max minus one and low word one. Dropping the first factor changes three fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean agreed with the shift-and-add oracle on 3,430 fixed and 60,000 sampled cases using seeds 17, 2718 and 65537. All registered theorem pairs passed the scoped Lean kernel audit. Four independently derived literal cases checked the native and Lean entry points. The restored executable passed after the injected faults.

Scope is valid native words and equal-length word vectors in the recorded domain. Native checks exact alias modes, unchanged disjoint inputs and spare backing. Offset overlap and other native assembly profiles are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/word-multiply/review
```
Evidence SHA-256: `7a8147dc449a3b8a1989781f9d6907d01a059dc759b703213717e8a093e6b14d`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0d3adc20ae69bfa81df41e4af8ec4ef7f85b73b9c2b379d49843abf6c7f9d1ad`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a66990ddc465acbe3795eefe6084d97f98461c8af98db805c8da93916d44d499`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `fad3730e19f89aebff3df7455f4faf4c59ff7dd4c5f3fc800f9b1f8c2a813e1a`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1c2cca44ada78f0050ad2813250f14678b452adf7708dbe020e77abaec935a55`.

I independently replayed 3,430 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered independent reviewer fixtures passed. The scoped files match the isolated replay and retain the native word-width and alias limits recorded below. Previous digest `18b5e24f439a89d6569905638771d93bd8f61c2e555a60c0b30dd753efb679d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5cf1d9c8f5819c2fb5c53ee6b89ba82cba3d1df2b7012ce687ee2f5230b647d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `208dd2e5589616cb9868d9c6944932b00fdcf3ee66cd05df8383954939925fc6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e45211f5ea3c2cc0a5703dbc0749d3636004782b434e8b7673699f827ec25831`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2964cdd59dda3a36d430a317e59a567e9555bff1c3b61b80e89e8f9ea1d0682c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97945ac468601d785a10cd5cca90021130adefcc2686421dedb83a6ba4086a98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cd296256f7fc044ddd429482c2dea4d1a918b20987642bfb0e3d4ecd3fb006a`.
