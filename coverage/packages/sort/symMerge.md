# Independent review of `sort.symMerge`

**Verdict: FAITHFUL**

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/SymMerge.lean) · [Comparison](../../../difftest/sort/sym-merge/check.go)

Evidence SHA-256: `de9f61d19a2df8e68afa34d155e0ec72981cf4c060a6f551911bbde0371a8413`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0ae72a010c14348c0b40d721db173a11e1fbb7ad11faa108c578ca2ceb853693`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `aa931b85cb45691b67a81cbda07f8d94b2ec78bc91cd256c362cb35b7f99e63a`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `25a8e48c0748bf25562b3061db789f7a2ab464bb06cafa7a923b5dc8623a4c86`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b444c310d9d2e8632e64ab5ce974fcfd3f9d61373279e0466bec9a7bf3ccb9f7`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `55190c433a56a96211663198e566453e6f86c4424184399b10f94840707657a2`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4ea7650947169620ab17cda58ef4ecc96a438f51bae1e176a1e5c95b7da0200e`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `8a986bba67a1236079c1f9d4bb7a5339141eea5a08a6197f66b44a92093a2973`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `858fed35fcf9b4d0424f2b5c713e54c32ab69c6b17b3527cfd477c07dcdc0e15`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `1ed959f56dc121e60d1ba2d6a4611afd0e40d94315e325d52d99f5d9c2c34403`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `b4aab1ec5fe683fe4feb5852e5897e827e09bdcafdbae1c8c81e80f50b2bb510`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `0fce543830b4bbaf79eba74c9799419a9ff8186f8bf002cf5460aa7fc97225f0`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `91390861f0c478adc38d64a5e5f131dafe39492bd2930b99d8fc4c68c7b5a32e`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `a79c16a4207b69786be5375a93e27069cc6b4162b9678b97ec48709be0005380`.

The source treats each single-element run with the appropriate strict or nonstrict binary search to retain ties. The recursive paths choose symmetric cuts and rotate before recursing. Lean and the native observer compare exact callbacks and final identities.

Pinned Go 1.27.0 and Lean matched on 15,175 fixed inputs and 60,000 samples using seeds 17, 2718 and 65537 on darwin/arm64. Eight reviewer traces passed and six mutation witnesses were rejected.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c54e7091e2962fb221aded5248c95872da58409a49b8f4ab1fec73a1a2763e5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41a39f30f5d138edb96d763d6705b32e4d989431a897583ed09b6741625b8091`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7543a1a2a79befc89587cc4335fe544460375f9446fe8f9eca7bd34130ed43fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `464b84e105efb44537e4b8d2803d541d5d26562e4d99c99956f287573a2ff564`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5890af66c5c360377370010b578a6bc041e9d776a5656e675b73012be8ee6d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `302a53ee29df3b0c25d15c82101c89fe692e94fa465186b0ce46b5e99becb949`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59ecdab340edd89ec2df17ef60e3cce40a694574fa01707b01d2b482af02d164`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54f75d682a7a0b5887b872021e16762386c92bbb038728b32609d639f2b2f186`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c93425206c4d49908fde20cf2a909578ba009c51bc48d1e2a5281f71430537b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad5d277a921c3aee85b91d1bec1ebe94dc5fa070392f06b2d556f6b4568e8c64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a6c90f647219d634ef0ae9d6cfd0221177edd27b9cdebecd18b171cdb25875c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `896fb0b2f5c90027ca7d3db9075d80d540add94aaab92f403dec6d4b5b1d21e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd05588557249b202d4d08e9b94c61cd370af9a34cc42a1e57227668003b9c6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4625257c0049b83a86d7b46853a0c344d551c202412ac12906919bef4a42cd29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `436c9d93bd43241d4ab16e250c473dd0d70e4a89e6d2073d84cd45d77d0316b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34651e2b2a7db135c9bc41e1002cc14c8351a6c35725a77a8ea84b66d24a6b00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a07014d2e8c10208f84ada8a8dc9e0f6d24b480461d6a7b2e8478e18e12cff8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2dd8d5a4c850ab72231a61dc12e20de880f917e4b8fbce1c538760fe11c5f10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63262b69d6b18e5923dbec608f9aa83a0fc46c1d29ac91841d2b8601bc78f9f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ae1715755f4b4c6662c10592c2dd1bb2fba7d93c3dfb27630449cb72de12a94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3de6be45da86830d8671959b159013277b9e9e020ebb6e037429ed20b32623e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9a1ff0a251f00958d362c7474bca5404f26d638d032b991019cdd3ae6a3e3ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f7ba6f6739192ce6b5775c7f260cf0422a4f3d306ab3d915c0bba3ca32cda3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d1f206a02f50d7059ad1e67a4f12f33e7011ea6582430f9401371e737de9ee6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66bea6d838457a41c908a23e6e63d848adcaceb97549535466258748aa68f1e3`.

I traced the pinned Go 1.27.0 declaration, Lean execution and same-package native overlay. The left singleton path searches for the first right value greater than or equal to its key. The right singleton path searches for the first strictly larger left key. The different tie tests retain the original order across the boundary. The general path computes symmetric cuts, rotates the middle blocks and recurses only into nondegenerate ranges.

I ran `go run ./difftest/sort/sym-merge/review` on darwin/arm64. Eight independent fixtures matched the exact native comparison and swap sequence and final element identities. Reversing either singleton tie rule or omitting the central rotate changed the observed traces, giving six variant-specific mutation witnesses. The author comparison passed 15,175 boundary fixtures and 60,000 samples at seeds 17, 2718 and 65537 for this declaration, with an independent linear stable merge oracle. [Reviewer control](../../../difftest/sort/sym-merge/review/main.go)

The domain is two sorted nonempty adjacent runs in signed integer storage, representable index arithmetic and ordinary indexed callbacks.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
