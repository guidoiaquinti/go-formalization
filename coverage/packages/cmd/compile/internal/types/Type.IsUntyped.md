# Independent review of `cmd/compile/internal/types.Type.IsUntyped`

**Verdict: FAITHFUL**

Evidence SHA-256: `9760f3f30368691644a1445b62a1547623b4b9afdb66dfb8ad0ddf1751b9dceb`

The current Go 1.27.0 darwin/arm64 replay passed 16,576 exhaustive finite Go and Lean rows. Twenty fixed controls passed with mutation counts [3, 1, 1, 3, 1, 1, 1, 2]. The memory predicate distinguishes direct singleton identity and the designated tuple or results position, and the other predicates use their stored identity, flag or kind.

Previous fingerprint `606f79fa1684776d7ddaec506d8dffc9fcd97c12c74c03129e10515f44b50dc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23b4c223bf59e0de102780250da17ff867c740e6946d19e1d8cadfcf411baa64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b59b7e1e94925bc7f2fa61203a7041b61a98c0a122fae2ae677611157bbbc458`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52d060333e3f05c683b7c79660c22c59e0a676c4be8f6f55a426821acbdb131a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2455a14b1030f155ea4c2a65eb0571c13cbf8b5bfc71c92bd2d3bd02be08eeb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f150aebd1234b544632c143673772eee489843866756c6bb8d4444a89bad67ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c93a61a73411205bca70beb2f034ab0213f087eb2923f12270285487c7e18f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6da823538427444a5becd81a52ee0aa124cff6c225a60ed8219cfc2af9032a11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b63305e808f10fb4640d0fde1bacbee144f594ce6f8feee58285974a308ddea7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f53e651dc4c9a3f9f515539769ac69d8351d8eee5cf2523a2e86856abf8ca43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40efe06249b8e3029294e901329ef9681dbf2d31366256ccfddc777a28c736be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d9d387f34990c5ddfdfaf556bfb72851c38d8331b83d0935f1ee6a9b9e040e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68bce0da148cdeddd84c46fcaf7bfb5e95555627ff494456a466a4e622cf9135`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `123018252dbf9fedd9ca08673a7cca0d553289240ec44242dd8fa01797da5373`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b33c141b75b628d54da680fbcee6d70c15acb5d1959687fe5eb62321887d2ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c54f049899f9fb96d25e521225af159e2f4cbe46801127b6e5415cd327f487f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcebc6e43c2b4b2a111b582d95a47d88da07613eb1091c9e2c46795f8b53541e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9086438a298516303147ade829b6b7c17d88e9fe29d3ca5849cdb6211007a6ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9da563ce3a9b6b7c3736bd4d5bc02a856a8ffab65a2dcd7f3f94e0f34b3780a`.

Accepts the exact untyped string or boolean singleton or a stored nil or ideal kind. A nil receiver returns false. I checked the distinction between singleton identity, stored kind and explicit SIMD metadata in the pinned methods. A tuple uses only its second element for IsMemory, and the result list uses only its last element. IsUntyped alone accepts nil in this fixture matrix.

Pinned Go 1.27.0, the independent category oracle and compiled Lean agree on all 16,576 rows of the declared finite fixture matrix on darwin/arm64. Twenty independent literal fixtures exercise same-spelling singleton stand-ins, empty results, first versus last result memory, pointer-shaped functions, and typed versus untyped strings. The reviewer checks reject a changed result for each declaration. The claims cover metadata observations on the declared specimen categories. Compiler lowering and generated code are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/types/properties/review
```

Evidence SHA-256: `Evidence SHA-256: `48fafe143d5fcdb06f5d94e12ee80e335d34069a3e886fa7c21c896400b54d36``
