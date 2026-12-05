# Independent review of `slices.choosePivotOrdered`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/ChoosePivot.lean) · [Comparison](../../../difftest/slices/choose-pivot/check.go)

Evidence SHA-256: `57ac918c54846f7cabe2d87e6d906518abf2449f81dac055bc6f11124ea342a5`

## Independent review, 2026-11-28

The pinned source computes quarter-based candidates, chooses the median or ninther at the two length thresholds, and uses the total swaps for the hint. The control rejects using an ordinary midpoint and reading a decreasing hint from three swaps. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `2b267c0a11a895ff5dc8ad47d40a7e632bebe8e1e76b609605b3cb22e646ddfd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a8e090680d285f8ff3d27d66a81ee7009081cb8aa47a6541c250ccbd501efdc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50a8add1d5042223012805df3c5b63d09527e544e2cb2b6b0eb57d7433e7552d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41709cd6f9bd0bda5cb77a808ab251781dc628eb1045a103fde2387f1715590b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90cd71ecfbc90eafcd7c9bf2ebd5a3c716a74c3f2dc6840f8d138eaf4ced409d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e96c2013f6a83ac989cbe68d2ca03b02e23b37d95706db394d1f35508f4bfad9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e4121ef04901de5fbd9506c60c3307c41d74e50dbcc518d2ef11ab81f22d729`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9dd0d858cc4d379858ffa8de01007efeefbd3637c93dc233d61cf9bbd6f4ef02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a6b0b1e7816bd0e66dd1aa7fa1db316f585b2b5d3b8d37e5f7f2ca9926b45f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d28772e4b67e97fafbb44997e4d7a131f110fd14caf9cdf1118cd856157d833`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a47da44bfdbc7d7cc9ae9b4860ad69ce102a2370de825d5d56963422f9f9df7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d4765ecb64e22301dbd67749147b420358987dd96470b8e7c0cadc3c3b4e672`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b61c4e1c8e6083044df6821c5b494acea3f3cc9657f97ec2f1b480de0e184a1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24a95ef1f9d02184c742d0fc9caead24959c3e4f9af56ad349e5d7b72bab3785`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00d8159b7131be8d50659a3279052af01ef118588f042de6c9f2e1c762db0ae5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b8a20cfce69b7b4aa8e8befd861c17673125e1796de4dc13907a7bba20ae7f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0162c65cdec2b9011de3d9c24ffa98540051056ae5d34895f024c8be2b05ef71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7410163db95c61821e960ec0821e965ce363ff60fef3ee638add03aca4e8d08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68c9b685bc38ea97f601045ac2bf7327a41c2cfb11c495ba8bca4b53e8a7afee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9dc5fe7de112e34e25b4f064a37c3de14f1ad704fd7989d183cebdfc56f2af1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b7338118907c52e97e17969ac57adfafc25b29fcbd635e5e26df723763cba72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `012a935932ae61cfc37bfdc87e5010b5759b1c4596dbcbdf29bb61ce126f5289`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bcd992e9d04bb3b9aa06bbc554c0e8b145134763690c8bb60de8d8182dda960`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc136145027b26dc537c3b87cbd1657f2403575c2e4e80dc60fe5e073fc20768`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe5af5dafe240786947d29d46249c65d7133748be6194fa96e957a8766c09fb3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c668877ed132105ea37e7bd0b8b14deefa136ef00a45321f433aed400a9e6968`.

I checked evidence commit `29d1fe4` against the private Go 1.27.0 helper. The model computes each quarter index from the same truncated quarter length, skips comparisons below length eight, and uses three adjacent medians before the final median at length fifty or more. The shared counter records all exchanges. Zero exchanges produce the increasing hint, twelve produce decreasing, and other counts produce unknown. The comparator case hands each nested median the accumulated invocation count and preserves exactly the completed callback trace when a call panics. The backing remains intact.

My `go run ./difftest/slices/choose-pivot` replay passed 22,464 boundaries and 20,000 cases per seed 17, 2718 and 65537 against pinned native Go and compiled Lean on darwin/arm64. Seven independent literal fixtures also passed both with `go run ./difftest/slices/choose-pivot/review`. For range [3,10), an ordinary midpoint returns 6 where the pinned quarter-based position is 5. Delaying the ninther past length fifty starts with pair (25,13) where the real first pair is (13,12). A descending length-49 witness exchanges three pairs and reports unknown, whereas length 50 reports decreasing after twelve exchanges. The control also checks no callback below eight, the three-call threshold at eight, all twelve successful calls at fifty, and a typed panic in the second neighborhood. [Independent control](../../../difftest/slices/choose-pivot/review/main.go)

The native observations cover valid ranges on int64 backing and scripted non-mutating callbacks. Invalid bounds, arbitrary callback mutation and concurrent access are outside the registered scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
