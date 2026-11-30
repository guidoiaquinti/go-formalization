# Independent review of `math/big.Float.Append`

**Verdict: FAITHFUL**

Reviewed author commit `55ff1e5` against Go 1.27.0. The output preserves the exact prefix bytes and includes the public sign and infinity handling. The ten independent literal fixtures exercise normalized fractions, shortest and fixed hexadecimal width, halfway rounding in four modes, exponent carry, signed zero, signed infinity, and prefix bytes 0xff, NUL and a vertical bar. They reject thirteen incorrect output observations. The corresponding kernel theorem passed the scoped audit.

The full author replay passed 5,400 fixed and 60,000 generated cases with seeds 17, 2718 and 65537 on darwin/arm64. The reviewed finite inputs are exact dyadics with up to 64 significand bits and 96 bits of stored precision. Native wide significant inputs, exponent extremes, other native platforms and allocation behavior remain open. The public record covers only b, p and x.

Run the [reviewer control](../../../../difftest/math/big/float-binary-format/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/float-binary-format/review`.
Evidence SHA-256: `9426318bc4c0f2ee4016eba43f679d8dd1a569ff63ffa832558a479dadf0053c`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `dbeb680488ed43abeeebc0577c0563dc8cf4c9e504e43103fa9096d4335022d4`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f78024699a44483c259144ead9092f9a0011674eec94a536aa4336c9c88b1158`.

I independently replayed 5,400 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed, and the scoped files match the isolated evidence. The previously documented input limits remain in effect. Previous digest `6273d8eb813caf6a681b0eb52f04d6a5e99d8a7ecf69380dd4e1473ad463b676`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34d3d893269ba8d5a6024aa2ecf7d1dca0601280fd7512df7070b51250dbc2c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80a7b4de8b0239d16ac0c9a48af0ae58390269980f9d7901f1c48ffdca6c8c00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd391669af758cc296f39955f5b58ded42764b66178474b3a08d9befaf245efd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68998a66c4a850e78ff14228e8cdcbc268fa25027808c94d24f04d4a22af2f5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae42f63c9e62cb8e2fb39c925c0242166a13f8ac43bef73c9dd3f5f19ac52dd4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3696ed95a0e92addb184aed6db190f81f5703dae92f2713aac3e21738a9092fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24311f82a04393678abbe36da089a521c8ebdd253e8a82c75060bbb0d2b86ff9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c8646d1e27c8bc8973bc60f077c426b74c65cfe19f2971a62009cf3d690a938`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `889e0f5cd7ab06c9a9aea37753011de7eceb23c3b3b0a7d594b51fb79da08277`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20c6d6567d7c8a61e1199aa1fe8b6fbb4211f642fd25f0c8875403c15c3c6111`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e41ca07800d2fcb25bf6ee4e6d843c1d7660b73c3ed8f3bddddd2c82376b978`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2252a683f21480663d65c2f3c43a7bd5d20fc261268b6f994dea67d691316010`.
