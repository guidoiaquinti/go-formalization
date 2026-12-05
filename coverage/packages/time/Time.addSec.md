# Independent review of `time.Time.addSec`

**Verdict: FAITHFUL**

Reviewed author commit `b70dd68` against Go 1.27.0 `src/time/time.go`. Packed addition keeps the marker and original ext while the candidate lies in range, otherwise it strips the marker and recovers extended wall seconds before adding. The two negative boundary rows distinguish exactly representable MinInt64 from overflow, which saturates at -MaxInt64. Replacing either result or retaining the stripped marker fails one literal case each.

Pinned Go and Lean matched 4,860 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Seven independent literal rows matched both. A location-clearing mutation failed on six rows. Native checks preserve the exact pointer, including nil and distinct locations with identical names and offsets. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/clock-mutation/review` after building `godiff-time-clock-mutation`.

The scope covers raw wall, ext and argument words on nonnil receivers. Lean uses a location identity token.

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ClockMutation.lean) · [Comparison](../../../difftest/time/clock-mutation/check.go)

Evidence SHA-256: `3955d04d054ed67e408ccb4b50a9c1d7f546e60d30ee592bf2c3408a74c62c17`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `250ee3b3475c26577cdb03cdb81e3f90c197bd5b9bcc805659f2b0994c91fb5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1dcbd3da971f8899b42d09280942eb2808f8f55bcdac33cdc6908c8064a07106`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27744b7405d5110b079468a8bb8656ea1584b1c1a5c2f9b932b8b8f33ed06226`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f222f4e3943331c7cb0e5053ce129aa1fa7c817eeaee47c8a4be9dda5c464d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6827981b62cb4bb3979475acb803a6d1221977c5bf98d7f35ff9bd7022c2fa2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b158d5adc33141d8947b3221ef80edde8cdfa502d2b411e70697e7b019a0f5c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d813f9a4a0e6ef6876247de1239733ba7d03c5af84eb4a972eb0eac0e3bc0021`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6c6f97ea65c4202d1da060d45517c4973ca25c28d0d57248258241f2f9e9988`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff48c18e3b3e614ea8fa3048ddd2835277939fac67b244959aafa644bf8a876c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a361433073a0d6e792d8a4d1c98126817b8ec573d9bb0472b5ef3ebce672127`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36404f937e98d303c9cb57e4b0688dc189ba1f14ee31b94115cacde418229ec2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b07df261324324e79f1275b513758396b86e3a81c0e74c014f2f93cadf1e34c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f3c8ec935869399c0ec11bae7300f7dd88c3d7e90e2106b4336f01c4a3f4c5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d273b5106edba7dfd20f1e24198445ce8d5120d84d189108b1c361e675627608`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `140958e0fa5f00abcf90213eaac26619f7210e6fcce2a83ed20fc2f6101d5cca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `908010881bd8805ab94af1458fe225d606d78b1176cd61a3771dd4e21fcdb1a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66d5a149a480657ce3a10faca9c4b861496360c2d28343435d91a5a5c27ae3fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb8f4c6269c92ab3f26b76c11132e1d2fdc5c22716bd684875fe0dcff76c8491`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7dc8f9c86ab251eb5713636127ff2fd715413a243fd8c8c4c0e2c8c58a60f8ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `635ab077c7ee0b00862d9387676beac861cad3495243cfef7c74dbd299b0c1ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `606050b0cc9375645ce684da475bfd6a6fa28a786269c08f8ebe32fe641cba47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c5b06f6259211fa884309d0d71ddf72703d5c329d8518bb6472d2c55e9e8e61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a158c7ef8c386bebba8a414a4bd5848a770ad76a539f411439310b9425d96ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7d69231fce263b391e26a0ad1aa67e13529d0570db4ea874e414d716a6a7560`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0e6e75fdacfa469e6a17dd82e1503d8990aea1c13fda068bcd2fe8aef7f1310`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model uses packed addition when possible, otherwise strips monotonic state before extended addition. The control distinguished negative overflow saturation at minus MaxInt64 from an exact MinInt64 sum. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 4,860 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `13df6fbb567c37e29d031789c9f494eee652d92d5fd899af7f0d11245ab743aa`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
