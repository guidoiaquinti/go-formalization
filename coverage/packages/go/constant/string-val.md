# Independent review of `go/constant.StringVal`

**Verdict: FAITHFUL**

Reviewed author commit `cf7c39d` against Go 1.27.0 `src/go/constant/value.go`. Flattens and caches a string root, returns empty for Unknown and preserves wrong-kind panic text. A typed nil string faults separately.

Pinned Go and Lean matched 500 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Seven independent literal fixtures agreed in both implementations. The control found 2 disagreement(s) when omitting lazy string caching. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/string-values/review` after building `godiff-go-constant-string-values`.

The scope covers sequential acyclic trees and shared subtrees, with representable byte counts. Native snapshots check immutable descendants and exact root rewrites. The model abstracts synchronization and takes the formatted argument as an input for wrong-kind errors.

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/StringValues.lean) · [Comparison](../../../../difftest/go/constant/string-values/check.go)

Evidence SHA-256: `03c1f842da49130389e5752ef7f819f68b1d82afe39170ab506f5f6878f565f4`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `4fcf595b5d5c890823140b8f5fb83f91d2da15f9e63b66f8d8840e5dc977df73`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `ceca8843cea9e7f283c562753bd6c9d6fbee31b09554d7440b5c426c4e5a34a7`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `32f368f8c7d9e6865a7954ff5e185d4d4369b7cd9f8c2bc3cdbbbf60413ce651`.

The dispatcher delegates to the caching string method and returns an empty value for Unknown. The overlay checks nil and typed nil, exact wrong-type suffixes and the cached root.

The current replay passed 500 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 7 fixed reviewer fixtures passed against Go and Lean. Skipping the cache changed two controls.

Previous fingerprint `2b32b8a5f6afc258ec47fbc744714fb0cdd34dddbac0232ffb3fb38291abe5c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ac51c831b1f9832191147fa4f772cb4f8c381459082ff1f3a80a85b4616aba8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3a1ebe857a8fec29851962b41275ac996c844b934d16a3ca9f14ed99fbf1c2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8170bc388d832d9fe553e7216ce071574420f57427edba18e2b3cf252714e1d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccdb50c85ef41e661004a8e13dcef17b6a0e64306f18f55ddb609272eef77a49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83b746cfc20a75625116b192a3e52acd825b8e971bfe9aaf28c6ad8c55b2c781`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9da019cbb1aabc9432207fd198dd4638a71a66ec08d0b3a99e8e6654510688b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `875b5a051de0b67745bdfbdfc4eac066db4e3c5de0a6d02217b02144134890db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97db943a9e01f4b7ad04d8d701e0bd72ecd8b86d60239af210fded761f1e0808`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `999c5ade4358328d660670ad75d3c2e11729940e88371162264bdf72918caa84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99f71e779feec71a3893f9d54e3bc868c251a4b43ed27d4f1a0b732dbfa7c624`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5d6afe2d3267c49ca29fc966fb5d1736cb1a3b9be148a48b238224f198a9e07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cb8e9550b8f5cb761889557202a78165761336e5fe7e301f1af4ad49fb5bfa4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `722e607f1bb5672def49834ccdf00cf4ece4d654be80d9ecb3b06157fef51879`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26b45055ecc348e1f3137d9e7ef72ab3adc7b4d16a47a45090a68463ede0f888`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e36f1478152795f0378962137618e29d93ee1941a7ae4ae8e8e0e341bacf5a0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87ed081bed5d3446a950601001ba4e4275e76203562168a1bdd04ed7114ba6ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `875c8f56ab78d8c61e6616d881d2f06619e014539d6de2f22fafeb053147b1bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbd34fd967e8af05cea2b7f6dd306ccdd1fd0afc9c42dc6a055fef86292de90e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72fb1bcca1d9becb1259fea3d374b5745c0911a52dafcf13a020478694d8039f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1129cdf6652a550f2852b038cd0e0ae0ff96da87f5de59e10cfaf09f0d7e3f1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a774b06556144813cd9fbe3d2a735497a35584aa658e4c21413f8925af2e75c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95806377697a0fc64fa9014ec18edd88a8a26d47527442b0b7af060ff81e4886`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb35ca0c936cae646b2f63760341b11a86b003ece884a7b1a11a2c9ee17ef304`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `898a2b9346e9151805bf4e1a34fc6a878a6940624449c2d83daa621cfe9a2d48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a26576a3de80be2a88008163efef0b7e1c207d1fcd5caf77ddb787bac7ccc36`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
