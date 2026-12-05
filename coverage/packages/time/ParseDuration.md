# Independent review of `time.ParseDuration`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/DurationParse.lean) · [Comparison](../../../difftest/time/duration-parse/check.go)

Evidence SHA-256: `04bfc4aa53e61fa01b9ab9308ede0793c58bc769e4c00169973f10590fa420f6`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71a4cd25dbe767b27edc95a3de7317b2283f1a5546bc651ab38c484c822bca41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `281afb84fa25322e3719f4f9142b4d1bede6ad5369f2e72034b27decb20164ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f6524bb29cb93cf397664c5f213e06069cf4262556505270b0037884e951c15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aea98d4542c6218e54e6595c7ed654e1f34a8137eb0370a58b99b712f7919c63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f524bf8722187d183107617d26896db714e34b0ff02fd75a9fbda2979a064934`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba0b8958470998fdb58021bfc1b88ebb866a64fb3bc7b1725a5bd087843e2011`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bd8fac85c20c664b419967d0124d6fab5c63d810d49a1d4d9989db0b264bbd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cd06488c18e883569bc1bd4fcd05aeb667c6c589207e502d1eb2360ddd90e6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `decd176d5b79dfa2fc42d4859f76516093906c53e7fd3aba24c342872b185525`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c85a50773ac0b025687e8163c3dcbb54d96f90533f3eef708840c7f966061b14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ce3ef40f2d77f36950dc420ff402b49cf9551d922d80977e9761167839f6cfc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4edad40e7a3c2da64763399eb258bfc98a6030f458879ace06a3ee05872ba9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53d0019302f7a867c1a640e80828effb7b2407743649632ddd48d4913553c490`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08c7aefe24d1a79bb94d4494888c63d13ddbfd27c5171a5bf02f3bf9b8c4bdae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c753e3be992c19f0ab86075408c0b0d431754f452f1758b3191c1901005d49f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e7fd2334aefa5ef044836e397090a39abee9ba3f549812495222447eef75e85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2ddfb47bb4d2fbc35efaa10f59795f7f02ca6cc3c546d17556141e90d05cc3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2470e608179878c20736400766382bdaf240efe9fa71ad56c95fa2efa8fb4019`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `305f669f4f59c72504fde5769ff6a2af9a7158a8dfeeb990a7e7303d3d12a603`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9e4d5f67a2c6f41c7ee12a7f0b9aac9b0b2ed1e046d83d2a1edbdd1a558b3d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `adbf3ad24d1c837a4340efdfddad7e4fe1888d66ef40dd7b47d6383207ea06a4`.

Parses signed sums of decimal time quantities, applying pinned binary64 scaling and returning exact diagnostic bytes. The pinned source accumulates integral and fractional duration components, with binary64 fractional conversion and signed range checks. Diagnostics preserve raw custom messages and escape input bytes, including valid UTF-8 and malformed bytes, using lowercase hexadecimal. DEL remains literal.

Pinned Go 1.27.0 and compiled Lean agree on 310 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Four independent literal fixtures exercise fractional hours and microseconds, the signed minimum, a malformed unit, the replacement rune and DEL. The reviewer checks reject a changed result for each declaration. The formatting claim covers nonnil error receivers. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/duration-parse/review
```

Previous evidence digest: `8b4041ae3c0d0d69d92659ece29ad6b7df013bf878dc1483d251f87d61ed7bcd`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model handles a leading sign and bare zero, accumulates decimal segments and exact units with pinned float scaling, and emits original-input diagnostics. The fixed control distinguishes signed minimum, malformed units and a compound fractional duration. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 310 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `0ad4e117a3cdd52a09dc679b98685599b0a0aa452568a305b40ebc9b7083fc7c`.
