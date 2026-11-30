# Independent review of `math/big.Int.Mod`

**Verdict: FAITHFUL**

Reviewed author commit `2eb40ea` against Go 1.27.0 `src/math/big/int.go`. The Euclidean remainder is nonnegative and strictly below the divisor magnitude. Go retains the original divisor value when the primary destination aliases it.

Pinned Go, Lean and the author bitwise long-division oracle matched 210 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537. Seven additional literal cases matched in the standalone control, which detected using the uncorrected truncated remainder in 3 cases. All six methods panicked with the exact diagnostic on division by zero, leaving operands and destinations unchanged. The zero-success mutation failed one fixture. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/int-division/review` after building `godiff-math-big-int-division`.

Scope covers normalized nonnil integers, the primary destination separate from or aliasing either operand, and distinct remainder destinations for paired calls. Pinned native comparison checks mutation and pointer identity, while Lean models values and the zero-divisor failure outcome.

Evidence SHA-256: `31e8f3ca22ae6641619c0d67658db165ec9d160c705c24c8e7404aaba7e9977c`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2e779e9c2c58161679630ac34c49bc3415e799663289e316aed81836c3e53fe7`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `cfac4017bfcbdb9202d3fd33086af5b060e6a0966873f520aa40e1a3f859cdc0`.

I independently replayed 210 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed, and the previously recorded native and modeled profile boundaries still apply. Previous digest `330da9d6604a06d9b7f933cba5eb9d7baaa3efe0bd123ed7291579126436e341`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `489e28027632ba8f1e8339271634f94fa0381601668c11ccb3a4acc7d79366e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9265963cf59e64304d2c73891b8ee4ea9d3c0ced3f249e96f524b6f1c4977d7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec0a6b206a50db4fc78d80af4699c030b0e44f2d0baa3d82baabf42b1be1e252`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1eb97c0ae347658992ff1cb73e04f47001e0038f1e26a13f8c6c75f3c1dd46cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43f0914ad5fefb53c426f5145b81c47643ca92738633c3b96b3bbaefd5a4672b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc3e4c36c7a632a15797bf52edbc56cde33d39ec5407e6222cbec8d633d8c271`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d279234de49fbc14ee2d3f5d644fc164786d43a8ba4c1aa2ef347b5ddf88439`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `185a7a1419d209efbc88362bf9d304d476e2e44a41cf10fea24b7709e7e9891d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8540b1f863eac5dd4c500d8e79bb20a774de66f7c6fc1da3dd5eedf0510eb76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c348f9f3af2f722d275b94e6e975f152a5c68f6f99c20c3db8bea5d7ced2267a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `713344c2381b018d9959cf8af4162365d4b2d38ba1c41688e65ef14f0f181712`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a6ddcf72b684312edc96df4ca5b873c02af3ec91e1585e5401002f47b5b6225`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed6a4577ec0e43af89757c750634c7f37206fc4e09d21b759c388779e0bd62f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21642b2fd7c6b7311ec51315c117b23ea4be1415ab21dcbcb11e8b612b5707de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6384e8a64cdcfd7f272f7ebbecfaee962b00879609d98b3ab71e821baf96ac1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83c466046ec0497159c26ed84f5557e50ce2020581da7d64ae2d4f138c73431b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `992b1bdcf1d807a24f25b773aed61d6c9c22083cdaf57403eb6eb2be4564f655`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6f1cabe78f6ddd81dc7e6bf7caa8b62ab2953678f738533d35a959336194d76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bc6996323c18b62ead31e45ac2524d16e99465c4aa733a663d70e246a5f97f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c95b34700246e581fae437043e92a19546037d0fe1633286ca1a6ab08af6e6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6431686a23f8e0b1d49ae09e7cd70b4124f6b7eb0dcc3f206b9921f3e0148f20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7285d3e8850d6eab55d6af76ac602f3cd25107c989c9bdaf935e1cdf0d10893`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0dca3c9fdb4371c5fa678dde89f76d784c82eff032f62452eeb6e389c4a42580`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99d04d560d29804085d488978f5883649fc43f910656241fa175eb9201a894c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b768d3a0149b0e51557eab8afcfe6b32fad95adfdec916ebd5beffc0c4e2176`.
