# Independent review of `time.absDays.split`

**Verdict: FAITHFUL**

The source uses uint64 scaling and then splits the century remainder through the uint32 multiply-high/low method. The model preserves the scaling wrap and equivalent quotient and remainder. Controls pair day zero with day 2^62 and check the 146,097-day cycle.

The author scope covers the full unsigned day and century words, with regular calendar subfields for the standalone conversions. Native civil-year conversion is parameterized by int width. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 6,954 fixed and 60,000 sampled cases at seeds 17, 2718 and 65537 on darwin/arm64. Thirteen independent literal controls passed. Omitting day-word wrap or applying the leap correction before January rollover would disagree with the corresponding controls.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/calendar-conversion/review
```

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/CalendarConversion.lean) · [Comparison](../../../difftest/time/calendar-conversion/check.go)

Evidence SHA-256: `44359c1116840cafb44f3ca96a068dc8521eca02354f15ca798e05c6cf31957c`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab8003fb2cfdc92f34d536b9e59ab85c3eb478f210f82cf3836a61a18d9a7cc5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4dd559e6989b5ade80efc35e7e4974c03cfe6bdad3cb5e2fc6656824e5ff56f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee6f94a7950e13c41ea58db209adc6190fe2f5e8db1dfdc25728bb18fcbdaa78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed957a95476d48fc7197ef8dec7129c8c764ad8a9d63fa210d7f19f583963ad1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `427b619cd3f540ea3a01159dc6220053089ff2fbe474a080e5d5f9b4a367cc18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c86a51cbd9b19ffa17811b2d6926a1e43d0efab1fe7b113a4e1e0c786213b965`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5334044c74b040f3fad445df8be078db381d8ec4352011e1e9bc6d5a3c294209`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbb5a8366e801716221e5f3b296c44a4dd97eba26995ea5885140405989226b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb01919a659f7fce10297e3ef7a741eb47f68015a6408406435e0c2334ad0698`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4192a958e11be9a23f4d7cfca0d816e4758171bbbbd94f4724619ff744b15f93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0848cc60babc0f840c68fa20ddedb48bf03dd26b0ffe2d533ca505c74cc2755c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8d1f204d7aa4cd88530375ab3a1480d23e5a4e994a30fe945f3dd47484579ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fca5150f1bae3401f377817847ffc8a65734585c80639516623f92c8573e5836`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3ec1a0943cfbd247229f75a2ab2da3429a26d7f8ea12887a99ac5860c18236e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbe430a8a970be77bc00f4ed59e3d01827dcbc14e2527df678e6c6788d512525`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d978e450ffd2a4983ad1085cf22d6ef0005accfe5a18dce2dc28cae43df0b30c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f62c1f9f74437da6c8272d330e21277d42964c99b2bdaf5af962fe02809d9555`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4476ef263d57c1147c5aadcf5bfc0d1d60de9ccb2acaa19f1ccc9667dfe5b61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e14aee62e60873201a0a1949f9c0b5d6386578e23619a6a4235dc4400e662b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39c1ef00666bbbb8ab6dc1a21926514293d25835f70629634d43c6d3f2820668`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `013cd1acffc3bc7776dfe19d5d5a507bc7edb0dd21e9635f8e13de7d089936b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a087b5680172d06fc035e30d022612cd1da69520b40ba3a9a79ac69788305f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31109c6154998d7d18e518b51f99e1070065b52735a06e043bf19df3775f0ee5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff13877c2137d48c5fa66edb54a67994f3366fb6442d0a7322c753f8f10c9b29`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model wraps the initial fourfold unsigned scale and splits that word into century, within-century year and March-based day. The literal fixture at day 2^62 rejected a temporary wrapper calculating the scaled day without unsigned wrap. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 6,954 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `6964f35160558972f360c4aa3bc1b743767f2584ab0ffd5950cd13bced13ec98`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
