# Independent review of `time.Time.Local`

**Verdict: FAITHFUL**

The source uses the default Local pointer and strips monotonic storage. The theorem proves retention of its location tag. Native control checks raw pointer equality with time.Local under the pinned default globals.

The author scope covers raw packed clock words, opaque location identity, nonnil private receivers and default UTC and Local globals. Zone lookup and concurrent mutation are outside scope. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 1,000 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on darwin/arm64. Six independent literal controls and a separate native pointer-identity trace passed. The trace distinguishes canonicalization by name, retaining monotonic ext during stripping, and accepting nil in Time.In.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/location/review
```

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/Location.lean) · [Comparison](../../../difftest/time/location/check.go)

Evidence SHA-256: `fffbbf2d3dd96c0ffec6a9f0e8052ccd456ce8943f8e861e501a23a9ed3a37e3`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69c3b4fa3e2a63b579cc074b7df63408db88746498d38af4e12dc57592406b5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d61a9dd898d2e164b00e2d65f428fb61e2fa1062df693ec406bbf87cc9284fa6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7664dbe89a28b07620c95cb01e8e87a4ae81de2f42f54c566e48e63998c8102`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7607e378a8c1c3817326f8979db6c58c9e87fecf2e1d534fffcbb2b0a52af680`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50e712cc980f3c809900c24120996f25fe14c7a1a9a6d1ba5f6719df6a4a1080`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90d7a40dc94c13f2afccb5e85349df633ddd7d48aaac43111ba3344bc01c0e83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4cef6e2266c965624b623da90eb3af7e7cc01a89a01d55291d297a2a1e4a2052`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15ace9f2841407f21f30ae7e2bc6cde411c893bc9a7515c3eeef7d1603f8322a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bb94255bc9ae87093f317f75a64971f51308854ff264076d8edc70a7e0b51ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `381edc141fee6c9c1e7f61b6db1f7b3b44633586a18ca8deeaca7356f4fee576`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fe805addc7c561bb4ff10903c02c260504fc1afb989833df58012589fa15bd1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `408c5577a34f2c50a07b199f472d04c2d98ae8e16241d5d48bdb65596b01f087`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d82cd2ce70a1302dba3a3e99b56cc9c4ee8db223e3c5cacaf3ca22b90bb0aef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2984bc331e843f55231e35d8a56fc9e5c48fc5601286f709dcdd5333a44c6f6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c49a16cfb31d009fc7278f0c38366cdfcca451fa8d5e6d50c76a917dd5a30d1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfc1581c34aa29ae8b051ab7fb7bd2ab6493f754614312f23ab639610fb12ab6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1b9b2dc2da071a9c5fa8ca7d3165c2e9cc1335f8c41428b504e0893f6628c8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23a42ca98a26b941fe7454692ec39e291a2649c7428cebea36bf1cbcf515c64d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3e52bd4c82ff4f444f1c4972197325b09de52788177d8466296659e15351ee5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2130cb5a26abbe13ba809a1fb7db509062a6377e41555140b19bcd11544d062d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2c4627b6b2d98f52ff5afcc049bf39f8487c9985fdf5097b8b8f1d957c420e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1b3aaf3ebe9f30590a75349536f5bf1e213350d6717d0b8051789cf326ba5d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bee2363c08b8baa46ca765f907f0faa63aafbd64f5cbbe38ac13a8548aa083aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3709f5fe02b8917987ab771ffe14c2dc290b01344d4e38c2405537d7700c2a66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6478c153ad3e79edc677d8c8294b2ce6c3f9b0dcc157288004d548040d174d54`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The wrapper uses the current native Local pointer and strips monotonic state. A native identity control distinguishes Local pointer identity from matching labels. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 1,000 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `2f5aacb53e6ca8a55e8d5e608db2ad14c6e4d97f558f7e7c1bb311f8a33ff049`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
