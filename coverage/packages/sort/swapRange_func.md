# Independent review of `sort.swapRange_func`

**Verdict: FAITHFUL**

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/RangeMoves.lean) · [Comparison](../../../difftest/sort/range-moves/check.go)

Evidence SHA-256: `5a6bcdbe47c203dd0f78e0f361ffc062ffc929cc36364ea19edddbdd9ea9ba81`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0e892eaf672a2cba3f8c174152ed30fa64bc2e12a904dbd09599c7567572eec9`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `63e366c6ea3b79d7b6a8cf75ab360763e92eefcf58ccf7c3cce52575008517f6`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `332c9c4dfda69b7f38e1b1d6bbaa06791e2c7ca6a8a31d2527e973fb924f0413`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2c0d9fcc21faae597e394aafa5b4f19b3edf13393ffd9ccf143ff5242b1d4260`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `379265a81f24ea2e546da8a431d8ea70c07220670b8873f9f9df8b2869a66fcd`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9361e30536bbdde37f694a2acccb5b65409971af17a4c2bda326d2aea5db4614`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `b2c6b5f50a1bdaab6cf8d21bc148ec85c2ae1d1ae0e72991185e4808a1c0a5fa`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `c0a05ae6f7d83430c0d0092e15de4ea5b42d472f4ba0e0648085f8ac158ce926`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `606a169880efa9e7a781fcf01d57a3093501d35b176427c9d03f70265e6af210`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `1663b523d5dfe52212de5cd1dddfb0530f8a5aab21b9182800ff731363cffd57`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `a3b4fa54e190ca9fd954a581c39a9c88b7f7ddaabaa7961ec5b2684fa83af979`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `c643af2216e641ac83faf058d068042c80867a487a2a0fd03c768fed1f8297ee`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `8dcb1170dff03407c96a5976af22c15654f6087f20a89729923284a44583a524`.

The source swaps equal offsets in order. Lean preserves sequential overlap effects rather than treating the operation as a simultaneous exchange.

Pinned Go 1.27.0 and Lean matched on 3,185 fixed inputs and 60,000 sampled inputs across seeds 17, 2718 and 65537 on darwin/arm64. Six mutations were rejected across 16 fixed trace observations.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0f3ff6e527d9869ef920394ba46bb3029edece1faa39cec893571003b6861d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0a5d120f43e65ae31090b2a8569f31ccda121ace7a8ebabfd27752a7a4a2a44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e15288ac48588ba8d2850ee7e613b42f5cd8af9cc18ab0679df50b800e4b879d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34e327843065f4aed82e4b495afae761949b74841537d18a015378af2844e25b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1671657f28a81760165b5d0a8ba9acd39e70b85333396d3925eb71f3d9eb1ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d13f9be2d2485c48fed8ef00d5272205fdf727ab67295462921148f71474fa5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ea81e3ed881b40355f534a8ea108553e057fc9226496097be5967ff92efff06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43c6d505f3cbc5117408469d098dd2f695be243577c9af3fb103afeafef60d3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c12d223b563512bd2b067de050a3a8ebce948f51ac41c3346d93baeadaa01709`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59682cc0c47f7511defdb4ae8f7d45af064e589f679b0779ce3be2147a9e9b4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffddc722bff3703ce6d2159648b5618a5e1ef5c97257ff608ce58be092931297`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ca1c1730b1c21125bc9f4d56fbb1d5e83debc7ee3beebfd743f9a2f886cd24b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c1d5868159c25bfd68b6f96586d2b5782142572d049b21a27c80225d1cdb29f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea1ce16f865d643d18b8bbf2b7d21ca00919a9e66b7b20a8cdc2176d1087f7d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86c0d270842f951114aec75a64aaf18950c9e842d7998ec0b902b7bc58552855`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d26c9d31d78b9c54175f866b0a643d9f9ecb69188d82ff68b2ed74dd003b4a50`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `accb49a75630a555eae6f181a6de6cac61cce88d93513326af3425fc11407258`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ef23b6f7838523bd09a8ee7a719ea88a276628d54875e94aca7be8c721cb783`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb96a5221eca1a41d4e6ed03a5910c5f5450eafe2970feb9db00da8be740f4c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77e0a59a388ed13cac812622b2864101c4d56853f6331ec11d3f95d6c682456b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c1ae35843b5b6ea19993458ee318cbde54722cb3065e3fec7ffd8c740e1c996`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c74cfd625b2a53d85d4f2db62bc0ac50e206c2df8ca7b57f3aa9ace3192a6a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c79d711614684a98ddd3a5821fe2088dcd553ebdaff0f06e1756add02a89558`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1103148f203724376d126a3dc8a721ebdc08581e43252d28b18175d75ed4af09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db6f8dfab24642f34fdb3f2c8eb8e2b1e331c34821e3f31b4efd532e9d604f31`.

I checked the Go 1.27.0 private implementation against the Lean trace model and the independent permutation oracle. The helper walks ascending offsets and invokes every swap including self-swaps. With overlapping windows it composes sequential transpositions. Reversing the order fails on the overlapping fixture. The native overlay calls the exact declaration, records every Swap, and panics if Len or Less is called.

The author replay passed 3,185 exhaustive geometries through width 12 and 60,000 seeded cases (17, 2718 and 65537) for this declaration. I ran `go run ./difftest/sort/range-moves/review` on darwin/arm64. Sixteen independent literal traces matched native Go and Lean. All six variant-specific mutants were rejected. [Reviewer control](../../../difftest/sort/range-moves/review/main.go)

Scope is valid index geometry with nonpanicking callbacks. Rotation requires two nonempty blocks or the all-empty case. Exactly one empty block is outside the pinned caller domain.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
