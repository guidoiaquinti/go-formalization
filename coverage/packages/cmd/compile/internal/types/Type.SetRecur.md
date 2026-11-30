# Independent review of `cmd/compile/internal/types.Type.SetRecur`

**Verdict: FAITHFUL**

The setter replaces bit 3 and preserves all others. The 0x80 and 0xff fixtures retain the unregistered high bit. Dropping that bit changes two fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed all 512 word and replacement scenarios and four independently derived literal fixtures. The scoped Lean kernel audit passed for all fourteen registered theorem pairs. The restored executable passed after the injected faults.

The model concerns stored bits on a nonnil in-memory receiver. Native also checks preservation of kind. Downstream compiler behavior and caller-maintained invariants are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/types/type-flags/review
```
Evidence SHA-256: `b179468369611e9c8b85ffc59adaa5f708cec36eefc42858e164b768bfe4b403`

A no-op setter fails on the fixed word whose unrelated high bit is set. The four fixed controls matched Go and Lean and rejected fourteen declaration-specific alternatives. The exhaustive 512 finite read and update scenarios per declaration also passed. The native replay used Go 1.27.0 on darwin/arm64.

Previous fingerprint `93d1a7c4f27e1b2c85cf094219b0503287124b7d5e9f707e97fa74c941f0104c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36f7258471e5fd0a6f751367cec3ddf323e6ab223b971bd8d9f18fba6f4990e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `316f882d50f4e6c80924ee67fad7e3fe57de192b77a441bfd3cdeb6027a48202`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90c460efd2553ce250e431c1131a1d0745420d3c41fd135c6c153bfb97597b34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a019b6c904e32ab4385ebe47723bf84b7cb1e90bd3d8f05e6b0e40102afb03c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a15f9671e5972d956a035d68d1170d35149de0a12bc82b83173400dde43751a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1d286a3a9d0cb01ca5411668de99c8bd1cc0aac91e7b3021b5ba73daff66a3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `650b959a40020cc53fe6406c2119086aedc57138aff8dc8f0f70039fcea325a9`.
