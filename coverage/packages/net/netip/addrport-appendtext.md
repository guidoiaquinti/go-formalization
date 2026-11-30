# Independent review of `net/netip.AddrPort.AppendText`

**Verdict: FAITHFUL**

Reviewed author commit `33799c2` against pinned Go 1.27.0 `src/net/netip/netip.go`. Addresses keep raw zones and bracket the IPv6 form. Ports use unpadded unsigned decimal. Native checks record destination alias, nilness, and the original bytes written before a later stage grows the allocation.

Seven literal fixtures passed against native Go and compiled Lean. Treating the append as a single atomic chunk changed 4 fixtures. Replay using `GOTOOLCHAIN=go1.27.0 go run ./difftest/net/netip/port-prefix-text/review` from the repository root. The program checks the exact rejection count for each declaration.

Author evidence passed 6,296 boundaries and 60,000 samples at seeds 17, 2718, and 65537. Scope covers reachable public values and feasible append buffers. Exact capacity after growth remains outside scope.
Evidence SHA-256: `e2c95023a7db845d460ef79583cbeba504a4943a2303757e56b2bae647279752`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a74f43fc96d1a6414383ca90a958cf63ffb702524ade9aad734d13aab43171e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b7aad40077db56c27e639e5c457e0c0716689a5fe048d7f74412684021a64ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08c0bd8d90820cfaf47abc75f875c8f2790ceeb0f22493e07c8853e357187c2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ef0e6766cf20cbea46f3f6f3aa3599705d056b08efcbf76c083defd425c6ff9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40718e2a771c2587e3ff220adeefea5f584373bd59f0ba8f05f1120178972d68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fb98ef3db791f222fd0669d76a3648aa455a2587aa575836414aee42989dc18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31d02ecd1d4d3c92a4dbabbf0c3294a2553e611a1f6591328f1be38405328401`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bef5e1fc80a5385976bca96460fd52dd1fa3a407973121fb9d789d840ed0f78d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfe87e5206f32840a564464906d9750be8c4ad3a9307d33ebcbb95b36d7dfcb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee2f741809c42b40d313b5275853f9fde9aae77cff2af56bf619972d52b04fd2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b41acb67d836e3148cb21f1a4af2df9dc7c8805f4a315489ddcf6858631bf30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb794d5edfc9ee4dc4c3f8b007a7a14b0d93ca68cca339f24ceebe4c0056cffa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7b159aebeb61f5f9e7581de9ba41e912fe9f4d688a1c5bc7926c3d3b3cbe10a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5715450ed90d05ae5f749b76e7dfe42a5dce5595673185a8eab64393bf54f8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35de0e97c5c1ac360cdef27c7e740167dc607db1b4245bb063b54f1351894c71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fed841246af8b79e7f437a2bd0694048735039a2157de488f028533372612303`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8287c8c559eb716b07d1cd6923d6927b3a8b423c8186aad96bce5cde5e536a38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b42b04d36d0fa5192031399d023f3e94d59166c9b500a69f08b45027aa49083`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `162bb80b8415920adc7243e9cda804faeeb7192d0ee07ef488a8e191565d271a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7d94cec4baebb7042915e8b89604f9fb8de2ac384353f8e8ade1de289fdd8ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b246bde337e5300c59551586a62afe9cb2050477408fadcad40220b03266dfc1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbf72268c80dc163284de0616e11678a809bd3ed1b22ccbfcc4e977ec2775b45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3948771dd7f82601f5b835ab718c737566c0980db21f313095703362d96008de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71d8103b1fb139aa118c9f14056a35b60bf710a3fb9fe825781e36d3b54555ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bc5316cbb4e6fa39098ac6570c4913b30d6be8a8c2138b00202bce7283c2182`.

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source delegates to AppendTo with nil error. Combining writes into one stage failed four backing-storage controls. The differential replay agreed on 6,296 fixed observations and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `2cbb882972c8d29edf9fd1b0e1b77c206616a0f1dd644eac5db8f011bb62323b`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
