# Independent review of `cmd/compile/internal/types.Type.SetDeferwidth`

**Verdict: FAITHFUL**

The setter replaces bit 2 and preserves all others. The 0x80 and 0xff fixtures retain the unregistered high bit. Dropping that bit changes two fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed all 512 word and replacement scenarios and four independently derived literal fixtures. The scoped Lean kernel audit passed for all fourteen registered theorem pairs. The restored executable passed after the injected faults.

The model concerns stored bits on a nonnil in-memory receiver. Native also checks preservation of kind. Downstream compiler behavior and caller-maintained invariants are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/types/type-flags/review
```
Evidence SHA-256: `f0452d2f19070c887b5254e0bb606c5119123fd76c93e9bf0ca1bb579c2c7f98`

A no-op setter fails on the fixed word whose unrelated high bit is set. The four fixed controls matched Go and Lean and rejected fourteen declaration-specific alternatives. The exhaustive 512 finite read and update scenarios per declaration also passed. The native replay used Go 1.27.0 on darwin/arm64.

Previous fingerprint `d8fd961c88a155c56522f4b5755fa16d925c00d8f31951f76ac012777747d477`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `249bad7f315c58d4ee8b13a979d0a56af4345266ef0eb681fdd9b74c31fd6f60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4a60b4dbfa5ff504824ef6fccf64c85d68cf0b3208c6b765b1160bd5ea44ccd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d772fa3199d2f9c51d1269fafd0f33a108c7f5b12fe2b37f6a95a81a393d1de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `177bd1d183095b2dff0ac291512912e282cccb0cf38f49d2b1441a2ecbfbeae7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4650a0b54b5cc98d4f8e520fa9354a3ec3cfa59b50ac305033ed71f6ad5e129d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c4896a2b9424b522db72341dea627f4eab387e6c8e0800c849b6a663c1fa6fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6ed66618d0ff24f94162af1b2b6eea01ac921217d9273701c1834154353b8c1`.
