# Independent review of `go/types.object.Name`

**Verdict: FAITHFUL**

Evidence SHA-256: `07bdddc57883ea008f4260e5a4ebf36c942f385fc053ea1f6eb5e9b7b8ea98d4`

The current Go 1.27.0 darwin/arm64 replay passed 61,080 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [4, 4, 4, 4, 4, 4, 3, 4, 2, 2, 3, 2]. The direct overlay checks the exact fields, preservation after setters, and assertion order for zero object order.

Previous fingerprint `38f5b698ab70a5d45b4bb79d98594f118c9b8407bb25d725dc69f97fe1c25305`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `183e03588be58b1912f975dd6f06b437d1a351cb4760e7879ad1313abf36e4df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1190399501d22b2550e2fbf8acab7fe22aaea485be3e3ce2cb334a360435f0bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `281d61d2931a9a305f8f06005b504bec47891203da210550af336bc6ff33b931`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `366a62e755fa3b8f4dc601bf43ab3b3b08f5778da99312250ef4f789edbc2f6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd9a5bf2fcf4804da010d6008e25c938f340250b56557ebab7d713ecaf8e83e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a4d7622cec7dc6f441c26577f79e942b4f871e56ba9f7b206901df4ce2ef370`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c35cc4a0dd66f4e1015a7f39caaad81eba210b666955207afb03069ef4ea4cdb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9163a4cc257e59db6bfb3f2db93236f9ce29ddbe7edbf3d7735e4631c2dd8360`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22f207463463a4988d6c4d66119641702230c55a6b5b95c8c85fbd3470c5dee7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d504fccc495f92840e9a0c4a92f4642dc908dea28c5a0599f952e754c776b21a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f794df382fa28695ab949d7cd455381bd66a2ee94e0a5b629b4f2246eda3bdb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c40bfef2c2586d88b4589cb0875b05f751fbf8dc44faf5b4f8ac6337168ef13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b68c7c7d81bb58a1eefebdfe2b37b78f930b8b0674e49f619fda64277c3749d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e94d4f46ef070b768c0cb895977643ad6a304f119c89e2567789f2191fea7de7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40841d2a53c0f5b02c447f6e13ba341252b7725e69ff9d49acae76fbbfa771ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d704c3ce49a19c6b0cc3d337716c60d216d3c5c535c4b1df96927b21a08234d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1802909df5ed53462c4efeb029a716f2cbd93a21d999fc571d74daa7f72df81b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce45e0c49c52c4f365635a0ead415725f52fa705abf3d2d86a0cf1cb3d2b63f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57ac2f761ec571f93b710828d9394941c9d0ed5901bebe93685281e43ece1a7e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e049ec82cf37c42e3cbcd765321668c42c5174ad25f6baf7fb0f456f55c5935c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8216e6e0f157f8b3b19dd4d3d3077a1203303325b609c9e4f1e090574a51c93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfa3a0d3c97066cf8864dc604888ce97dcc8ea787f1a7ab7d32bae2ae2712f17`.

The stored bytes are returned exactly, including 0xff and an embedded NUL.

I reviewed Go 1.27.0's pinned `src/go/types/object.go` and replayed `go run ./difftest/go/types/object-fields` on darwin/arm64. The pinned Go and Lean comparison passed 1,080 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/go/types/object-fields/review` checks four fixed Go and Lean rows with literal expected outcomes. The mutant for this declaration fails 4 of them. Lean represents pointer and interface identities as tokens. The evidence covers native word positions and full-width orders, with assertion source locations and concurrent state changes outside scope.
