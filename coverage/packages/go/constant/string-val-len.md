# Independent review of `go/constant.stringVal.len`

**Verdict: FAITHFUL**

Reviewed author commit `cf7c39d` against Go 1.27.0 `src/go/constant/value.go`. Counts raw bytes without flattening or altering any reachable tree node. Both appearances of a shared subtree contribute to the count. Nil receiver faults.

Pinned Go and Lean matched 500 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Seven independent literal fixtures agreed in both implementations. The control found 1 disagreement(s) when counting a shared subtree only once. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/string-values/review` after building `godiff-go-constant-string-values`.

The scope covers sequential acyclic trees and shared subtrees, with representable byte counts. Native snapshots check immutable descendants and exact root rewrites. The model abstracts synchronization and takes the formatted argument as an input for wrong-kind errors.

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/StringValues.lean) · [Comparison](../../../../difftest/go/constant/string-values/check.go)

Evidence SHA-256: `febb477642bcf32970ecc7ea307108375b8dcc34dd824d95bad3cdfd1954036d`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `292b1e3284d5c7ef9ace3420f989c85d1aba49f800f2d538f644b42ff867e81c`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `b2a2a1b9db25472453cdd09148416754b29e9177531e09db9d0a9f7904857593`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `3f47e89fa41ffb35f6a74fe08a25cb986463c40e482adf1b8a7947aa38ca64f7`.

Length adds both child byte lengths for a lazy tree and is the byte length of the leaf otherwise. The Go fixture snapshots all nodes around the method to check that it leaves the tree intact.

The current replay passed 500 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 7 fixed reviewer fixtures passed against Go and Lean. Counting a shared pair only once changed one control.

Previous fingerprint `80eb0290d4322139783ccd3de4a522e92f8c1c8d6b4263391cbcc88f87324f0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee552935561b37eea2d3c80725d401606f47cba5bce3c2a4ce9ae3908255076a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65002c6d779aedfc10d88bcfc328def8e0bf172705eef16342a752dc00c00af5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f0f57d400f5b2a41dfe38bc098e2ef3c3ce3d8c9936892fe284b1f16639f59d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c66bbf8e5cea27d4a9a9dc1af04f2825a997eb2621fd698e8523653928e4ed2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `960a45af3fc3875d381450ccf4413908bcf3104513b54dd39f4a56ca01bed8dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58a22fc9d16d0af54372fdbb4afcf2f61230b9c3883b945d655a0bbb29bb9756`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `020a5cff0ec03ce915082d43e55d57b5323f17172cf4542d6c09840b9fb69ef3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70311fdefd714f00160d271f5c0d659e43f08b675140814458c0be845aa9971c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73223255f5f1035b1bb86c9f8c6afe78bcd93cc9382b4702b075c71200d2451f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f8fb6a9b54718f46f34819dceeee231b91356d77010abfca0fb6d1c0bea1c0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48f45e172edd1ef4f480a5416f19eaaf0e381f0ce01d4254ae45830d4475065a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da8ee19380a193919f0aa831b7b976ab1c643d8a222a8c2f9c71dd4a7447ce9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16d28e80886da2a8fbed333e8d4ac527f87507bc985e3f78e4113f8aaa634aca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4df690ae47040050daf839c229d5b403d1d0c3ea4b6be0a564b5ab3476d16d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81a5e78228693ce8b7dd1017c1fb32b34929a8d5c4d8bbb225802af7224970cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acf51d1c4a4ceb15b4531e68b348cee8efbec5e8536199633676bdc254ef8eea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5ed2b8587b8e6def5097c38926e986850b438a11bfe68f141d77a4ef75a042d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4596e867915defcec1f0b0edad88719397d06865e2b304c2a1b25880ed186b03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e2b99a226fdba97ad4c36698f6c2f68b83852ec7c95452d6646cbc5b28f6c25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9107a7fabd9bf9abcdbf4ba0dbfe174903b535679712127e2f3b8b7674fd9f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6fe42d81a8d1497558cfa05a343e343aadf2b9d3c368fc1cc5c5d4cd8c792ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88375302cbd0852657f1e2c5d82d20d8835157025b54d3018e4d11850efe755e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53be42e86590a693b94bbcdb45333d7faf70f7e9b5df552eaa3528c479566989`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c212150e41fabaf58f843f70a277dfa2ba50efaa5cf1772f38c9ed77f1ef13f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d794241c39ba2c37b60a45e518a884d6f385ff1362a1e16b293757b44777d85`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
