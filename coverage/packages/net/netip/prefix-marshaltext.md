# Independent review of `net/netip.Prefix.MarshalText`

**Verdict: FAITHFUL**

Reviewed author commit `33799c2` against pinned Go 1.27.0 `src/net/netip/netip.go`. Prefixes strip IPv6 zones, preserve host bits, and write the decimal prefix length. MarshalText returns a nonnil empty byte slice for the zero form and preserves the pinned invalid-prefix marker for the nonzero invalid form.

Seven literal fixtures passed against native Go and compiled Lean. Emitting the invalid marker for a zero-input marshal changed 2 fixtures. Replay using `GOTOOLCHAIN=go1.27.0 go run ./difftest/net/netip/port-prefix-text/review` from the repository root. The program checks the exact rejection count for each declaration.

Author evidence passed 6,296 boundaries and 60,000 samples at seeds 17, 2718, and 65537. Scope covers reachable public values and feasible append buffers. Exact capacity after growth remains outside scope.
Evidence SHA-256: `9a3d6c235262fbe101d26d21e299c9d0f279d6f6617219c920f50c37e8f32878`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `196bad043b45df92d74b986a8f00ea00ef4aec24605371370ae5c00749d15e50`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb92d2e951315917daf6a3b0ffffd673a748bb9ec05e812f5101a17b9e2bbad4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6fcf194892c7d61f1d5308f1e9b80d450a68cbae0329febef9654a02ce55847`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1f080a4fee54c02d00d205cf2cb86660c89b4e37b690afcad52e9ce5c859c6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2b867770bf05d7ad68d59b633ea88fb008df1da7070b09b445ddcc9b03eb433`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4959dd71f2082e48d2093fb7ed6adaf7575bbcc59bfcf4196a9b079b8d64541e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b47c5269141dde5b72fd005349a83862339df50aa19822ed0526af57adb3bc58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66cefa42d57b5aebaa7fdaf6e372740bb01414e612df6bb712f88d5e36432829`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bde1ad7b57ba22aa535f97f127b01a89f036009b96ca0644ec5436a26749cff1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98a718e513d9604f9f69c218198de9e6ebd377a558949798b82782552adbc52a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f7d2fd5445fc40837329ae9d9accb13b6eefa4aae5d62c4bd4d852d1304a9bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f394964bb0b00a7734aaee5fbfdd848512b795fd42621c2629f94862c8f5dad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7392d95087dd0b5b93f52ba88442722609f117dff513b27d1ff7ac3005f38330`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1152525acb2a276a69d14e9d9ecd7a6ba93fda7eb3f561cafde4beaf9cf50ca4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5532716f8e28985712d879b198a46886c51004635174e1d339b7c5af99709b79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5e477169fb417a6b46576a783defd1d5c6a18b6c5c63743709f4230392e563b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64c30f7789a26f5b299b15b81a69d4c708d309f02e4afdc2012bf65a91da0f3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `746153fc92f495b561add45388ac3635a5675b42bb5be80e8e786ef1f31e4eff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34e59a65cdcfe6ca841896264c2c81f4e6d6356312468ea6566f2498fa0ec589`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `221bdade535aae3acb777ae0d04d0891edd429ae892103579cb9a033b0d6ebcf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3fb751570660fdb21208e38910b8bb49499353fc50016ff8e380b19446ef6d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f68c380ffbb697773344a3e9b72f39110d08a7a25865c3f64555f8810be78a60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f6a187dae878308eca74c9f19660be14cd8765fc30298914200449f1d20ff91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f35a15cedb08d3025494b704f9344f7e205fb2e974e282846b48d8bbba9f0a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94dda1eac5a4a747893f2fe19c2966d7c16ba47364e79bee4de624a63639ea39`.

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source distinguishes the zero prefix from a nonzero invalid prefix. Returning the display marker on zero failed two controls. The differential replay agreed on 6,296 fixed observations and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `24d08140d6258b39980c549d1b1d89bf0aaecec1b5d830abd46d1cdbc4ed3048`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
