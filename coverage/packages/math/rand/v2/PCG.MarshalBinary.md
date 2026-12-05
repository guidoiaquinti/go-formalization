# Independent review of `math/rand/v2.PCG.MarshalBinary`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/PCG.lean) · [Comparison](../../../../../difftest/math/rand/v2/pcg/check.go)

Evidence SHA-256: `a613dc91644c70ec6a8e46b5466046821af05c250175d18f288f2f582a2e782f`

## Independent review, 2026-11-28

Go delegates to the append method from a fresh buffer and produces the pcg magic followed by both big-endian state words. Lean proves the prefix and uses the same field order. Writing little-endian words fails all seven controls. The comparison covers 8,450 boundaries and 60,000 samples.

The registered differential and strengthened reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The preceding digest was `2fd7b6d51ced8bdbeef179126ae386d6706e03dfd071c7dddc8c98749f640ed3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3aa9c13d546a52aece3850ebfd69ed6c7ac24dd87903c5f076f29f87654f95b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70fc82aa5f19aef3924a24b59d24f2c48e6bdac5f3a26c428a6780bf3e40d1bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a29e32f2355a7b71f68203a302ba5b581c163b06ce0fcfc135f201ccb0b68387`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35417f3040e348314af93d1771b78b4c89b531dc8250fd2b7f388cbc5d2a8a8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ed284cff2cd36454cc7bee870c0acf4cb7f123fc925a35cbf8d47ff0c458417`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7daf125ef2b58a7b0579bdcf41624999868b8a7f567e3d773b58d59842872c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `faf5d42dade1a535f7ac99da4a8e89f2089a3b555e355dfaebcace1df231269e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf798ec961faa9e0675c6260c856b658ef4f03b9b4b8706740c5dca23300a5c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b8837c97c0b2ec0780535a9b28d56da34b4a34c83e5752e4e0c622e0a9a8296`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca4ef0da3c1d042cc60dab663505846f85045778457857bee0f8fddaec29b414`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c126b116820a8b9ec11d5d6c39da63c91fb8dce65e7fbf5ca213f404976e348`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `329f67bca6e296520baea65a7720dc560c87c406d1416f5c8678e2f9f183c58b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7bf3153d682c919768f83deabe44cff2fe4988c80bf55dfac5cf3f221dd89d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3d4498341ba6e1910d08c31057ee46dc692e4dadfc59166ba4bb8ecb29ba496`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa3a4c92c7ed3ca32c609b69e6f9a74dba6c0b25962a5ff4103c8a7d2eee8968`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f267ed83560f84bf3dc920e6410d604c8eee109bbb9d9cd9ce343011a4aa0e65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90bd38d00c4585a18c64b7f063cb73bb215dcee7be106cfe4ee98dcb21e4f0c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc9572ce921e4e2c62a8eb7382abf926370ef86851d68068a3f30c59ddce194f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8553d6e259523092cb0970ccec8974d70c81e7a0499d50e4f1e9e7fce9541759`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04550e3616bf807ba2a9b29b800a4d628f9ac89d87a328e213b08c6c2cd6dc61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3064674a89acc675968e03abb99db5265fae976473c04467c90e0ad6a546a29f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43ecae859a8b0e5c4236a657fbdad8358d23258311a68270f2da637885574acb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3eb9ad95f2f524765d5ec1bed8235801c0db78ccfeb0ecd7393a49d51a647c65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b13faf9a005b234af95225abf9db12045b01cf75a7babbe0c511d8e262c978d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04fadff2e7624b67048db30463f7263fed127b659cf95a020fc6927cd582e3f1`.

The result contains the header and both big-endian words in order. The native serialization leaves both receiver words intact. The pinned replay passed all 68,450 author fixtures, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../../lean/GoLean/Math/RandV2/PCG.lean) · [Comparison](../../../../difftest/math/rand/v2/pcg/check.go)

Seven independent native and Lean cases passed, including a deliberate low-limb carry, exact capacity transitions, and valid and malformed wire encodings. Exact allocator capacity is outside the append claim. [Reviewer control](../../../../difftest/math/rand/v2/pcg/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
