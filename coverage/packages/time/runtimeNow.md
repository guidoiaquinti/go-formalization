# Independent review of `time.runtimeNow`

**Verdict: FAITHFUL**

Reviewed author commit `7232683` against pinned Go 1.27.0. A two-nanosecond sleep crosses the second boundary. The normalized nanosecond resets to zero and the monotonic field stays zero. The scoped Lean theorem passed the axiom audit.

Pinned Go and compiled Lean agree on 12 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Six independent literal fixtures reject seven incorrect observations. The scope uses deterministic synctest time and a single sleeper with nonoverflowing deadlines. Live clocks and competing timers are outside scope.

Run the [reviewer control](../../../difftest/time/fake-clock/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/fake-clock/review`.
## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/FakeClock.lean) · [Comparison](../../../difftest/time/fake-clock/check.go)

Evidence SHA-256: `a896808580aae01fa7648ecfda09722831e07dfda3032ecfcab5c2698a0a796f`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6551e634aa2c3afc8ad26f9d81b32c9b1a670e8c5852d09de0741e05d35c2531`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23a80db637969ba068d267a4625979cce310183c152e3da39c07d3742a58bd1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `993998870b40032eb10fb95d5425a486c7e0437ca0295d4af9dcc41c1205efd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76a24389f4acf0b006bef639cad805f0c48bbaa2e9c938efe42af0ec6dd90409`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d727313315b6281dce43be1bb75412e5492eba0842e0aa3ffb097f452a678d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1bea03f23c42cf08e79b59dafb8397463e9d4168ffa06c1ec30ebe7d7106e0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1b967f1267fd79ef5af2fb94fd85398ff4324d3df12e1aafcc980bd24051cff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39908ce26ce60c517be2e54b07fa01eb13b7c0d1e1c35f3e6d80f753e8d0312b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81e28a5d8468e3d0bcd510f44162da3c33f451b3836cabf8b9f0a2a69ebbfbfb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `065ba513c69791fcf5891e09b395e2c1107877703f12e9fb80e56a5a71bae228`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `457618759e13da1df9fa345b4b27b1e517d17bac64e4c2162d0ed0f372e4ec87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b76a77da6e52ad80295d1bb133438d353fa81270b9fa327a3fa3f47cf3d237b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db5e72923a22e1e971c408795360c777a57c13b1e6df3d29e657b6628e250971`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56c4dfe0cfbe3a3e78234f13bcb45e1572e9a23b317bd8dd6f6393368428a4a8`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The clock sample splits the bubble nanoseconds into seconds and nanoseconds with a zero monotonic value. Independent controls reject emitting the bubble clock as a monotonic sample. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 12 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `eb5b0333d8e31ecae0d1da96df98497d63c316402906c0ea3368b1149503bae2`.
