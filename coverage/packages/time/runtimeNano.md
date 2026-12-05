# Independent review of `time.runtimeNano`

**Verdict: FAITHFUL**

Reviewed author commit `7232683` against pinned Go 1.27.0. The fake clock retains the full nanosecond count across a wall-second rollover and a one-nanosecond increment. The scoped Lean theorem passed the axiom audit.

Pinned Go and compiled Lean agree on 12 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Six independent literal fixtures reject seven incorrect observations. The scope uses deterministic synctest time and a single sleeper with nonoverflowing deadlines. Live clocks and competing timers are outside scope.

Run the [reviewer control](../../../difftest/time/fake-clock/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/fake-clock/review`.
## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/FakeClock.lean) · [Comparison](../../../difftest/time/fake-clock/check.go)

Evidence SHA-256: `33a1ec7d97a12d2d8aac0fd4d7b9f52808add5af5226b78d75232cb010f36427`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d5e03a6f1ab879b0929ed13ed1484dd24502fb421686038d2ca6e4bf2e368a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea3658358e50ba59af976e771e882edf68f3aad2d2da280ff7297f2239297243`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `199278f4c146790ac540db666cd211d7d106b84e72a54371e3b3748df6513609`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d965fd1be3b22c55f7e0a709b0f8b038097fd912fee0d1b686a8a460f235c564`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbe5b4e977f1f86ad23ac1b03a6908df6af0f0d52db4817d851a7bfcb0295321`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1aeb0e217887bba3a735106f5ce6a81e4ed5fb8e5dc297bd3d2678e121896462`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d46bdb8bc2092ff001fabef456ad8716ad3e7486c5f6e39d150a74b9729df0f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `359b6705c279bf503df39f0c745eff551cfb0f7394f1c1364e67acd9f74e2c12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d19a5f5ce11313319fdf02a09bd36b72a5d21daf6731fa3d663ef64c4ed032c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c73e657ea5b10fb9063109b13a504eb91666314dce6a84f20d2dbb0fe918ec4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43d727c4dec3c965f5c567839a4eeb0d954a4568d05999b9b19246233c634c88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `825a86f614590a23929a8485bdabed199141454fde65923496e571c6d4b8ec58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54365f3acd9f736e4cc183b9ccafcffd015feea7ae493004486495e5d5ddee89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e33002309bcb7c8e28a2cca345957b1fd368a43fcd958b1675456c333ce92099`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. Inside a synctest bubble the runtime returns the bubble clock word directly. The fixture checks exact nanoseconds before and after rollover. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 12 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `68760c01979b3e41641e1f9e5d582e72d2866a06ea1cb8edbab2e5cd5d4a632b`.
