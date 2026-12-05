# Independent review of `time.dataIO.big8`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/DataReader.lean) · [Comparison](../../../difftest/time/data-reader/check.go)

Evidence SHA-256: `97e3acd88945361768b7e570294822242f249bce8bb08b7e2099ea3da5eedb94`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d3d7b5b9b365327fa61ef250ff06485c0c3545de9487b1ae9e587288e6e1147`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f0715a5597daf7d769897e065e0ba346d0e4681bf07c395068747aeadd9d2d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42f293ef0da2a5ef1b671d7cab08cf4533d30f41b6f94e207ec20ffe965a5f0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e27b204e3b9876eb30b09120c93c1044773e68818e21e8d8110cbc62bda4e49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b983215b15b30b001b66582e84e051ff74478cb0878bbbb0be04b52d62578b98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcddfe24f0efd8ba20635948f6cb87f631710ac0c13e1052e46bc7e5a096419f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e2d57ebb3ad33a80d3bd9908064d8012edf9c25303000773566669f4aacd75d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b377adca8eb6c01170b13429ea128547d6c011b77f03b8ea9e406e8df48cf75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ddeed6e08d97e47cc26bf80518680943bd8259daf6d3b31874720c1fe51b666`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a920a1bbf8af0400ee886ba5d94de1412a4b4b14df96fac1351c3e7d81c630c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c6089874aef8f771bf97fb644b564df74a8dcfeed472d1ec85e3b68bb1120d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32281e6a05d78cf0629769d9ee90885ce4d6a0a133cb0536db742908b88390dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1919c79c6588c9af14609011ee82355e965b0aa3471ebb7a03b9ed0a2b52166c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34a3759420e8a6b0ea875f7bd08e093c3792434a76382014450e2b5eaffc97b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e22beea80977887031def7b025318e06e86c8f5b552f71740b2791b2c25b5dca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2e9a7554821eab1431b295b6b5bea1aa9c13673bf49d843ae35a094649b1226`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb06a098540c87ae30b2f5129c64aaf44d57ea38d79e37330e4e1d7c9b7e225f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee001ce91427c5871d3d50be6a3129910591c0c223b750395f5a4939a4b859d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e23bba2e03a3aee30dbf06d5a5ccbea5305f5c29f84bd90968227ab9c360989`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66fb2752e4a82fec076a2342c36351e7bd7b8e2696d7a243f1f61230b2083a6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97a77736dd7bafb75674c1817386c617c59ee3cec049e542f0c7a687568e3e46`.

Reads two big-endian words as one 64-bit value, retaining the cursor state on truncation. I checked native nil and empty slice handling, negative-count bounds panic before mutation, consumption on successful reads and sticky failure on short reads. Integer assembly uses the documented byte order, and string rendering preserves raw bytes through the first NUL or across the entire filename as applicable.

Pinned Go 1.27.0 and compiled Lean agree on 23,040 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Four independent literal fixtures exercise a preexisting error on successful reads, a short second big4 read, a negative count, nil versus empty, and signed native int conversion. The reviewer checks reject a changed result for each declaration. The claims cover bounded in-memory inputs. File loading is outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/data-reader/review
```

Previous evidence digest: `b001d1e66824d44f8f4206b43b86c95f88959fe3c22e8d617b7e47272cfcd451`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The helper attempts both four-byte reads, combines them in big-endian order only if both succeed and observes the resulting state on truncation. The native control distinguishes success and trailing-half failure. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 23,040 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `47fb95a5a4b9b5d9e7c843bd9f120eb6f911e55b7a9678f048c53f677de559cc`.
