# Independent review of `math/big.Float.SetUint64`

**Verdict: FAITHFUL**

Evidence SHA-256: `31328c648c9846c60f201f4af4b2e3d7d4a126c72a4d30c4e524019b20de8832`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f7e5720b19496a3cd94ed2a3abcaf38ecfc66160a19a66873dd10b4aa77e1301`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `becfcb389e44f80fd180b96eb3810fe891bd483003c285f19196ccb16a741d6a`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `605b0f91b064146adf642ea73a5370763983fcdc87d97a3e8c1284617c2a007e`.

I independently replayed 1,980 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The independent control passed its fixed fixtures. The scoped model, Go check and control match the reviewed files. Previous digest `1f13af776b0e01c817760135bba06020a4b04e5913c43968f47f071d1745c493`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `237084309032dd695084bab986a7b75fc1d398cea93388e298b1f36e9f34c32f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21e8e0020ccdaf3b4887953115edf4d6ac406ad2a3426613b220247760165770`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b62a544f9ca9f73ddeca0235948acbfaeda9b53c77625dde7686e29ae423680`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ce09594918bd0ec373d34857a1d965ff196c513822d3c83b1f0486e1dcf8095`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e7715c81a5caf0baf1919077a419f6945bad9825d217cf2908f671d39374be9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21324a121e6941b0d3187ed8cbb598bb0f07d6fea354cfe60335d84c97354b5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `115d3074f0650e8691fe53ebc73db87d204457120430c278e95e8e9a4eb36388`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad0cabc8694552b878d4e1e88faae716186c5b1eb0cd9bf7f7b07d372091583e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a45e2042b6bacec130f76341ccdc7c9bbef50759317cfa1c2c790ecb56cceeca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42e6c3bb05a9569c05ca2b5c1169cc6650882b418e195b17eaad87e3aff6b991`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51c1e3e1d41581957416ff6ad8b1f958c9235a83269f2e478833af41754b3320`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfd0e5125a0eaacae0bed47ff180d4ca4fb30c8119f62b4c3e172f74991c0e18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f43a9f0aed967e8669937f2741f5a546ad3a065ff29c5cbfb9a4565481938815`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `585f6e03d76152dd99233bca387344e9370ecdaa2bf189e6ffc5b146a372354c`.

Sets an unsigned word, adopting precision 64 if unset and using receiver rounding when needed. I checked the precision defaults and clamp, unsigned versus signed integer interpretation, and signed binary64 cases. SetFloat64 initializes default precision before raising ErrNaN, preserving the previous form, sign, mode, and accuracy. NewFloat reports its own NaN message. The error method returns the raw message.

Pinned Go 1.27.0 and compiled Lean agree on 1,980 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Three independent literal fixtures exercise the precision ceiling, signed zero, the smallest negative binary64 subnormal, minimum int64, the initial precision of a 65-bit integer, and NaN error and receiver state. The reviewer checks reject a changed result for each declaration. The claim covers valid states and bounded input magnitudes. The native host width determines whether the precision request can exceed the clamp ceiling. Backing allocation and malformed receivers are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/math/big/float-construct/review
```

Evidence SHA-256: `Evidence SHA-256: `64163b8aba3e8c7a3c951a016ee4be8c614c22dc5df2f247e483ca28e094a4b1``
