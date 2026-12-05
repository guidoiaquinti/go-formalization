# Independent review of `go/constant.intVal.ExactString`

**Verdict: FAITHFUL**

The source delegates to intVal.String. The control checks exact equality for positive and negative multiword values and the pinned nil spelling.

The author scope covers signed int64 words and canonical arbitrary-precision integers. Nil internal pointers are exercised for rendering only. Storage and allocation internals are outside scope. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 336 fixed cases and 60,000 seeded cases at seeds 17, 2718 and 65537 on darwin/arm64. Eleven independent controls passed, including signed width transitions, multiword rendering and the final accepted and first rejected magnitude bit lengths.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/go/constant/integer-render/review
```

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/IntegerRender.lean) · [Comparison](../../../../difftest/go/constant/integer-render/check.go)

Evidence SHA-256: `3cca4fac444ab97c7ce6dca58af3ee32600d63be7a06b237ae760431c7fa0686`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `a3501a73ffc913e6fa60ae4071ec47b168ca2ab220cd786d24615986bfb3acaa`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `d6aa54bbaf865bb7eb524d0abb78e27f6fb3a60b96e0846cb26fd5a93b008a58`.

The exact method delegates to the arbitrary-precision decimal renderer. The Go check observes the full wide decimal string and the nil form.

The current replay passed 336 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 11 fixed reviewer fixtures passed against Go and Lean. Truncating to an int64 before rendering failed a wide negative fixture.

Previous fingerprint `6fa38cb9a36a2d84423e28efbfd44bdbd37f5493f79e4698284bc1937e306954`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71438203f00a07abed8d35a2c9df551447ec28fb0b5d4d4f180966a12fec9e96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fcc6d551873ef783f6a0892def84d492cc23521233fbd97fe9a09d28c8ad283`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `755c98339d804fd36e84c9150a8c02fe2cadef198fc6de4d88a346d4e0a15f0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78367f2c0ad1eb5abbd721da732ad1bc60cc4510dd6556ff3a72140d145b0e1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `709ab7e6a8c2b8b8db577f343fd107bb334238228fb58b8ce8925ec26db44fb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5152cac598163158e8cbedc26b0344d525aa1754685f2ad2792ecfb7f9651474`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c52678beda0e1af4798588764e07a1446f32ceb3120ced06764d019b56c76a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `536a65ab0fc3e32f0c863932e20c5b0fdf082edd1150bf83560e4c9cf9fd9d81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba6eaa45ccef49af0cae0c36cf18ac81ee131909dee37e3dd15e0b64f0e498d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5526bd0484cee6b3a28bd18a016233610d2d34bd1106d87fc4032f7e176014c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `506298cd7c7354974fcc6fd540f4fb9dde755c6200ebcd6e7e7836eb63faaf3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92a68fa4b753cbfca2bdfeebef26bad22efed629c733054613dcea78262a4484`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c14294984edd87fa89ceec02b7d28971a685a07a00abb986042da2777651165`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3edbd0027fdfcfe1df4db7c606f5c718b36b50e5ec0c2bd35312bd57e14cdbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ae18d021871d4af6001cb15356d64cfa61eb52a4bb62696874323508fcc5434`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d0f97755dd32fe3af037a438e72d3cdd0e9a4f7fae310d20082be1cc7612adf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fa81261bb104a0d1d7241ba233a067aad8ea0552f8b68b2b0d784d019153cae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3914ec8950e6f16d16aacb319eefd6669f7bb50492316e015d0fa3ed65a65fd1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06c8fb7853d8e634decfee9c73453ee08b0cea67d861d7491a4212990a35e699`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3f74d29741e92cb2829ccd354ab4a097c8074d89f0439c6880449cd0641457c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66390ea627471fd838a2a0d670e9b7c6ce84caa40b029c53faead37cba57c1fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3859066845446b14473604b76b0013c5ae4123026eaf3dac3fb569a868fe5de0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99f36cd9a395be6a01fd0784715dab78deefcc8eac2e537944e2f3a505bbad1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `133e36cbf3691a7f3e6837f887956f4f4424eb351d6717ec134eec3a3754eef2`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
