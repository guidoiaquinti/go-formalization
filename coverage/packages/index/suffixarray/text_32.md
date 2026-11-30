# Independent review of `index/suffixarray.text_32`

**Verdict: FAITHFUL**

The literal suffix order includes shortest-first ordering of common-prefix suffixes and unsigned byte ordering across NUL and 255. Reversing the int32 output changes five fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean agreed on 3,827 fixed and 60,000 generated cases using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed for all four registered theorem pairs. The reviewer control passed seven independently derived literal fixtures against pinned native and compiled Lean. The temporary fault build failed as described above and the restored driver passed again.

The tested inputs are valid arrays of at most 40 bytes with both representation branches reached through the native test threshold. The direct sort helpers use equal-length zeroed destinations. The query scope consists of the five selected patterns with nonempty matches, including literal, anchored-prefix and prefixless behavior. Generic regexp execution is outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/index/suffixarray/construct-query/review
```
Evidence SHA-256: `3ae87e441378fb2273827c1901905caec3cdee4655714b8e7a8fdd4ec78891fc`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a60b6ed7de6f39b4965ad61d26f2c9316d46826338baeb6d8b7c7017437a875`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05be2115bfc35fa9c26e6e83bed44613503177ebe7aae94212b6ce9e2a39ee21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4dcaa8eafcabd89802af40d661edef4ebf24b663a357494c25b0cdea29e4b58e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd2cfed1c1b0747ae6d13e3f0eef1f1a721471f020e31252e4d620fe773904b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `409035396ce5d390393f68518b5b3bb274b876f9a20ad824ada3a27d8248f2f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e83d0b762b7f333a872068782b36c44e36a49a707bfb1769cf1bfe70e2baaff1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ccedd02b454b25ee2d399d201af394496bb4c542d91cd494af1ae3623c35798`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95702b6cec3ec96b9fd2e405e6e0bbb37e7e4245f63a23603a68a9b341bce511`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c57dc18296eb5f67a5b52e1b29e2d6487891d3dc0ab43bb5388df3508d4c0d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12dd44a0eab5c46a5be2041bd9ab8606fa6b34718c16f09cbe50c2047434b0ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d0a3202a147722b3ffbc65e194ab89c2795071bbfe41fe128875da7908633bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a332f2120c798eb9f19386a9d50f8c457e4e496419ed65c5c23d5bd96a120b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `840515bb0f8ff70c3eb24109a7c639d17cd9915b0c545ca3b23053885ead5f78`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. For equal-length zeroed destinations, the model defines lexicographic byte suffix order and encodes offsets as 32-bit values. The native overlay calls text_32 directly. A temporary wrapper returning offsets in input order failed four of seven reviewer fixtures. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 3,827 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `9ec791aded22bc6139d6fa6f421837476f4b3aa17eb65c417f81258e26360a87`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
