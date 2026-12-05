# Independent review of `index/suffixarray.assignID_32`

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

Evidence SHA-256: `caa14ec240c8eb6f84cbf6fd08a5d9c02b61198d11007d3da116f8251d9b99c8`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c286c73e4174e9c0a9c8a380418e73cd66a8c145210705c9da56e07aad37566`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f7d093be4586e0a8ec4d14dc447ae918694a3ca378c75b54fa8eabea4270cd4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b8b6e4062aa07a5209c4a63e51d11ad0a93010c1dcff75a1e6e9160341dcd59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b26a1866aa886aa4b23630fc088858ea4684c7c3c681ace42acf09658df0af91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91cea7e55cd66479f23595f8fd6c6148858da08cf4cf4bc4476613f823e97b65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `831d19746fe9c18b57915b7733e3c2f785f62d2717bbd9dfea78142e230715d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a1a0d3e5cfa5f532852f4b07e53c8fe8e63beb1d2f79d67d63ab74d72754d1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa4ca6dcf919ae19d340bd2ba20edaf27bb53d8e330ecf88dc16922c2d75e76a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4da1987c428a567428c13b80040acf481837095f1373c7b5e876c0e2684a0478`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `955c6af658e75d551a97fe7fe4367d0c5a11dccefeb0025f2e3aa81843d7a176`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbddc77ee9f29bd1ba97e10af504649d4a6b8c7504c6776f610436becfda0d16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `973c5f8fdac54866f96aa75133ee8f00fb7820d7ed92f91b4b233308016cf277`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model walks the sorted LMS starts, reusing a one-based ID when length and content agree, and updates only the corresponding 32-bit half-index slots. A temporary wrapper assigning a fresh ID at every start failed two of seven independent cases. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 9,841 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `75cfbdea69fe7fd3bfcd4db7aa7a252a98f5217d0550f2682bb3efa28fc9c63f`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
