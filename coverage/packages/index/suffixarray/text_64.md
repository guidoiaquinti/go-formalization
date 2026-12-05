# Independent review of `index/suffixarray.text_64`

**Verdict: FAITHFUL**

## Independent proof revalidation

The proof checks the sorted permutation of decoded 64-bit offsets. Reversing the returned order failed the universal theorem.

Pinned Go 1.27.0 darwin/arm64 and compiled Lean agreed. 3,827 fixed and 60,000 seeded rows at 17, 2718 and 65537. The fixed domain enumerates binary byte texts through length seven. Pinned same-package Go and compiled Lean.

Equal-length byte input and zeroed int64 destination, bounded to 40 bytes. Internal induced sorting stages and invalid parameters are outside scope. The kernel proves a sorted permutation under a word-fit hypothesis. The comparison checks correspondence with Go’s induced sorting in both native storage representations.

## Prior review history

Previous verdict was FAITHFUL.

The literal suffix order includes shortest-first ordering of common-prefix suffixes and unsigned byte ordering across NUL and 255. Reversing the int64 output changes five fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean agreed on 3,827 fixed and 60,000 generated cases using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed for all four registered theorem pairs. The reviewer control passed seven independently derived literal fixtures against pinned native and compiled Lean. The temporary fault build failed as described above and the restored driver passed again.

The tested inputs are valid arrays of at most 40 bytes with both representation branches reached through the native test threshold. The direct sort helpers use equal-length zeroed destinations. The query scope consists of the five selected patterns with nonempty matches, including literal, anchored-prefix and prefixless behavior. Generic regexp execution is outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/index/suffixarray/construct-query/review
```
## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/ConstructQuery.lean) · [Comparison](../../../../difftest/index/suffixarray/construct-query/check.go)

Evidence SHA-256: `70c079e158c6b60eb633fca880a7d8d9a336b4721a215dfaccac56c6f9a6aed4`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd810d7597bc5763dc142e4e5c3ff94bab8c7a97e0a6b4b2efd8f2ffe94ea1d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51f981af0b3a5a841a3cb31cbb1b63ce232b671ddef1a5e6a9e28c8e3c574a38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69ea2519e51c315869c88e6f7c7fc2b58b51421b0f546b6cb08be5cac9eede68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4b742f60f907ff477fc9f86f3a2b289222506152f625604f0b518c8c91c6983`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa9a9220cf7ff0d45323b957173ae7368a8ce671db5d0788dfa9bdcfe94a581a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4981ab290b463f44c3bf3f3c5c621691bbfdb9bf30a0580cf094e3c9ec0816e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1396abbf0ff92af694fe38118c6e2be656998553eb27d2bbad762273d1148cc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33f85a296084114ba9447df0536945b3c58dc932dd4497907ab7c0e16edd20b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1eeaad7ed2ead0417ac49a076565334cff21c5a4ab95052011eb58b6f886080`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a8e72992b4ad5744598b0138440d35e60c543b5d2afaef96f1c637b5966d762`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b175fb6683cbe8e2fdb5725d529c843fcbe558e0a817316c7fcd41f2f2002a70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8a90470906bbf6d67e9b7996ec48ff91ae8977949d4e7ceee3d725513f5db91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21506f098d5debae6022f095e05e5c4ccad630af6aa936e54848427ee9531068`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. For equal-length zeroed destinations, the model defines lexicographic byte suffix order and encodes offsets as 64-bit values. The native overlay calls text_64 directly. A temporary wrapper returning offsets in input order failed four of seven reviewer fixtures. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 3,827 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `1936194b2eab4d43886ff4514e0df35fd7addef84ba8d32d351f59af5ce62421`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
