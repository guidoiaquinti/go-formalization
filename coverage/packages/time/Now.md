# Independent review of `time.Now`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ClockRuntime.lean) · [Comparison](../../../difftest/time/clock-runtime/check.go)

Evidence SHA-256: `e46a124c00795cb6397d7d5f4bb29d829cd36c2697c4c677001e6b33d40902e2`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `206ca14e36a8a398fb283283070322050b1b5b258949cfd8d92a778daa838e33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce912911c0966fbc59bdcca13f976e61f52ba5975ed1eff1cd575d6ef4e17e60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6630187a277a7bd2fc91d4a5cb5aafc4f34b4722ad6ce062d091e91ad991e873`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `297ec290aea9332c8cc34c9ddccf7bd714fb512c4bfb650f271728e53d3f3674`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37bb38cc1bd9321982ca78d31c96343e4f5f0dc894bbad93c3594ccb0e2b76d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0752d8b1b5f502211e1bc5fcc6149d412aa0b2c764676cc942ec9150e951949`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9012dbf693ba91c3ed48380269ead674e1c701a1961753ae07e27658da0480c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1289939ce92f9396ac1529cb558fef405af8a7cce2b90ac3ec228dfb59181f25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85722dbe5acc6679e2625b605a405b5744748611fd843f6fbc694994e62ce249`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61588628754d1240ad419c4492af4e20cc6a71442192c3384113cbc951774ec5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13b578b0825dc4a966bb579ea55951902d2cfac7b42878019dcdc49bb9015ea9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5cde57c00d1768ae02ed1aa9f95f4f536914913405df8f149a01a0071dad970`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db502837d21529cb9b9bd701fb6a078582a5b73c3f977d7d508e30eac1196615`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97c5e617fed30cf351019492d6d8ba9debf39f1141377d2b996093bbf3dcf778`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `585c6b43e0b3ad971513371bd59aa732a42005d422c033aa0a2fad2afc4b98d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4339bbeb5a5c91da8e8dcaf25b9afe721353418495d5a2e0735203df726332ad`.

At the deterministic clock epoch, Now returns the expected internal wall seconds and the exact native Local pointer. After 17 nanoseconds it advances only the wall nanosecond component. The model's monotonic packing and out-of-range branch match source structure and are outside the native bubble observations.

I inspected Go 1.27.0's pinned `src/time/time.go` and `sleep.go` and replayed `go run ./difftest/time/clock-runtime` on darwin/arm64. Native Go and Lean agreed on 588 fixed and 60,000 sampled rows using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/time/clock-runtime/review` checks five literal observations and rejects seven mutants across the batch. The native observations use serial fake-clock advances inside synctest, including nil, empty and prefilled channels. Platform clock sampling, asynchronous scheduling and runtime timer integration are outside scope.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. In the deterministic bubble, runtimeNow returns no monotonic reading and the constructed time carries the native Local identity. Independent controls distinguish setting the marker and altering nanoseconds. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 588 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `ca2b7e95fb25df09a238c1c140fbdc36ead38845eee0382d11ee08ca3b88dca6`.
