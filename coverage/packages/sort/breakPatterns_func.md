# Independent review of `sort.breakPatterns_func`

**Verdict: FAITHFUL**

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/BreakPatterns.lean) · [Comparison](../../../difftest/sort/break-patterns/check.go)

Evidence SHA-256: `1d00fbdffc9443d9a81f0bcc82c1f1c9d23daf6c6146028630a8d6a0ae98fd9a`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2c0da12053475a2b01928bae6a0d55de5cf3cb91e98f3018a45b7d842636c42a`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `39ffed0cea5493653a23518eb66a396e21eb2f7bc410ccc610c1233adacb2c9f`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6901d56b25d431769a3e052defe7ede4201d392aa86797f3bb5670c7d60d2d86`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7494ad340150a15d103e5cfe1000894e81e5d562ead7368608b484708b766e11`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `da798422a8e63c608209f7938dfcba6f1c7722cee2d7fe0bba8645acd126d40c`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8d9feda20bcc4693bbb873ee4ce7adf4fe8f7def56f26778b43ff062ef710493`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `e274af91b1233da92843cf1fbb3a57b389fd75aa0a82727df05f9cb70facfaa2`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `a38c1ddb8a6cdc9fcba424cb8a0bece79bb9f77368d7ae2e206d4b1078dd2d98`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `2d73208d479859a727c0fa0a5d9f9fdc708814e4f89afb158bad22f8adf34df2`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `6709252e46305969ff57da00efc4d717d14228b1929a837e3dde489484422415`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `3dd892c3bd0e534dd525f7ef6beedbfa02dd13f0914a466c09e2259fb93553fc`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `8446ee4f2ff26000cb707944a842bf66b03cb38f2a8dc580620c8aa59e7fc232`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `443794733cbcdc2194c5d70aa417c6ae7f43f99275aceca90bd932b391dc1d2d`.

The length gate is eight. Otherwise the pinned state is seeded with the range width and generates three masked and corrected destinations for swaps at the center indices. Lean uses the same seed and trace order.

Pinned Go 1.27.0 and Lean matched on 1,260 fixed inputs and 60,000 sampled inputs across seeds 17, 2718, 65537 on darwin/arm64. Thirteen reviewer cases passed and six mutation witnesses were rejected.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `551aa5abfd2157410276c72b2042962d869b2458c8809cead6f85d6ecfe2a944`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e99a5644ad49db9456b3a8de00a4ff5b4eabef74dc8dbf9c57d6707337291a29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `daf149048c11823eb2ef8825f5db92327f57c12c36c11725c76af9f39f080727`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcb52624153e7e29f607fdf9246f00eb5b2179014c0be92c8311315acd3cff43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b29e243aa13d4ba5cb3c905a87884ffb3d9b107cc2cfc031c456ba3642488ab7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c0275eeb11bac9c1a5e75f255cbac7b096c8944cbd3648f9469cc02df02062c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c13924f53bb3f719fd42a08fb8658e297db7302fb786dbe2d61d27369b77219`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cf3807cbaa970fa2f88a08a2a79bcc628f573410b73d74edc2c828c20928c99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b181051cea536fafe2ceec70c4aa91d60ec9c5c57ce3287953b926424edc1d76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cef02cfb4b6cc12654b15656e88979a74687f8dcfc10c90ca180e95f96b2fae1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `525fb202415600d20177c1f0c76ef4ea607d8fe3fd14387fa4715bb677af6cc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d47a007a3a31c14c86264ae046be9b72536aad061d81113c0797b1060376cdf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b11a6f63fa03748aa934fe69d3e5078d135f64641a8a2e91134257dd7e3519d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b553b63102da0cc7428898e1256453337a992d30b4aee6a0dec9f7a39374c598`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3512a943ff9348a23c1e9e72a6452ef05b522cf948d997944561a59c737638de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c831c058a1f7f6ce8f71f36cdb786715fb9b823a8ddf4d93f20d2dceef5723c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `471df16550146669b74dfffd34c134ab29f7827f1eb919cd2114d4f3224f8004`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf9707234bf9fbf70e521eb19a82c48bf8cc6f69f6bfab0e1bc198b1612d4122`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1eb9f121ed63ecf79b29fca34edab6b9bab9365a74dcf23ab678fd47f905946c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `abd81fcb704718d5537ea4ee5875b3dd1f6586ed296c909afe820340ec0a2eb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a95fdb39d9df47df980473b7604280c2e762135eca44e8019060a07e0a4640a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65fef4ca6292f84a82d2982faf6fd1fb1e9a3d6e171aa2971b8b2b638b00ec8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d7a31e3c3ad474eceb13599431a6771e67378f24819913367feda8ddbf3c54f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `165fe4715512aa709fdfbae1d413a69b5c8ca0988822f51e25cb136ffc4b7394`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b04185d1571567b2a79d6bcd4f35f73a6fe4d6b32f14bd845fbcffe13826c59`.

I inspected the pinned Go 1.27.0 implementation and checked the Lean model against its arithmetic and callback trace. The function adapter follows the same three-swap trace as the interface variant and performs no swaps below span eight. Starting at 19 with span nine, taking random modulo length changes the recorded callback destinations.

I ran `go run ./difftest/sort/break-patterns/review` on darwin/arm64. Thirteen independent cases matched compiled Lean and the exact pinned Go declarations. Six mutation witnesses failed as expected. The author comparison matched 1,260 boundaries and 60,000 samples at seeds 17, 2718 and 65537 for this symbol. [Reviewer control](../../../difftest/sort/break-patterns/review/main.go)

The modeled ranges are ordered and nonnegative. Callback panics and a nil RNG receiver are outside scope. Native 32-bit execution remains unverified.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
