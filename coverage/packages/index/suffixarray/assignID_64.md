# Independent review of `index/suffixarray.assignID_64`

**Verdict: FAITHFUL**

For the alternating eight-byte text, the tail starts 5, 3, 1 retain their order, the terminal substring receives ID 1, and the two equal nonterminal substrings share ID 2. Distinct equal-length substrings retain different IDs, including an explicit comparison beyond the compact byte representation. Only the half-index slots change; the unused cells, tail starts and two spare backing entries are retained.

Pinned Go 1.27.0 on darwin/arm64, the uncompressed grouping oracle and compiled Lean agreed on 9,841 fixed ternary texts through length eight and 60,000 generated cases using seeds 17, 2718 and 65537. All four registered theorem pairs passed the scoped kernel audit. Seven independently derived literal fixtures passed against pinned Go and compiled Lean. Always giving a new ID changed two fixtures. Grouping on length or encoding alone changed 2 fixtures. The restored executable passed again.

Scope is valid prepared LMS state for ordinary texts up to 44 bytes and corresponding monotone integer encodings. Fixtures compare full work and spare slots in all four representations. Other construction stages and malformed intermediate layouts are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/index/suffixarray/assign-id/review
```
## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/AssignID.lean) · [Comparison](../../../../difftest/index/suffixarray/assign-id/check.go)

Evidence SHA-256: `1e6fe2d223f55a26a6bc09e5eed22e3edb2140d907eb508f53575eabc7afdfbe`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2bb6e62aef34f22b2baecd506e36b5c68fdc22249faca580f9381f7384f4e26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41a5cfec355f246bb1a8f14938633587307547ddca79c8f893356ee093917e14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8aab91b8bacf098437082dadb2919c2fcdd84a2a2943da20705b1674ca92d24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c46e22b921eaf03033175eb20016c650aa09665de25c387ca31bbe3a7f5b6f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `980a48345851a0a20b7524724281ea6e2966f8f7e2410c2a10839582dff1f1c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ad4e1410a88ea175ab319dbe52750fa899cd5d6a8bb411c09f67ab9ac6a39ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96bdc319b1438213e0352c59732acadf3162ef35b644fe8478e2fceef4c3cb34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `322b030098863fcd2ead30c3d46fac25f28b5cfb5cc1b4199a40bc5b508e6910`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe0d1522974de9e578fe2a632a08f37edd98c73f402a41869467ca9b7b4e4068`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3311b78e1c5bc94df5f9405946f4de345f7d52d469ff56fa2af0d37a714c7fe0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b12446840d188416ed6ce8720bb3e4271094ab5f5beb0b5fb812b8607974cb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e9ae932694594f1560955c1b5f7145c56062dd33a14bd5e42d62cf03cf15f14`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model walks the sorted LMS starts, reusing a one-based ID when length and content agree, and updates only the corresponding 64-bit half-index slots. A temporary wrapper assigning a fresh ID at every start failed two of seven independent cases. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 9,841 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `cfbfc506eaef4234e07172adda1d198e6b09bf6eac7ac796a583a07bdd534a67`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
