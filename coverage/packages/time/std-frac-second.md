# Independent review of `time.stdFracSecond`

**Verdict: FAITHFUL**

Reviewed author commit `734e225` against Go 1.27.0 `src/time/format.go`. ORs the masked 12-bit digit count and non-period separator flag into the existing native word. The control detects replacing existing precision bits on one row.

Pinned Go and Lean matched 7,920 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Seven independent literal cases passed and six mutations were rejected. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/fraction-components/review` after building `godiff-time-fraction-components`.

Native format words use machine width. Fraction scale is compared by its raw binary64 bits. Generic fraction parser scope includes raw byte slices with capacity equal to length, with native sentinel identity and no bounds-panic payload comparison.

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/FractionComponents.lean) · [Comparison](../../../difftest/time/fraction-components/check.go)

Evidence SHA-256: `1c0d1e9ec28833ab4827205ed86d76b7847749eda0687022669e5a495b6d0018`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c297296e0827cdfb7d60257321003aae1e6544dec725c7ce219d9be43cefd47b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `116ba55cef6ee9a85474a2c8d9b366b390ab9806ad55112b27161dc48feb8cc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f79659f7bcd6fe012a18cf23ac0ae3e018f08b19a5f5ce79f17b7fe56e61dbed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a791db0978db1ccdbc11806e5a6d6d941695d2d896d490ab5243d345e4ff781`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca2fe1fb0d50a6387d90ff9bc0accd6a351043b3c12e7effe1c94397b44ee653`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f866eb6fa95bde93cc941d0b5cc4c2d8dbe9fe400d27e3a151381543ee27adb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbad485b3b5abf67991aafa219e52531db00af9c552fc6681d2d09f5d2906f0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29104453d47bca0c40a26f765dcc338a9b4377895053b9d365074dd1dcd40ee2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bee6d71da61b284168a9aedd8c8ab476cc17a1fb031448513dc56ec609323a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7e4aeefd477035969bf01522fa24d7ba2e7094b2b5bc162965928fa7576ba63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9afa9d9ace69ff8be4c9136dfe79d91a85e4f1d706544c133f6a2435a759bb94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c7e40ae42e2c79431aab0c8467f498cca1ab98516ef42ac9c65e37387b36bf2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47b568813895b5d0d0d45d212d6fe1d46f5ce33dbc0066b4f6a723ee6be21d9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `912196a64324258c027418d020129b91fd91c2c61e62d431c2fa8b7c8ae6dd9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50817d6e3aee0a3f6853e59398c527c10e5fc720df0aea8762f5ac997c92b9ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4319d50e19a43dcff2360aa5ccc612df39537b648e543e43f89104f829f6111`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e885b14096fe2c2ee503c22ce9fb1445f01d743a0307a297473482bc74b3c33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94edcac69231711311a4c55e02c2674bb5681f7c37e6e4c2b11a873d6c3bd790`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f528854df8142b81c39ac00b9a0b80a1f4749ba9bacaebf9b4d5ff468f43ea10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f6314ecf9d33b7124bc2b599656dd214134e2789b74a8ade6cac9aeb3f9ead6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e40c8348d0bb7649ead813d01a669be9ff27e176f0cb08b89285949b4f852aaa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8756f85f4cc8370b946cd5997c830d5cebae099b5464b7b6d32a808e43f2760`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c205c3a08def6a9c93f23cc0adf4071a5fc7e3f730f6717a45091e02ab265a6d`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The packed word ORs the masked precision and separator flag into existing bits. Clearing the original precision bits changes the fixed witness. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 7,920 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `6e129403f58256f8a85be8e50b84590ba4e2a5516c07a6258d77f16a07d18d2d`.
