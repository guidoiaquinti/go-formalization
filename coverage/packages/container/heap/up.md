# Independent review of `container/heap.up`

**Verdict: FAITHFUL**

An independent reviewer confirmed the registered theorems characterize the normal-return callback trace and checked the pinned source. All seven comparisons (462,634 profiles) and seven controls (37 fixed cases) passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `e6e212ebe463e6fae00dc56d3b97050da7aaf5361d5b7e0e99d8c7684ee99040`

Independent revalidation passed 62,056 profiles and the registered reviewer control on Go 1.27.0 darwin/arm64. The sampled profiles used seeds 17, 2718 and 65537. The reviewer checked the normal-return callback trace against the pinned source.

## Current revalidation

The scoped replay passed 62,056 scenarios. The independent control rejected the wrong parent formula and a comparison at the root on three of six inputs each.

The trace stops before a comparison at the root and swaps only after a true comparison with the parent. The controls reject wrong parent arithmetic and a comparison at the root. Go 1.27.0 darwin/arm64 matched Lean and the oracle on 2,056 boundaries and 60,000 scenarios using seeds 17, 2718, and 65537. All 6 control fixtures passed. The claim covers normal-return scripted callbacks.

Previous fingerprint `c6cb40048e94028a9505aa28b83fdf9debb6ce330213042b3c2c00b3f1a5c1ac`.

## Independent replay

The pinned up terminates at the root before any Less call, otherwise visits the parent at (child minus one)/2, compares child to parent, and swaps in parent-child order before continuing. The branch theorems and one-based ancestor oracle cover the order and consumed decisions. All 2,056 boundaries and 60,000 seeded cases passed. Six controls passed, rejecting the wrong parent formula and a redundant root comparison on three cases each.

The replay used Go 1.27.0 darwin/arm64, with 20,000 scenarios per seed 17, 2718 and 65537. Run `make diff TARGET=container/heap PACKAGE=container/heap SYMBOL=up`. Scope is the registered normal-return callback behavior.

The independent reviewer checked the integrated Down and Init proof additions against this declaration. The executable model, differential driver, and review control match the previously reviewed evidence.

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `4a111295dce414c45a831f79af8ac45b4ffeef694cb4e222777c1872767eb927`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `c4078ff709087b57fb67f098b32fc34b06b503ba3c67393fdcf05a74399149f8`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `a8ff5d51b4a39273091b15e449107ff0c0b36dbe922e8ce50fb6254b2c03a70f`.

I checked the shared-source changes for suffix array Index.Read and the filepath controls. The heap package evidence and shared tooling match the reviewed sources. All seven heap differential checks and seven controls passed again on Go 1.27.0 darwin/arm64, with 42,634 boundaries, 420,000 samples using seeds 17, 2718 and 65537, and 37 reviewer fixtures.

Previous fingerprint `a304f615e60bf3bf04e9372fa01c9121911c80d8bd9c48454757614c711d8cc2`

I checked the shared-source changes for the ZIP package-level decompressor, URL UnmarshalBinary and filepath controls. The heap package evidence and shared tooling match the reviewed sources. All seven heap differential checks and seven controls passed again on Go 1.27.0 darwin/arm64, with 42,634 boundaries, 420,000 samples using seeds 17, 2718 and 65537, and 37 reviewer fixtures.

Previous fingerprint `effc968435b53c921cf1d70aac7eccf32e967562caf56feaec13534f13ed589c`

I checked the shared-source changes for the ZIP decompressor lookup and package-level URL join. The heap package evidence and shared tooling match the reviewed sources. All seven heap differential checks and seven controls passed again on Go 1.27.0 darwin/arm64, with 42,634 boundaries, 420,000 samples using seeds 17, 2718 and 65537, and 37 reviewer fixtures.

Previous fingerprint `b99a17745d5c01072b1673f4a9a6e10d66db5f69f69f99fe817f495d9459767f`

I rechecked the shared-source changes for the URL joins and ZIP raw sections. The heap and shared check code is unchanged. All seven heap differential checks and seven controls passed again on Go 1.27.0 darwin/arm64, including 42,634 boundary cases, 420,000 sampled cases with seeds 17, 2718 and 65537, and 37 reviewer fixtures.

Previous fingerprint `d37d12fd79c1d6bab36e03a5acceeef59b03cf130c43c671d0445a3c886fd2dd`

The shared fingerprint includes the integrated ZIP offset and URL path-resolution changes. I checked that the heap models, Lean executable sources, Go drivers, controls, check helpers and pinned toolchains match the last review. The Lake configuration adds the URL executable. All seven heap differential checks and seven controls passed again on Go 1.27.0 darwin/arm64, including 42,634 boundary cases, 420,000 sampled cases with seeds 17, 2718 and 65537, and 37 reviewer fixtures.

Previous fingerprint `1e9df66ae4b19a67cca62bd48e5e49d10807000a6efcbd11f63db6ab5fe8f94d`

The shared fingerprint changed after the ZIP, suffix array and URL submissions. I compared the heap models, executable sources, drivers, controls and shared Go check helpers with the reviewed versions. Their contents match. The Lake changes add ZIP and suffix array executables. I replayed all seven heap differential checks and all seven controls on Go 1.27.0 darwin/arm64. The 42,634 boundary cases, 420,000 samples across seeds 17, 2718 and 65537, and 37 reviewer fixtures passed.

Previous fingerprint `6bb6740b77a3419ff2c90fa06f8c52891fc8c481fafa7b00ec27a594766fb246`

I checked that Go truncates the root parent calculation to zero and terminates before Less, matching the explicit root check in Lean. The alternative parent formula and late root check each failed three of six fixtures.

I reran `make diff TARGET=container/heap` with Go 1.27.0 on darwin/arm64. All seven differential checks and seven reviewer controls passed.

Superseded Evidence SHA-256: `559a5aaa7dc9a81a1f6872c3be5a9ead554769309feb961be3f730d986bd6912`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59d7c8f8fda1280e6bb24e418b400d32b1e235aaed4599bcb48ef0f3cd6c8a3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a47e65ca0083a82a788c34edb76c76888f88b966bc9ca13bee640a33441874e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31f490df56feaeccb2621753fcf05353d4d72281f11e3cac3660a7860912c665`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a15f3c3a160a296e5aea130321df4edd0ebb624cd312aaa3f25a1a0a70c1538a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ba0023dc744772468bfed56be96eab490b20623b0baca18d05e3237c8879a72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `930e8ba8555b0bd7d8ef504c3d058c0baf27117cd76286d3c332eb0920d57701`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa2172c09a9e9d01f79dcda01de75561122c9de5f1c4eb9ab42628cd594a53bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c988843dfab7b456656f0556171a8f8d31dd960da4458028213622d7bfa1b20a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4c33a7fa6d74c7836d196d1ad2965fddf28d487018cd7fe1774b30fc0bfe179`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2272c56453a3e6094c77d42018a1898c5a97edb4a99ff134a425d18c0d0d27e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `778a9a99409086c45087d6a16599e11f3ac582716b97cd31515a144223bc7003`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0be661a38791fcda8894b9fed6029d702311af6cb8a7d55e44a93121820c7683`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f70d30da76e7f10ec52abe876c00f58891d06c0cd5e7beda66940b8e17477ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26ec3038ad947e97440ca569139a442d4fc458775f2ef4861b3a06a2405d7846`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6debf9b2320f66cc8a33adb7953739b2d970dee6cac3534948a7deee16b69b8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a1da0f1947817877a3eb968d464e6f4448de0c2ba3a211b8defa5b360e07e92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d054b9035b9ad4454879c73851f1003dd29e4b0e9ead1584db6acbe7a0df49da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ecfb8c47a63a0b76ce6c94073442244371792646d87c1be7f53be41c426afd33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08f1f503a59118864fa852f8babc9f2a72bc4f5d8d83f6058ef6d37f9d42ea7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21265cf92b90cf94221bf4a6f721cedbc67b9cdd06620b330becb4cffb386e79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b46741d84ceecac9e0f609adaab646890c93a254bcfa79fce1c99c1ef82a0d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42d2dab3fe53c3bc352e20a54c7be4f984ec79c2ecd22a86b15ed6cca0884c46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cea290177c31f12acef73578ccc04b4f557d4f82159ffd8a71ca979cc7ea5031`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a19be90a7f47d4f2422d082a1c8ab22c4c9fc771e81388c9dbdfb45aeb898d3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96215419f47c18e4b782d4c89eaf83d806a482f09a2d33fb3f57fc0ba2f3faf6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67f52d6a77565488f5e2f4d050795e152556a98fe7b1633a485fe2b84f9196d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c7ca8a50a7a62e31af42535695174d53991f79c7008435ba84b47f84f3e3eca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63ec27f425c446c24f85523269036f0f7da0ca4c9524d333df93eebbcac0ea53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16ee2b7db55232c2fccebcf61166d96b289c8f3370d8ee3f415071d4f996d0ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fea4afcd187883e52d5b157c19be506f2e95779d44dc54980d2b984741d139f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df310a9f5f4e27039da4b9d6e50143f3bd920d496300921f75940ef970ad75c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c658242977aa32c966c7660e898950170613dddddce7868bfeee28f91e820062`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7faea379295ebe499d3a56c1417570d470a64461c2f443f983a0e563388c4349`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42802ed628041ab94bd541c59cca9c68bab7d3d805bcffde03fc394c28028b60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9509f45f6f8ab10496310d6212a2b1e8d9a61ee1da3a414831f280c01ad51b5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6cd8b81c707400c9a72644e88b613b6ae9b8b4ae00dee837f3203fd80c2214c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26b0b8288dc90b7c7001fa12dc613b0bef364c7c34f229826a61d3e2ba7dbfef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc8cab9cfdc0441652689357b95ddc4a016bd9017105c791c361a2fa5acab845`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5625cd6c6b641a6cb2f22a91c3c35c9c42f9fc6b604f80c4ba3eb340ffdab9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78238a29614ec0d4d5dfbfa6d555a47838b15190bbc318f9b66f2c00048a3261`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `283e02f9e75cce00c0073b3ed9e824ac846dfbee0bca15c9b1f14608f478d0da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `467546836a177997cbe931b4cf14cdccd87bc08ebdb1cc4ed35adaaf0e854cf0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5184e41d576041da0ea2b75c6a080e8ea8db0310f840486dacce800c425fd852`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4eddba95a703139c45d8ec737fe481acd8592dc98b4a6035c07eb5e2b41ef83a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa28f325a9f8672fe1067df1dd30fe59c067710ba6a170b109425e44955e15d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62c3313336e16787184a66a1f1b3586fc13f659063181b3b3ceb6a0a64d39d89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d8e81eae08bb657643aa54c3cf9321cf0fae484701f4a0e7352707a2b0b262c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `853646287d67928e33ef56e0305bc9534b4a8aee2740ed67b225456b83a6ee90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cc5fee0a814c0e2f1e761bfe11b42d3b5a8568c6f3960abed72f8d6da5a8fd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b349530203064548aedf3aef9595804114a1852a8f70d2343b36bd17e6d17a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `453e3030cd07e1558658ae40912a2474d14c759e17ae6135ddfbc71bc720f17c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01fc905c0bdc23ffa880570434e5f665e47e531c55bf115e28216cb90a68f315`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cd95be930442d8f51308d586433b3a0403d09bf77c13b524ddba0d3dedc71de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `911d47684d5760229fa53d2b1005f5c6053c7b5307c7770ecbaeac369972325b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c29bd46b8c4f0bd3e9825205736e244c756fae378c6ae1c8e8dcab3ca49203c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bcbc4ae75fc2fe8766c6aa4eb4d48a419e5cfc591c3cf38f6902349bfb784970`.

The pinned helper computes the parent as `(child-1)/2` and checks for the root before invoking the comparator. A false `Less(child,parent)` terminates the helper. A true response emits `Swap(parent,child)` and repeats from the parent. For nonnegative native indices the signed division gives parent zero at child zero and agrees with the model on positive children. Lean proves the root, stop, and swap steps. Callback traces and normal scripted returns are in scope. Callback panics, arbitrary side effects, and negative indices are outside scope. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/container/heap/heap.go#L89-L98) · [Lean model](../../../../lean/GoLean/Container/Heap/Up.lean)

The pinned same-package overlay and compiled Lean model agreed with an independent one-based ancestor oracle on 2,056 boundaries and 60,000 samples with seeds 17, 2718, and 65537. This includes native MaxInt. [Differential comparison](../../../../difftest/container/heap/up/check.go)

Pinned Go passed all six reviewer fixtures. Using `child/2` and comparing before checking for the root each failed three. The fixtures verify exact argument order and stop points, and the observer rejects calls to unrelated heap methods. [Reviewer control](../../../../difftest/container/heap/up/review/main.go)

```sh
make verify TARGET=container/heap
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run difftest/container/heap/up/review/main.go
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

The pinned Go and compiled Lean comparison passed 2,056 boundaries and 20,000 each from seeds 17, 2718 and 65537 on darwin/arm64. Six reviewer fixtures passed. Replacing the ancestor formula with child divided by two and comparing before checking for the root each changed three fixtures. The wrong parent formula also failed the Lean stop and swap proofs. [Comparison](../../../../difftest/container/heap/up/check.go) · [Reviewer control](../../../../difftest/container/heap/up/review/main.go)
