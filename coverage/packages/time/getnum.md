# Independent review of `time.getnum`

**Verdict: FAITHFUL**

Reviewed author tip `211ea0b` against Go 1.27.0 `src/time/format.go`. In variable mode consumes one or two digits. In fixed mode a short prefix fails with the original suffix and exact native sentinel.

Pinned Go and Lean matched 32,256 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Seven independent literal cases passed. The control detected accepting one digit in fixed mode in 1 cases. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/parse-components/review` after building `godiff-time-parse-components`.

Scope covers raw string and slice values for generic helpers and the native signed word for conversion. Native checks exact sentinels and result bytes, with panic payload and slice backing outside scope.

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ParseComponents.lean) · [Comparison](../../../difftest/time/parse-components/check.go)

Evidence SHA-256: `46beedc80ed1a02e4d747a5394f777aedddaf286eae6aa7dbfac3926819cbc51`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `967663fe2e322fc9fd82c327a02673a6189e23f640ff10a6d77003a157aea297`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `368a324f3c40060531bbea954247ee9e6c0362a5d9ef366dd685ffee589dcb99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2982ac32cda38c054372a2a7271c48af0e492f73f596ec7b36b00a66265b6f1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b1ea0a1eb778a411b8d760aa3eca5f930b28de82ae432644140b49fabae7143`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16becffc5db6d0019449a9c1a72392cfb4a8d9197960e9df24d43ad2b6d353d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `625e2adcba92a615e831f36e8d689ea5804e9a08e13ebb3274d230d6f3f8f79c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9b3e0cb6549a701d446a1c87579f54aa066c5ff8d00f89824a223f8616fb135`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50b96d4eb77f94ba2a11481a1ac676cabb93aaaa3496d762357374986b590655`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5b2de116faafa5a8595c1890475fbee3ae7bedeb3cb588ae2893c7f67b5dcd1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0df7e846ac478a70ac61c1b20040042b0e2833fcc8e9e681373f6f12ec9cf02c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5904e18f2aee5fd3040454d73b8c652e340d7457a61a64f0e5120960aae3537e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c5a687e8c27a8d86ead28c9a6927a9b518368fc9e56d08ef6b87919d2c49c75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5a9f17e2198234078f56a3f9a5cb9038a89a336708f2a7e25c9d9e1d1cd02c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `637aec1ad45b11550566ad9c694056a5a667292963f6d6fa9d747bcca96d8d6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c26f7c7cfd5e301c36bba12512a6ae3199671268c37104b9160f14bb28b71f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96327fbf43b2aef45198aee93d330f31008d13bc89c4d0f00cd561464790bdcc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88b157deddf6b249b483eb8943010d4c16c45f11e227a0814b8c20e266dd44db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `741e9e312ebee5bb4eed27343bb1d32e233c2cec9c736743462c224dc384769e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06f8b3afeef1d5a12db0759d6762f2ae61252cd21d76a23246709c054023ff26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3a6362e26eac069e49e73feb728b36395556cb06a531ba12b792fb598e6402e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bb6e91103ed872e0783c67d76b21cf73b5a0052872dec561a5a37237fd95dc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f2882726daa4f7018b4f907466289da571a2154adfdb8426bc395eebb0d7a1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28ed48c0ee7cd902569de725fa8ad7d7d38c5df78aa080f3b70c9b48e17ed07a`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The fixed mode requires two ASCII digits. The control rejects consuming the first byte on a failed fixed-width parse. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 32,256 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `5c303fd8f2bd8da62c607246ac8837c0a86220330b6c3b7d5b2a52f8eed29624`.
