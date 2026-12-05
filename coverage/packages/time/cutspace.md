# Independent review of `time.cutspace`

**Verdict: FAITHFUL**

Reviewed author tip `211ea0b` against Go 1.27.0 `src/time/format.go`. Drops the leading ASCII spaces, stopping before tab or any other byte.

Pinned Go and Lean matched 32,256 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Seven independent literal cases passed. The control detected consuming tabs with spaces in 1 cases. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/parse-components/review` after building `godiff-time-parse-components`.

Scope covers raw string and slice values for generic helpers and the native signed word for conversion. Native checks exact sentinels and result bytes, with panic payload and slice backing outside scope.

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ParseComponents.lean) · [Comparison](../../../difftest/time/parse-components/check.go)

Evidence SHA-256: `fff8f0acdd86e3e79ae90a59fd3041812c08045d0862e1a3a0dd1ab1a272f043`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `456a5fe817465ac81065331451d0d960b535842df9bbde089195982e439bdbb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94b44300240c25de6be5e121e91e06734d3dd4c964ff04c5a69f72bbec49a0d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76b3e884741afc535808bf037c00be013148f86b413bd677d8cc894e4ffe4a9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a34e719c790d1f58eeb8c7987e5d7e0bef7ac3bd70d3adbcc904fd0b24296e8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `570febd0aea51761f98868286273ff541517914dcd802b89ed34cf66038f51cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84b6de55160b8a150e9539fc3fb494327cf39b2f91189f5a3f8361399946bbc3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa45d4e984c0a79b124b38bbd342fa539a14ea859a355f4108b264791a9f9da3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55369314ebad26ab40b457f741509a3911ac7d0f51ce776c905653d40513d78e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d586f1f54e5746f71db3dda325b60e6f6dfb28da0763eee004b809a7921e761d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6836c8c1e4efd2c4e9493e20dfb24060fec3b4cca26735c2b619e72168c0b78b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf6374ec49f0ce250e4c0689d082ce009aa36af927c8fef37ef90c8e4db7c20e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a947f34aa46687cc07e2253c194a916bbb30bcb06851c703593d5887089e40b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a1335fffb598853c79c7508addcb8ab45daeb6a200d96462d5253025426c37b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c897531677f2cb618c0852d15c3bdf845bb23a7a8782a8bec59e2faf50e23d46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34bd3a3ecbfea23b8b0b8b9156431faa10fb9d5756e7067fb4c034287d4f76ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41b6c279953ab5408289e0370f59fea0f09294e4d2f4f02d78e3148450212665`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f0baf0bf09e51ab8bb92badcf194be15177fb3ba0c304d6a3237364d45825a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14e13618d6587ec657d0aee9358f348d65c6c7cf9d435cecec66f07dd5394eea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02b79a5a63f68a51d410fc1d85497feaec13e55f021473e7f116d3c8733de084`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08b253f40f98b5c9d60192956b104a75090d2fc14b92755f4ea8d9389d19cc38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ccd4c94184f4cc5dd5a8a9a1eea1b28304b726322f88ad5b1e59d95e3f28d91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `621bf4d9efaec927bbb14c9ff5f49f9a79fcf9b24f6a95fbb97eb85e1273e7f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e61b87bb804a881ce9964e49908fe905dd5416d0e8ec100d79449f9fe092d76`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The helper removes only leading ASCII spaces. The control rejects trimming an adjacent tab. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 32,256 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `1a5ec847eb0b183b826db4178cbb064ca622830e46291ff090595d76d9ef55ab`.
