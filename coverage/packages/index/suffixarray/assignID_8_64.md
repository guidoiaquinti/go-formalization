# Independent review of `index/suffixarray.assignID_8_64`

**Verdict: FAITHFUL**

For the alternating eight-byte text, the tail starts 5, 3, 1 retain their order, the terminal substring receives ID 1, and the two equal nonterminal substrings share ID 2. Distinct equal-length substrings retain different IDs, including an explicit comparison beyond the compact byte representation. Only the half-index slots change; the unused cells, tail starts and two spare backing entries are retained.

Pinned Go 1.27.0 on darwin/arm64, the uncompressed grouping oracle and compiled Lean agreed on 9,841 fixed ternary texts through length eight and 60,000 generated cases using seeds 17, 2718 and 65537. All four registered theorem pairs passed the scoped kernel audit. Seven independently derived literal fixtures passed against pinned Go and compiled Lean. Always giving a new ID changed two fixtures. Grouping on length or encoding alone changed 1 fixture. The restored executable passed again.

Scope is valid prepared LMS state for ordinary texts up to 44 bytes and corresponding monotone integer encodings. Fixtures compare full work and spare slots in all four representations. Other construction stages and malformed intermediate layouts are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/index/suffixarray/assign-id/review
```
## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/AssignID.lean) · [Comparison](../../../../difftest/index/suffixarray/assign-id/check.go)

Evidence SHA-256: `dbabaa9442bc7f84a8c6ead404af85b56e91f2a53e46108333a13de0c4f550e7`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5b7ff2ba814ab9d99f15006c3cca24cbd2133429a9c7764a68df3ff1600160c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df3404f47fb2e30660c1bef0f6c90476fe03c53ecbbdef00cfb9fdc5edf948e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0ce001eee93610156666cec35886abac027b5a8911a4393ee30deceff09782f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac76c6721bdf4f9eab0609a57c012078f6fe6db44a151428d4c269841526d9bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e9ff4485909ee971d40f3c3bd17e0e8539e39037153fcede5a113ce22dc41db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1aa7d3490a60d04a2c9d05552bc666687843cbc451ae8158efa0ff2dadc7e8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `163bd63b90a5855e522a810cf9be24717b6e7689296a7e0cae528af8c834773f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1077f4817ad89b67372ec267cbdcfa1f4f8b13ddf518474cf3f6ca4e18fd1b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42e12cb0a7ea7d31d64f7396f9d71a8318cc1c8ca93fcdb8cdddc7c5660b6c27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f02f3e7d6c3f18fb940e9e1c3656489419695d177f4d6560f51fcf9972ff915`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3045f24b109d6c02d7b6b4e210198d4c2bf0565959651b7289363ebfab5373e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b40c3ba4baf2bab06057db8f7fd4524aa7a8cd6b25af834cda3cc9a6d9acdf41`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model walks the sorted LMS starts, reusing a one-based ID when length and content agree, and updates only the corresponding 64-bit half-index slots. A temporary wrapper assigning a fresh ID at every start failed two of seven independent cases. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 9,841 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `c3ff1ffaffe4b535de0ee3f1754bd0530df871fc7ced808393ffeae4b89cf452`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
