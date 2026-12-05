# Independent review of `index/suffixarray.New`

**Verdict: FAITHFUL**

## Independent proof revalidation

The proof checks the retained input view, the active and inactive representation at either side of the threshold, and the sorted permutation. Replacing the inclusive threshold with a strict one failed both branch theorems.

Pinned Go 1.27.0 darwin/arm64 and compiled Lean agreed. 3,827 fixed and 60,000 seeded rows at 17, 2718 and 65537. The fixed domain enumerates binary byte texts through length seven. Pinned same-package Go and compiled Lean.

Ordinary valid inputs of at most 40 bytes. Both native representation branches exercised through the package test threshold seam. Native compares data nilness, capacity and nonempty backing identity. The kernel proves a sorted permutation under a word-fit hypothesis. The comparison checks correspondence with Go’s induced sorting in both native storage representations.

## Prior review history

Previous verdict was FAITHFUL.

The pinned native check confirms retained input bytes, nilness, capacity and backing identity. Threshold equality chooses int32, and the next larger length chooses int64. Always reporting the int32 representation changes three fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean agreed on 3,827 fixed and 60,000 generated cases using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed for all four registered theorem pairs. The reviewer control passed seven independently derived literal fixtures against pinned native and compiled Lean. The temporary fault build failed as described above and the restored driver passed again.

The tested inputs are valid arrays of at most 40 bytes with both representation branches reached through the native test threshold. The direct sort helpers use equal-length zeroed destinations. The query scope consists of the five selected patterns with nonempty matches, including literal, anchored-prefix and prefixless behavior. Generic regexp execution is outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/index/suffixarray/construct-query/review
```
## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/ConstructQuery.lean) · [Comparison](../../../../difftest/index/suffixarray/construct-query/check.go)

Evidence SHA-256: `01b8782326134ccf9029c2abaad1c5a7c371401c304c8884c569e416a220364e`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b9f632a4cc75aab3cf7568340b60701bda970a07cfad34440f43b5b4c92f713`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fae3988655a96cb2695c582937fad65ebede099a713c2d6d3c6cd32046e2f6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba3bd471a551f335a84ccf67b81b71ed5e2686f2cc860394ca368c5b69f3a1b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86634e0f143824377c9ddfd9c65be4738af66e7803e14077fddc6ea87fc2a1a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d383388929a813d9ca49c343dd9ffe04e6c5000d032bc958301782e79d5f015`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21f44d7d3952ae58abd5ddca8175a7fbb405b5380191aeb01bfd4f2ad1b07ad7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e2fc7efd05371b676d32988adc0d4e96a06dc24aca8084c6a95f6461f4b98b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45776c36c0ecf3e84c7b2cb1e9daa4b6726d80956baad1b7ab319f84e022ac7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `deeb2f838a0f0558e68d6a18e939e2495bb37413c11b921c2282d4541dc522f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b9e89aef3fb881c506899e860ad1ecdff95b97d81dcf01037e374f268eadb08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `217c0fccff87ce92e189585007db49687ff86e37902bb7b30bf27b8043856d6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25b44ef4c820dddf9b08ec3abc905c61ae3483aa868e381bed2084f87c26b930`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35739cab192a8f8b72da440842bb5d0a43f20e0a3b0fc110cd9c3da5bded2dba`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model preserves the data view and chooses the 32-bit representation at threshold equality. The native overlay adjusts maxData32 to reach both branches and checks nilness, spare capacity and nonempty backing identity. A temporary wrapper simulating a strict threshold failed four of seven literal reviewer fixtures. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 3,827 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `789e1530e2a5a604b72ea58ef23204c870cbee3d355f21bff97ec2cccf646cac`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
