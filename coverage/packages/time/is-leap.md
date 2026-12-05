# Independent review of `time.isLeap`

**Verdict: FAITHFUL**

Reviewed author commit `7732011` against Go 1.27.0 `src/time/time.go`. The pinned masks after the divisibility-by-25 test give the Gregorian rule on signed years. The fixtures include negative and positive centuries. Using divisibility by four alone failed one row.

Pinned Go and Lean matched 15,552 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Six independent literal fixtures passed. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/date-components/review` after building `godiff-time-date-components`.

The month helpers use civil months one through twelve, and normalization uses a positive base. Native replay used signed 64-bit machine fields. The direct date helper models the uint64 day word and its modular arithmetic.

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/DateComponents.lean) · [Comparison](../../../difftest/time/date-components/check.go)

Evidence SHA-256: `24ae39401037ec7823874f551c9cd67c9223f3f5b0d7fde2d23c64ad68569710`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6624184db48c85b03a30312cde2980be2795c8d6fd8051a34e48701304236812`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f34fc8dd220a85a9181f958674121a91e6fd42e06c7fc6657491a92c1a28e171`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9255c23ffff0c992d3cef517c051ed4dda0140c0bdf28284585ecc3004cb04a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7d25cccab6c83c6a458694e50fd1c535bb7cd77139e36bd2f26d899062ecef9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39e6f8c8fbb6af9ca485dc90956a1499a485c0729755523224d3b73db5ff6f95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87cc724b55e997cd5c0a1343aee54dc683f2daaa233e61defe0db72a432a5a01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `abb6c7ed5f0f2d572eec4df4b463525a64ac894559cc1e238253c784d420fcce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e349de8cbcc61019b1cbe7173b9a35a746a8c5a8cb6f47ecbdbe95915eef773`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c503369ddf55f800913749cebdcbababb9cebaea9a4aa2eb23cbd53cd79089db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `192e1408372ab84acf9b81f2df0a4dd7754a560e6face87efe54c8d013efb075`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fef00365163926f54200192f5b747894d18746ac2e46ec319e0fa769c96eca5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f26ccb20365afbeb2bf6bed5cf619039ff99492713f2af5f2cc61d52d822618e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c507eec995023918049dbff7106cdbf30c846aaf1e655e7459d8caefc70761db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bafd2617befab8b63a5e50fdb6752af34ba51699e9c85de09020feb33c6c8d1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e63077a5c3381b11d1fefb20efe3fe49b9c3c636d9b912b184ce1182c8d92f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5c29b9bdaab02c237d65317cfcf0c2d0f977a0e56e950823e4509f0114c0f42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3566532f1b73acf3f4dc34ab006108c89d20430b740442e0d39b1455ad2877af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e9e7d7c7b795e63197da69fa815cd783c843c84cde3a16a163b593db2e80e99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d23ec0580d2862424ae4f8a506359854aba0ce14caf71918cf75877ca5155cbb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28b08187e9a14ea566ce4f5b5573f07c0bcd595bf99050dfdacb459becb6a2f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `166af92cd58b03413f88cdc2695c5c2acab36f4ee00dea846a1007d4bdb3c87f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f44b394dee2146710bf73d56be82f23ab7a5bfd5eaab99fa8b0dceb8b996ebdb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `465e0ad86acbd766460b297fd1bb5a29563bb9b477feb14274ae9979e9c86488`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e7f40b545afe58a1da854cb509b6037c15a98918c919c3930da419aff381584`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model expresses the same divisibility predicate as the optimized Gregorian bit mask. The controls include negative years and distinguish a century divisible by four from a valid leap century. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 15,552 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `5c7fc563f2c6b64d306a6ee179d08b69fffa8d36ce05703843a8965fea282ce7`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
