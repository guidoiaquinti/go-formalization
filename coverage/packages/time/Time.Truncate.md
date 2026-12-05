# Independent review of `time.Time.Truncate`

**Verdict: FAITHFUL**

The source strips the monotonic reading before any duration check. Nonpositive durations return the stripped time, as proved for zero. For positive durations the source subtracts the pinned positive-divisor remainder. Fixed controls check both signs around the zero-time origin and raw location retention.

The scope follows the pinned packed clock words and preserves opaque location identity. The private division helper is exercised only for positive durations. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 2,916 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on darwin/arm64. Eleven independent literal controls passed on both implementations, covering strict-half comparisons, positive and negative ties, parity and remainder, and monotonic stripping.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/clock-round/review
```

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ClockRound.lean) · [Comparison](../../../difftest/time/clock-round/check.go)

Evidence SHA-256: `9c45e5789de829589f00cf90146378b1126ef3425f4d0ba511b1056ddea8a516`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0835cc960cfb3b63db26edb585831b508e6d63a0ae6c1100be2023610f37aeb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9151012237e22c485ae04dd48350befc084834319b5d956870cf4cb2b293c196`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9458adb0b7114d9830a5153c176412fb28952dbda293c9c189bb021db59a13f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfc50b328a1726f37333741fc6ea5502a9997f0fe8221439b3892f310ce125b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d343e11ae0458b7f1ef7f7603f5b49d1ab401539ce125255e5ab52998226e10f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e29cfefa88396e71767179c6bf9dd76c68b722ba7570a21c289416252f4dd6e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74f509771f5a5e960a754eb7b84ffc6a57d25ddfd3af24d450613d738d0ae681`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bb3f0bdd4d1ae4b74193fd3ad267b65ca5d1028dd8735e8bce329f9c1f2c2fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0be6683c7c7ce114a2c91b53298931599d87b86beb91cf09fd9db7b8a64a8c44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95c569ff7213966ad050af5059b5ce87c99e29e85aebe246dfa6d16bc5ca572f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbfbdcbf465709e3cf003f2c631c982252a506dd7d366de73532aefa34377d62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0da1cf330d1a36aef028a01235274acc1dd638f3e002be9534c70cdda2198388`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5bf7d5fda54ee1922d7b2133c0f65dfaf32111167680f7f09d47c12e124b35a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ab1cdec64dadaf45ec7841dd719529153c34297bb81b560970a7ccc1ffcd78a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `667082491421a29cf96098b377565a14f4ffc963d853cfd4a95973ad472f2679`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e375f63a97ae9be9d336938ee1bd33d46ab8919d2176489094e743d82be391cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b00ecfb26ef7e0567e4ebbd9ff1d0805f5c629a8eb10a83f26ff7cada11f7437`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `092660d289d2b85644196219a5cb625954a8fae091992bb09c8310913dbe0cb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68bb1d41875ba2ad8d9ac62b7b37274a8e7471321b5a73d2cda48bf74c3978fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45fbe688ea0fd4fac4b3a29ea702a18aece5adf251bcbbbdfdcf776f5cad3b03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffdb1bff76c70e22646645c3bb2e083af420f33d448cbcd800a5236f6e6c6865`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6b0d1890887352615052fe01f963706a49a64326e190d5bf064d80988186b02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db087f516e6fd65824f2144e340bd2ec152182bbc75b12eab309138b578515a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `887c085fa1d21831a3dcea1c12fa26257d3034ac9a0fa93fa985f0ec3a8f0de8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d282bc3e9976a2bf7ad0216b46fe8f1faaa4fe7eeb19d7efb317fc9d1b8a311`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model strips the monotonic marker even for nonpositive steps. For positive steps it subtracts the remainder from the civil zero coordinate. The control includes negative instants and invalid steps. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 2,916 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `742a154a9180abaaf6a1f78dd1cc8d062b018f3792b7e7e46ca167fbf8911fc7`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
