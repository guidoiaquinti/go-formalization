# Independent review of `cmd/compile/internal/types.Type.NumElem`

**Verdict: FAITHFUL**

The accessor returns the stored nonnegative signed 64-bit bound exactly. The control covers zero and MaxInt64 and rejects replacing the bound with zero.

Pinned Go 1.27.0 and compiled Lean 4.35.0 matched the oracle on 60,600 cases with seeds 17, 2718 and 65537 on darwin/arm64. Thirteen independent fixed fixtures reject twelve mutants. The control also compares 60,000 full-width nonnegative array bounds at seeds 59, 149 and 307. The scoped Lean kernel axiom audit passed. The review covers ordinary initialized type metadata and the valid kinds for each accessor.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/types/composite-access/review
```

Evidence SHA-256: `34b17c79e0884fc5cb9967046e223bb0e07e14cc493ca6ba0041747d657c48ae`

The current Go 1.27.0 darwin/arm64 replay passed 60,600 Go and Lean rows at seeds 17, 2718 and 65537. Thirteen fixed controls passed and rejected mutations with counts [1, 1, 2, 3, 1, 1, 1, 1, 1, 1, 1, 2], and 60,000 additional full-width array bounds matched in the reviewer run. The exact element pointer and channel direction remain part of the comparison.

Previous fingerprint `c2537f6f12c7a87490329c2685e7a9c042cbb433f069d7f1a06a31c5c4283ca3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e2e567aa8f8a7269f996f34a2c5f6610ef903f5650e348f73ca276880c6e817`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0527a88d2445de5e7ee705fae993b9dcddd4e214409f48589638bde237a38fcc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c67eba1e28b64cc5d080fe05b92ddc55b546c1e8d799c99aecd014ad40381cf3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81a99f8893a961d41bc9c3c8c43d970efc66923401169ede9b928403f884b808`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83b9240f2c6ddd1b56b33bd7ef5f3df141e837b3dc776c0d4d76327f2764d68d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee859369f623b00bc53a0728ae4d4e61dcfb5fcc26364b3de9361cdbc3842d8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20211baf2878f6a6333d6c1a3d716f3f137becaf64b3da1c336c79a1dbaa3d7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2aeb10f76ca2d46a05e5051b36400ddce6c018664d9e4151dcee52e951303fb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cbb89b5a1bb75ff9aefded6f4f1fecbba093f8161bec9e481ba44f03726a4fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08bd5d3176a6e0e91fbb1adc00e4a31e86f55804c4917637edefcc6e79a81f02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3169df48682861a1ca2723cf71a808cbc77898891196d11b506709df2a23501e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0dbe2cffcea8eb5be43b96c2c17d73f197fb6afe4571ee44ace1293da32c1527`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d476e7d326160e2dbd9529c7616c536168297ee36b18a938e3fab7654c2a632`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ad271ba1e81258586a4819d065812c2818e55ea4e8960912bece548cc6be8f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4eac5e72105dfb8d8df7bec26088d4875718c480fe03452978f14b842e8575be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5d7b7f0f5af7025fc47d8e6c1f55e3d2d449866def55fbd7a7219c81d66cae0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6776186a05edda4d5924ceb72b065950c9fa00709b79d0b6730b83498dd5af1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f40c648f0c42d3d69b5d0714f96188821905d71664d8e9522b213893d61ed68f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5545a70390801f580fc9c4759c69202b74c26ed33e00fb93f96d3b85786786f`.
