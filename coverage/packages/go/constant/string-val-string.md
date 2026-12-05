# Independent review of `go/constant.stringVal.string`

**Verdict: FAITHFUL**

Reviewed author commit `cf7c39d` against Go 1.27.0 `src/go/constant/value.go`. Flattens raw bytes in leaf order, writes the flattened root and drops its child links. Nonroot nodes retain their exact state. Nil receiver faults.

Pinned Go and Lean matched 500 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Seven independent literal fixtures agreed in both implementations. The control found 3 disagreement(s) when returning a lazy uncached root. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/string-values/review` after building `godiff-go-constant-string-values`.

The scope covers sequential acyclic trees and shared subtrees, with representable byte counts. Native snapshots check immutable descendants and exact root rewrites. The model abstracts synchronization and takes the formatted argument as an input for wrong-kind errors.

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/StringValues.lean) · [Comparison](../../../../difftest/go/constant/string-values/check.go)

Evidence SHA-256: `73bc6379ba02f4c3d1c65025ff8ec4f35ddecba66586561ab873a314d4cfe238`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `123c01fc766f1e037467aafe3d457f2234605c4e6d5155d011f4f96ea4c7c7dc`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `cefc8d8a8ac1e916484e369c546f21bf98b457dee85bdde47457cb5b85cc8364`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `1231d4e9aca37cca4a582423682c61c96ea49e3b2b0d84be6425534b6c1d20cc`.

The pinned helper collects leaves in reverse order and reverses them before joining. Lean models the returned bytes and leaf replacement, and the overlay snapshots descendants to check that only the root caches the result.

The current replay passed 500 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 7 fixed reviewer fixtures passed against Go and Lean. Omitting the root cache changed three controls.

Previous fingerprint `9f335c314de7d5c38ccd97ce8d5dc4a7e8427745706ec386c65a62bf3eb72fea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce26bd727ebd33bf8c9e032b6284ac85e89ccec6b1296dcee862d9e787f3a57e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8ea554813b724f67deb13c1a98198898b9171692c015ce9aa006a823d60ae97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84bf6256e4b7102695ca3fbeb7fc585b19296bddb776e6ec51e9166648d99f00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4edb1a6abc81ec62a33aaace666befe590b294f4cdf707670d9d572cde0d6ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5db0d7991a8a81ce14d1ffe12759d0374e0141083603963150533baf57ce6ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80553c6bf1a235f6d6f75b149e3180764cf8e0056096cbae6cac93abed4fd59f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a4c45bcb980cd2aed5dc801d89dd678290221438c46638761d78e0ca77a7cb3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58265d7c561f7915464501fc5e1f723445926224178f2c69479482834ceff5d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76f8db02a7ab735e99c0d7bfc0d6752805dfec8c183bf9b424a84b10470353b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfbccd3ea69a7192ed1c519fca2ca9bd22cf21dfab97d48ece4bf523780e100a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `955fcbb8fbae591d5dfeb05243b0634f824982d775be72ebdf787a8922a8bfa2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `169dd4eaf0e5ab5451746d731a51902a3801f9e885f6cf296e71331bbfa75cb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c934fd52ca7f838293af6d0d6d4ee881d273c09b06b7fbb4cbf3f14a2561131`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13bf1e42469ab27448f814b79115f266b90c18d850697d3b8848f7a001aa2994`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b5c202ea990c9d88cbe6a61947ad93438dd3381a6b535cfb4bc63cef5b3a3c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4916ea0a944955e2c9fac9c1998362498291fd1e08ad22ee9bc9a55a7be4caf4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bddcdb18479413d1c67d01fe250518b94290c94c90b79514460725e1b328ce69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08cf5f9828b804880fcae1939fc07022823787b04b1d331789ff3501e89779e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a55813daf17010303e79a7833486d80ba68f578c02af74aaae24ace5a9673172`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22e48172561f74d31552b8f83b319667d8c4923522ef4d15f56305bfbf920b1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c710d4263c47d161868b31cd7a0c9bfdee1d9132fc7a6d8ba8c9b71662be62b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `784718b38994eb3e88d6067234bc291cf30b89194992d5626a61af17e4490c1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01a5e36e3d4ad900c83bf26fa37d6173f4f36a2c57a78430203b61e664db5904`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc74479363786ebe3ed465144680f08d0c201b28be11aebe66d7f4ede89b941c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d46a6564ac462920b2875129fa02660789ac63509a3472df691b30b7b5548ed`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
