# Independent review of `math/big.bigEndianWord`

**Verdict: FAITHFUL**

The first native-word-length prefix determines the value and later bytes are ignored. Decoding the trailing word instead changes two fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 2,058 fixed and 60,000 generated cases from seeds 17, 2718 and 65537. All three registered properties passed the scoped Lean kernel audit. Four independently derived literal fixtures matched pinned Go and Lean. The restored executable passed after the injected faults.

Scope is ordinary numeric bytes and prepared separate storage, including the documented nat.bytes short-buffer panic. Big-endian word inputs are at least a native word long. Timing and artificial overlap are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/nat-bytes/review
```
Evidence SHA-256: `8d67c5e1d7bbe4162948755fdfc5780086317084da10f689723a5049c7264cc9`

I independently replayed 2,058 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `7e821540e02b4b1c597e48320387e16c9268c6d4f3f4913175521a81ada1ce48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb584b949b9b696d38c81e45c771b6dc494d47a6bc769f4dd5c8aed835e0d2e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e39bcab61c31f15734a21b61119d9eba004af90cfeaf1593e80d13a37f3bd1c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `038d3e039870b8bb6c46e589c11de31ed839285e94f3a11c57b2ebe3ec0a6a77`.
