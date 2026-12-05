# Independent review of `container/heap.Push`

**Verdict: FAITHFUL**

An independent reviewer confirmed the registered theorems characterize the normal-return callback trace and checked the pinned source. All seven comparisons (462,634 profiles) and seven controls (37 fixed cases) passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `c0649eb3a6db0bc8f6e39183e69c8c836ce0e2e1104c9bdee5ed239fe6dc951e`

Independent revalidation passed 62,056 profiles and the registered reviewer control on Go 1.27.0 darwin/arm64. The sampled profiles used seeds 17, 2718 and 65537. The reviewer checked the normal-return callback trace against the pinned source.

## Current revalidation

The current scoped replay passed 62,056 scenarios. The independent control rejected early Len on four of four inputs and skipping the upward sift on three of four inputs.

The callback receives the original input before Len and the upward sift starts at the new last index. The controls reject reading length before insertion or skipping the sift. Go 1.27.0 darwin/arm64 matched Lean and the oracle on 2,056 boundaries and 60,000 scenarios using seeds 17, 2718, and 65537. All 4 control fixtures passed. The claim covers normal-return scripted callbacks.

Previous fingerprint `97e65ba12d3e7d3710057c037d709d7ff955608d81bae9b4d672a54d9b5e2463`.

## Independent replay

The pinned Push passes the original value to the callback, then calls Len and starts up at the last index. The model's dispatch and sift theorems agree with the growing Go probe and its independent ancestor enumeration. All 2,056 boundary cases and 60,000 seeded cases passed. Four controls passed, rejecting an early Len call on all four and an omitted sift on three.

The replay used Go 1.27.0 darwin/arm64, with 20,000 scenarios per seed 17, 2718 and 65537. Run `make diff TARGET=container/heap PACKAGE=container/heap SYMBOL=Push`. Scope is the registered normal-return callback behavior.

The independent reviewer checked the integrated Down and Init proof additions against this declaration. The executable model, differential driver, and review control match the previously reviewed evidence.

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `38778ca84921b469d048fed5f3bacebcc1155957455b3d6f1519f9f8d24f074c`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `57b010e54970e94bd1c78a43c02a2552a3493b0b6ce6b335b51ed21c0e197f19`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `ee0fc0d9025e6756ee3048d5a17eec3779fe185cf017f0b558ac879c5352df87`.

I checked the shared-source changes for suffix array Index.Read and the filepath controls. The heap package evidence and shared tooling match the reviewed sources. All seven heap differential checks and seven controls passed again on Go 1.27.0 darwin/arm64, with 42,634 boundaries, 420,000 samples using seeds 17, 2718 and 65537, and 37 reviewer fixtures.

Previous fingerprint `bf26bafbbd26f6f26d7103c289135d00df1730fa5af1c2ea1341d4ac45c0ec30`

I checked the shared-source changes for the ZIP package-level decompressor, URL UnmarshalBinary and filepath controls. The heap package evidence and shared tooling match the reviewed sources. All seven heap differential checks and seven controls passed again on Go 1.27.0 darwin/arm64, with 42,634 boundaries, 420,000 samples using seeds 17, 2718 and 65537, and 37 reviewer fixtures.

Previous fingerprint `0a9e3cd044757397628dd636c7618a4d2bc35819a63b9b621ed46c4e5f925c0d`

I checked the shared-source changes for the ZIP decompressor lookup and package-level URL join. The heap package evidence and shared tooling match the reviewed sources. All seven heap differential checks and seven controls passed again on Go 1.27.0 darwin/arm64, with 42,634 boundaries, 420,000 samples using seeds 17, 2718 and 65537, and 37 reviewer fixtures.

Previous fingerprint `7f7dcdee25e9aa6be60f31491e0760e1a9273c80b3ad384cb8021f21682cba33`

I rechecked the shared-source changes for the URL joins and ZIP raw sections. The heap and shared check code is unchanged. All seven heap differential checks and seven controls passed again on Go 1.27.0 darwin/arm64, including 42,634 boundary cases, 420,000 sampled cases with seeds 17, 2718 and 65537, and 37 reviewer fixtures.

Previous fingerprint `1c1560bed55c9fb6ce7560d289c2f2c74375e9cfcf45c559da237b2d60eab204`

The shared fingerprint includes the integrated ZIP offset and URL path-resolution changes. I checked that the heap models, Lean executable sources, Go drivers, controls, check helpers and pinned toolchains match the last review. The Lake configuration adds the URL executable. All seven heap differential checks and seven controls passed again on Go 1.27.0 darwin/arm64, including 42,634 boundary cases, 420,000 sampled cases with seeds 17, 2718 and 65537, and 37 reviewer fixtures.

Previous fingerprint `f5c363cd37ea26d7b8dadea5809f2e769476ee85b96b5a1327a111e19625a040`

The shared fingerprint changed after the ZIP, suffix array and URL submissions. I compared the heap models, executable sources, drivers, controls and shared Go check helpers with the reviewed versions. Their contents match. The Lake changes add ZIP and suffix array executables. I replayed all seven heap differential checks and all seven controls on Go 1.27.0 darwin/arm64. The 42,634 boundary cases, 420,000 samples across seeds 17, 2718 and 65537, and 37 reviewer fixtures passed.

Previous fingerprint `563a8865c245b9da731d64feb1d316f2217c6957facc30e8c19e156b6d475a01`

I checked that the probe reports length after Push and that the ancestor oracle uses one-based indices while the model computes zero-based parents. Moving Len before Push failed all four fixtures.

I reran `make diff TARGET=container/heap` with Go 1.27.0 on darwin/arm64. All seven differential checks and seven reviewer controls passed.

Superseded Evidence SHA-256: `dde91eebad08191f719bd192257acd884070abda07b939cfc0e92ff60ee5bd2f`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7a768772de3c7edd7a9cc9e6bc1d79461c051d4d74126e67617d0db02927a54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `534cc3299bc1eb80f74fa1fc7147dd9049d57475d9dac7243e2ce3b970bc93bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef04f949f188346b81c9ca3b2f613d8e42e417a5a69dbf5134704ddc76d1e374`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e313d28125c2bdd9a0d70ff45bdda13ed68f4d01b9c500e6504bc178921ede6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b786a0829807ce4123ea8f28719b3691eef0d3c89f9dbd8bb92826bfc57242bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3f3ff991ccb1e3c582cd0bdc5c2da90f551084574c67f80ecba19d8c27fe82c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcae8e1ef7054593133093cd6e26d4fc3051900203298563d46d1c9bdb1a2117`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0964c7557a38e9c75326f8b767d6d94b910f3b271b4b1fef1f7ad2a60c3e9de9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3accccfe40e16add013a863151cef04ea15761b365e2974bcbfc4e035a72d45e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9599cc4814ef25e230aa21363d980742134d416887c10d4aa96d0566ad57f57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b47cc399bba71c573dcc6769f467c95a304648ddde020dedba40fccee07b049`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb4d16a84704ac139441a5a6b5340a056ecd84888fad2cf5d43891d7979f3e24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37406d5874ddedb7cfdcd02a97c9acafc8154f01811968d8fe2c4d423dcdfe42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4563dd8cb9552ee9a061ea1ec94b657c89150240458b7aa789c774ccb1e65af2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67e006085f7938a8be22bd649d257e8a7b72dca2485dee7e5f1ffdd9e63a3e73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `079ce08f16b23cc9481d91e0999f7cd72d3203d0dfbe4f77691241a95ecb1181`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6dd922144736c408d68d26e8ae81e37a485daa3e81270d2738f5493634d77be5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58bc509ae8b0df9e9764e356eeff5bc6fc79f06189150daf804352e7d9ce1e66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0d35927417095ccdd4e45e63d85d583878c693eb55f24a02e10cbc2c95fb07d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db4d19049d7cb2df1c34ddd80a849c2e729b1cb17ba67ead72f8b53486574a2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd8fd7ccbee6895faba0c001720eac84dbe57af942b4fe289e6110f69d2d270d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4c458d4b0cf3965ae6e1f784587dd3e8f351c0c5c9bb21995ee28e4ba582e39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9214be564d06148bd6709515db2e0d67b57859f6da2ef434083968f3929ca9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0611d57de5847113af8d311fbe811f133dcb5b5aeaab1f5bc95818054acf1256`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb2ceb8af3966f89e6a6340ec4bb1117c910e43b88bc8104c52e2cb28c927ada`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2292b6a0cd6c568bed566e3ac1354b9a1e1e18985243b7a02e08caf7a4d2bf1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e27a5163dbf364cae05ffe0a654ab9a2c3436a52c961cbc22368ebbb724b433`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0cb861c54f74d2e6a1950ed1c0d9f58fdea295f07fd80e27c024a239bbd3c82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82d14926354104f54a504b668ea2b8e2bcd9efe41d5dda7abd6b1a606945f75a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2645be9b7639e419da6990cfca5c2b7d299470bf21e7e62fe26743ed1a147ff3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27e1b617f3a19a827724181966b87dbd338cf472303aef3e5bc25bfd4ffbe27d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c43faac95f0dfe4b88dbf7f7c481a4e9a254c93ab570e2172604c2db3a7af09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b7ab252e2cfa06e39f3ea7f6c82ed9438c0da21068d91a3c181d3164eff1f95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3ec0ded5a1d27adfe871bfdf143be6383295b03b1ab50380a4d9024f911ff0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1617edc5cc86f3efc4d4da5bd2fa31316789208e44e6f3ca37f510b2a8f4350f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63dd4166992bdfcc81579dd80bba0937e3d71a9ac35b9b2cc591d584ab6dce8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ae6bfac681940c030201fd2650a9ad201bface6c98c87bc30e4b694aed563c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `843d7565bf4a6847e5f2d8104931d64bcc41eb668a0e741254036a703c4faea8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f3edaef0809e69448ea9e18d750d5c3761869bc15f0adac9f3edb99b624cecd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55c245aeb4d02f275f2f501146989ba4ca38f49cb18e25fc09e63551a73f07ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5a82586f0354d544b43d7d56fb33ec2fa6bad61c50fc782d6e6bc262fdcc709`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d3b9ab941477109a0d2de9b6a7a52b67191775c1328459b9b78dcb21e3c9255`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `676be82f76b7baecabbbf063557b57b779a00a5d2aadc9fe0e225f87c719407c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22b78a883b60ff85ed0cca9ffb32d1fa6096e887c2c02760beff5c80f13f9950`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `237c071e1487763c398559e4d0f3fab0d3ac26b31c550764d07a91ac1d962b5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e2b7e5d19e8c48dd456eeb0613260370716279ad12969979bfd559671c79bd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f13203b165235d9bb6df6ed6f2c8ebe132f655ff3006c90539bed306858e5fad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f44fc4896c480d23c7aa934243519e90e6b3cdce0ba4168e05804f00b19d939f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6831fa349f60127388fc30c5a51a5f68849d3a5b4bea57c4b8f6630a324e3097`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b2cd9a48ec6f8ac11705bbba5878c958aac3e629e0461eb659d7fb6eefb56cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3f80bb4164b5737e0cf30bed09148e5a2dfd7ff489ddf13e14fdfffe17679ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e6a1e4b917556d51abce5d6ae68e9387a62709094094ce20f7d8a7d93c07715`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d601782efd6b05aad82ee9131f5580d7121876dc075d57940475c9483f35b11e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1f448fe95ef276672a325047a5fc805ce77c42aafbcd036756b2d8b4242e4ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c92964e3d29939a1624fe99385a8f48d1b514d253cbb45501f45def4d31c6a86`.

The pinned function invokes `Interface.Push` with the original value before obtaining the new length, then sifts from that length minus one. The Lean trace captures dispatch, upward sift, and the no-comparison case for a first element. The scope uses normally returning callbacks and a positive representable post-insertion length. Heap storage and callback effects beyond the trace are outside the modeled claim. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/container/heap/heap.go#L51-L54) · [Lean model](../../../../lean/GoLean/Container/Heap/Push.lean)

Pinned Go and the compiled Lean model agreed with the independent ancestor oracle on 2,056 boundaries and 60,000 samples using seeds 17, 2718, and 65537. The oracle produces the complete callback trace after insertion. [Differential comparison](../../../../difftest/container/heap/push/check.go)

Pinned Go passed four reviewer fixtures with a small mutable heap. They cover the first insertion, stopping on the first comparison, sifting to the root, and stopping after one swap. Reading length before insertion failed all four, and omitting the sift failed three. [Reviewer control](../../../../difftest/container/heap/push/review/main.go)

```sh
make verify TARGET=container/heap
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run difftest/container/heap/push/review/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

## Independent re-review

I checked the scoped model and theorem statements against pinned Go 1.27.0,
then inspected the current differential and mutation control. The model
and its proofs characterize the claimed callback trace for this declaration.
Delegated helpers retain their own proof obligations. The current target
replay passed all seven heap comparisons and their registered controls.
This verdict covers the trace and value behavior recorded above.

## Exact independent replay

The current pinned Go and compiled Lean comparison passed 2,056 boundary cases and 20,000 each from seeds 17, 2718 and 65537 on darwin/arm64. The four registered reviewer fixtures passed. Reading length before insertion changed all four traces or final heaps, and skipping the upward sift changed three. Independent Lean mutations also failed the dispatch and sift proofs when the calls were reordered or the sift omitted. The verdict covers the reported callback order and trace with normally returning callbacks. [Comparison](../../../../difftest/container/heap/push/check.go) · [Reviewer control](../../../../difftest/container/heap/push/review/main.go)
