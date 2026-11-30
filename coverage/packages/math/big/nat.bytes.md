# Independent review of `math/big.nat.bytes`

**Verdict: FAITHFUL**

A one-byte buffer retains the low byte of 258 before the short-buffer panic. Preserving the original buffer on panic changes that fixture. A successful wider write preserves the untouched prefix.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 2,058 fixed and 60,000 generated cases from seeds 17, 2718 and 65537. All three registered properties passed the scoped Lean kernel audit. Four independently derived literal fixtures matched pinned Go and Lean. The restored executable passed after the injected faults.

Scope is ordinary numeric bytes and prepared separate storage, including the documented nat.bytes short-buffer panic. Big-endian word inputs are at least a native word long. Timing and artificial overlap are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/nat-bytes/review
```
Evidence SHA-256: `b541d004b42219d42266745ca14e889331d7ea665eb4243e6cc66f1044caa7d3`

I independently replayed 2,058 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `4d8c620199022616be313667d94f99f2ffba466f3f5a4fe70f268fc5d1ed61cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcdf026c74b3c7f291c0a012e923312f2a2409f748ab5612c20cdfae1fbb9874`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48b1d62e8febf1c92fd7f5516ba0f7ee341f5ca227cc498df8ba5c776a439ada`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15c4e17c34c00c5f1f31b85bd2f1160c58ee1f631321f1523f70c4d8d4cfb655`.
