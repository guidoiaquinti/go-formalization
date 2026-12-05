# Independent review of `sort.stable_func`

**Verdict: FAITHFUL**

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/Stable.lean) · [Comparison](../../../difftest/sort/stable/check.go)

Evidence SHA-256: `256bd3d8ac2375b781d3c7368e924beece9d84e9316e521d25bfd094600fd47e`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `702c91275b901f7198655f4d64d0bb76cc20fb7ca9c9fe0632cd843180b4abec`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ed4e0f39f2340cbc3374f593d9feb39c80e5e90f4af86a735565c1fb6eaf7a16`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `28f7fa3045d8fbc023f097acde212f101bbb26beb3b7da1bbd2c8753132a37c3`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5fb3b962b6d2d0644245506e7740c398ae3c33be775592b673c79a4cb1eaf86f`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8e8ac5e401e577b977fb801550d98b15e6391552e9d617ef60e915d05ce4835c`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `02020d9f9e3c5640096f66e0c155a2c913debd6dc7c6e362eb57610c77fe274e`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `d11ec5c6b7b793651cec557c69f8f578a605a62fbff719fab8a44fa9126c47c5`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `713e05935c89efb1e7826560194ecc2aefe3fc94720fa929fdda0151f89bcb1f`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `98623a6253a4ce6ec672b99cdc2d7f94c92cd40040d2a0dc89a9346228efa40d`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `1e8a63d820f98d966ec545c0baedc7d2093215005e7d92911daecdcb776363ca`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `83239bdee2b458c57c419e8961a0abdab69362f8ebd6e86c30d94086a603691f`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `3edcdd78f04d5652c1c8c44fab18fe92d15f69ce4febd3f54fbcbe5cbd391c93`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `1d79851351301de883fc5c15a9870a78409837188c25dfe85012186db24f310f`.

The generated function-callback body uses the same insertion and merge schedule. The overlay checks it directly, including ties and exact trace order.

Pinned Go 1.27.0 and Lean matched on 201 fixed inputs and 60,000 samples using seeds 17, 2718 and 65537 on darwin/arm64. Ten reviewer observations passed and rejected four mutation variants.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8202fc3196e75150a0ce0070ce91c7981c03c53814392935d80a38c10a3635d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7aba99eb47e93e6a9dc8f0aa0f5a9a4a272ff5a628eb7cd3353b901deff7407c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91b3864f45cbb3f238a6c55dbd89b4a4a5ab650605d5ccce2e99261549ded6ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8cbf1b4c2f1974cf5d63eea9102dd9f9439e00f635d2c9bf95dc58be5dc7024`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8723e2ce500885d5325de79afebfb12023c167038efd06bf68096cfd048afa99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a72cffba863669a47ebb031c780df642995191f524cdb643feb193561fb8b8b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ded08d36067da7b3f45b83ccdaed4c1667e34f8d2f2688cf63fdf72723951f1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87d7f46a000ea0e2dfd0b649b6d3540e110a01df31ab900e191de8398221ba1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2da27a43ad578ea94dd6a802cf0e58db56bf555de5dcc43c5d39f61a108cd424`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `070a03771939c5a2b7cf0106f9ba861bf4e0908582b88ad91c3d5e015efef90d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d4fcbbb5858f20df9c479e1ec1983c360f7ba5a8d7efa29ef540633bf822339`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bd2f88a8b196411091cd31f76df40b8cdeb43552827b229c1df0d06bccb25c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0dd5f96a49b8b6dcf88c1c716765a87979d9d8d3494dea255f6490b3e771f7c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29adac657db3d9131945759d07d38b4368bfce4c6dad5407b81c57982f84a504`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ddc6fb26e7e36553614c4cbdfa4af918f3dd2b30554f0882abf3585e4cfbe20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e110d376a59ca029b6789f8ea17a0abeea938c24edf3daa7716ba282ff77a88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f69dfd1875c3c1024942c9a10d2809a7276d2cf0dc88723f320c8df56242a731`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `163b46f57e514aba869cb9ef2b398ef7861c49096f8f3e93830198e5e870fe9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8939adadfa9b7cacf8d7afc119a2929d442a6d15df0d46fd1bf84a2e2189c63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6dac75f20011ba21da3a66f36c516ca27468a7fb01421a9153dd694637889572`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `119210b272802cb39b65bca1c2f4b73e7cf3bbff9e1ec2532b4c2de5277e09e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9bc980adba7b6b358537ed9dbc33913c334e82b7131403463a340ef9e56cadcb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f26ca2f3a22a4c6b5449313284639df4e1ec036a719719b3148efe2204c54b19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cea2bf3600dc6c22cb886aa98ca32b8f9c6ff6a6b2296e614addf1d0922337b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8f9349da0ec51f9fc604685a2b52a71d0eda094e284c2657169621fec16726d`.

I traced the pinned Go 1.27.0 declaration, Lean model and native comparison. The function callback variant uses the same twenty-element runs and merge schedule. The exact callback trace distinguishes equivalent final permutations achieved through another schedule.

I ran `go run ./difftest/sort/stable/review` on darwin/arm64. Ten independent observations matched compiled Lean and pinned Go. The checks distinguish reordered equal records, repeated Len, eager nil Less access and insertion across the whole 21-element range. The author replay covered 201 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 for this declaration. An independent oracle checks final records by key and original identity. [Reviewer control](../../../difftest/sort/stable/review/main.go)

The input scope covers representable indices, signed integer keys, and indexed callbacks on the tested record arrays. General callback mutation and arbitrary reflected element types are outside scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
