# Independent review of `container/heap.down`

**Verdict: FAITHFUL**

An independent reviewer confirmed the registered theorems characterize the normal-return callback trace and checked the pinned source. All seven comparisons (462,634 profiles) and seven controls (37 fixed cases) passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `7fc9059bafb083e2c329b1cd16d67b077102f9e388bdfac8a3f199f323b63364`

Independent revalidation passed 77,442 profiles and the registered reviewer control on Go 1.27.0 darwin/arm64. The sampled profiles used seeds 17, 2718 and 65537. The reviewer checked the normal-return callback trace against the pinned source.

## Current revalidation

The scoped replay passed 77,442 scenarios. The independent control detected omitted overflow handling on two of nine fixtures, left-only selection on three, and reporting movement without a swap on two.

The trace chooses a child in source order and reports a move only after a swap. The largest-index controls verify that the signed-overflow exit calls no comparator. Go 1.27.0 darwin/arm64 matched Lean and the oracle on 17,442 boundaries and 60,000 scenarios using seeds 17, 2718, and 65537. All 9 control fixtures passed. The claim covers normal-return scripted callbacks.

Previous fingerprint `7febcd834b009d41ed5281ebc66642cee9afda28a3d2e54a9c69329b06cca33d`.

## Independent replay

The pinned down compares right against left before checking the selected child and returns whether a swap advanced the index. A native left-child overflow from a nonnegative index produces a negative index, corresponding to the model's natural child at least as large as the heap length. Once the left child is valid, incrementing it fits the signed word. The seven branch theorems and independent one-based oracle cover the trace and stopping behavior. All 17,442 boundary cases and 60,000 seeded cases passed. Nine controls passed, rejecting an omitted overflow guard, left-only selection and movement reported without swapping on two, three and two cases, respectively.

The replay used Go 1.27.0 darwin/arm64, with 20,000 scenarios per seed 17, 2718 and 65537. Run `make diff TARGET=container/heap PACKAGE=container/heap SYMBOL=down`. Scope is the registered normal-return callback behavior.

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `da0c7e25bade4699d75f6ab46be6316262d8ed88652721aa2a045358d8d36478`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `b6aa92b5b2ebec33939e94314611e4556335f4cff9e8f961d0af88801bf63ae5`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `77887a29a662e7c58260cc04cf883147b9cb28eea920417adc036befd1688dda`.

I checked the shared-source changes for suffix array Index.Read and the filepath controls. The heap package evidence and shared tooling match the reviewed sources. All seven heap differential checks and seven controls passed again on Go 1.27.0 darwin/arm64, with 42,634 boundaries, 420,000 samples using seeds 17, 2718 and 65537, and 37 reviewer fixtures.

Previous fingerprint `45fab99e22b332e13b939b36547ee24ca2b7b8260fd48c66f1a7ebc391110813`

I checked the shared-source changes for the ZIP package-level decompressor, URL UnmarshalBinary and filepath controls. The heap package evidence and shared tooling match the reviewed sources. All seven heap differential checks and seven controls passed again on Go 1.27.0 darwin/arm64, with 42,634 boundaries, 420,000 samples using seeds 17, 2718 and 65537, and 37 reviewer fixtures.

Previous fingerprint `8fe7e5effb2996039eb98b2b61e83f892451322eecf5b9b8dcc3209e280c6cd8`

I checked the shared-source changes for the ZIP decompressor lookup and package-level URL join. The heap package evidence and shared tooling match the reviewed sources. All seven heap differential checks and seven controls passed again on Go 1.27.0 darwin/arm64, with 42,634 boundaries, 420,000 samples using seeds 17, 2718 and 65537, and 37 reviewer fixtures.

Previous fingerprint `9ca1c481641eb6b4b84cf1fcbd7b36cce663302cad4b5dca517080ccc8bedecc`

I rechecked the shared-source changes for the URL joins and ZIP raw sections. The heap and shared check code is unchanged. All seven heap differential checks and seven controls passed again on Go 1.27.0 darwin/arm64, including 42,634 boundary cases, 420,000 sampled cases with seeds 17, 2718 and 65537, and 37 reviewer fixtures.

Previous fingerprint `cf6f2ef8786861ae55c5950493f6f6db42fe4ea066a75cffa7027a6cee202bc1`

The shared fingerprint includes the integrated ZIP offset and URL path-resolution changes. I checked that the heap models, Lean executable sources, Go drivers, controls, check helpers and pinned toolchains match the last review. The Lake configuration adds the URL executable. All seven heap differential checks and seven controls passed again on Go 1.27.0 darwin/arm64, including 42,634 boundary cases, 420,000 sampled cases with seeds 17, 2718 and 65537, and 37 reviewer fixtures.

Previous fingerprint `6e9cbd36ed6f506a28b0ecfe46d443e6b2add53faa9f2ef6e560be3787b9bde1`

The shared fingerprint changed after the ZIP, suffix array and URL submissions. I compared the heap models, executable sources, drivers, controls and shared Go check helpers with the reviewed versions. Their contents match. The Lake changes add ZIP and suffix array executables. I replayed all seven heap differential checks and all seven controls on Go 1.27.0 darwin/arm64. The 42,634 boundary cases, 420,000 samples across seeds 17, 2718 and 65537, and 37 reviewer fixtures passed.

Previous fingerprint `7ff4116374307373edcc23d7b400dff3aa9c47c583c4073a81dd654cbef53434`

I checked the native 64-bit overflow boundary. When the left index wraps it is negative, so Go exits before comparisons and the Lean natural index is already outside the heap. Once the left index is valid, adding one cannot overflow. The overflow-guard control failed two of nine fixtures.

I reran `make diff TARGET=container/heap` with Go 1.27.0 on darwin/arm64. All seven differential checks and seven reviewer controls passed.

Superseded Evidence SHA-256: `646c5cb13fc4342750d78c6224b716f3d782b848490198da37fd014356254923`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72ef63daec4c5dfb746a4949b0662fb7d1ae64ddf7e6797e16864fa252abd094`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07b5884f81b95d39619071babc5258df621b081fdaa5bdcefb99bbc55267c59d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8456007aaaa88cd16c16e1f3381cf16c357e239728b138213a5528e4315aec0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `210a13d3c51e790953c572d9f1859eca8efbc56925749865580e6e6734388d40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b35cfaab6373745473d5ef8ad40830b0d9232f0876506952f8fe95d24478880a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5f9d4d4975d0b4cb905e589b22b738c60600f4d37eaeaf65d927bb0c1f51b24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `189c9c1831a41b15eafd7f30b3775bde8fc3ce9ef63b32c1f63acad32fc5eccd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac74a1a0d92e2ae33eb3a122ef8934ce32a30b1b597c373ef76f62bf096dc18e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1143d36a23d9ae8de5ac27133d0be4bd022b748100d261bea06749ab070cc992`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23ad6de8abc5f0db707712518d87b148aae55462faad45bcf5b3fd2229b37b45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5536a29f48a6190f1f55a1f67514389c18b15f77a2bef129020d3524c2346c4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93d98b1dc46fe7025396e00488baccc3cb27dadb2575c38bb5656cc9967f2387`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27561a2a5a18c53833229fd865cab24364aa58fa7b13b44a0a7e30c66e220b62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc4bc6173cebbd3baa9675b7d9ec9e3c7030d481208f54efdcd9797c4a85d61b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ede7352c6a9fada36699362c664fbbd1d990e44c16d9bcad76d63c5528d4c36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8741d6309ebb875d62f6e3aa85b5bb18e86ba287feb276493edff97b82053d2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `518450d3d6f9121a514801cac77cf9c7316db69a9f9b6e28499249a1376d355d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14870eb40cbe8df0cb63506ebdb574739532d518906403d0c5b79524195397e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `743527a4fd85642279d85a86c7aefcf901389ed2f7181d06aeac66274666a1a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74fd16016b66d9bf53ea6409778394fa6b971b58bad17e8155d8caab3f33bd8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4a99de91076c69fae23a8c54166acc8a9af8f7c8c3cbcd80eeb02ad356ee556`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `756ba17bd76cec7e49821750d6acc0829f27e5de921b7fc4e2e3d1afe36600d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69e47bbfac317e433d30a33807012aac9f7b34939c30ff8a940ff930dcf86abf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3eb289d24de087846e25427154e037e9b80654896142ee654fb570107f274cc6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d164ed5f8ee6bf205193937fe387eed253e33903aec57da199ca299e47ff04dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1f5bcdf224cfb0f95bd29887d128baa636f986ff45c58f74072d99e335cbc20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a78ea345b0f77c140e9246231fd791f69c696e611130805bd694c626fcfb30e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bd0461da776a8918ff2e35403074d5bc8828f3d8947353fd4bf0ff917567d99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2d7bb365319ad35545bea30bcdc9ecfe534a7ed716531437b28b20081533855`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae19bc6eeb2405bbd175951a996bc9d8c7fa8c3064ae5e92f2a30a3e34394727`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a4cd6cf241dc5fdf617ecb607cccc380edc80482a046cb93ed3a1a052837518`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b7872069291c1bb81995ad6cdc4e5521933261fc36375906608db1713c81efd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e99242e0b7a79cbb4b87d7b217de3d00300475bed035120ad58e4627bdf61b77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2a345dc4a56fcdcef6e9d89bedea5111f027e8b92105d2160ab149caa85f227`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17b9050967c1d2d7ed9d79be51d16a5da7f4e17d7d254da165d609cdfdc3534c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46de80e1a9710a112e135af9cbf22e11f1cc35796edace3ae6d3237ff504376c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40ba94ed7bfef7a873c9a019e9569698fc18aaa4110b806a5aa684c1f94aba87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c48cc48871fc6ebab501614487d19a194439316fe4491b27d8884457ac2c08be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8f2bfcc36fd0f656da713711967e6ec591e18b37eaf7cf24852851e6c50f6f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d1097a025e29426b4130d99c3ac5f866d08bd136819c0d863b6aa286dcaa52d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9d0c6a2f77d97fb7c6c5eda044a6bc23df1813b8346da31e6b736e019ce72d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cbfcf901e4e134a34c01823a4821bda7c9c0338d785dac36fca91a37ede9bf0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e183796e9952f644eb57f113a92cb17a277449cf7116216d8a6ceccfd82df85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `278c8d4ffc9b0560d7479cd1ec60285f7997af91f63286ca4d5a187f133c7630`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5610e7798f53c2d08f96cef4e0494bae9b9a8177713a5284aaca1d4864cefce2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ea82842e7c9244c28c3805a9ce1ee56a87a15cb566a3d40ddb6ee1de9567e05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7895fe20f4f1873ec21ea30b1feb4fabb63c3e32fde453dbd1e671e1be3f57ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00653cc3d5c5c131ad97646d620ca5dd89407a5a8ae452a9db67c6544a7f6f86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bdd7c3a4560e70ae27616aa0c4cb6be11dddfd6bdb92b4aea3b8ef7d983574c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d917377e363eeab570b000668a65da19dddc470fa3b4dd17d3e455de2cc3c77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97f9f8d9905e06fa1bf48cf3345f3679fcd639e3fd26735c8bed7471f558eb1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0e8eb43e2406282332d15715efed2c2933f267ca51aacff0bbb698eff6c845f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3bb8248326634a2a13b314c7419c81667498cb31477c34e55bd694455cd810c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd11c28ba92d9b58e9a38f49be9dc481411797ca4022d21902fed8f75bebdf71`.

The pinned helper checks the left-child bound and signed overflow guard before calling the comparator. A right child, when present, is compared with the left before the selected child is compared with the parent. The result records whether any swap moved the original index downward. For nonnegative Go `int` indices, overflowing `2*i+1` is negative and exits before callbacks. A valid left child is below the representable length, so computing its right sibling cannot overflow. The natural-index model rejects the same overflowing cases as out of range. Lean proves the leaf outcome, a sole-left stop, and the right-child swap step. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/container/heap/heap.go#L100-L118) · [Lean model](../../../../lean/GoLean/Container/Heap/Down.lean)

The pinned overlay and compiled Lean model agreed with the independent parent-count oracle on 17,442 boundaries and 60,000 samples with seeds 17, 2718, and 65537. Callback traces and normal scripted decisions are in scope. Panics, negative indices and lengths, and additional side effects are outside scope. [Differential comparison](../../../../difftest/container/heap/down/check.go)

Pinned Go passed all nine reviewer fixtures. Omitting the signed overflow guard failed two. Selecting only the left child failed three. Reporting a move after a comparison with no swap failed two. The fixtures include the largest native index and the boundary immediately before the child calculation overflows. [Reviewer control](../../../../difftest/container/heap/down/review/main.go)

```sh
make verify TARGET=container/heap
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run difftest/container/heap/down/review/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

## Prior proof gap

The differential and control still pass against Go 1.27.0. The current
theorems cover a leaf, a sole-left-child stop, and a right-child descent.
They leave a gap when both children are present and the comparator
prefers the left child. I changed the model to choose the right child
whenever the encoded comparison script is zero and the right child
exists. All three registered theorem statements and proofs compiled
unchanged. The exact differential rejected the mutation. For example,
at parent 0 and length 3 with all comparisons false, Go emits
`Less(2,1), Less(1,0)` and the mutation emits
`Less(2,1), Less(2,0)`. The return value is false in both cases.
A proof covering all child selections and stopping decisions is still
needed for the trace claim. [Exact comparison](../../../../difftest/container/heap/down/check.go)

## Re-review of the repaired proofs

The seven cases now cover a leaf, both outcomes with one child, and
both stopping and descending after each sibling preference with two
children. The two recursive swap cases specify the exact child, trace
prefix and remaining comparison bits. I reapplied the former
proof-preserving mutation. Lean rejected it in the new prefer-left
proofs. The exact Go 1.27.0 darwin/arm64 comparison passed 17,442
boundary and 60,000 seeded cases (17, 2718, 65537). The existing
nine-fixture reviewer control also passed.

```sh
make diff TARGET=container/heap PACKAGE=container/heap SYMBOL=down
```

## Exact replay of the repaired model

The pinned Go and compiled Lean comparison passed 17,442 boundaries and 20,000 each from seeds 17, 2718 and 65537 on darwin/arm64. Nine reviewer fixtures passed. Ignoring signed overflow, selecting only the left child and reporting a move without a swap changed two, three and two fixtures, respectively. Replaying the original right-child-on-zero mutation again failed the prefer-left proofs. This replay supplements the earlier independent review of the repaired proofs. [Comparison](../../../../difftest/container/heap/down/check.go) · [Reviewer control](../../../../difftest/container/heap/down/review/main.go)
