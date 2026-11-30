# Independent review of `go/types.NewVar`

**Verdict: FAITHFUL**

Reviewed author commit `f0de01f` against Go 1.27.0 `src/go/types/object.go`. Delegates with PackageVar kind and preserves the constructor metadata and fresh identity.

Pinned native and Lean matched 1,536 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal fixtures matched both. The control detected selecting ParamVar in 4 fixtures. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/variable-state/review` after building `godiff-go-types-variable-state`.

Lean uses abstract pointer and type identity tokens. Native compares the actual constructor and origin pointers, exact type interfaces including typed nil, raw names and nil outcomes.

Evidence SHA-256: `e3a7d56f11680cc59f46bdeb308b9cc30b52de03d0458e8e34ea40d31533c462`

The current Go 1.27.0 darwin/arm64 replay passed 61,536 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [4, 4, 4, 2, 4, 3, 3, 3, 3, 3, 3]. The direct overlay distinguishes raw kind values, allocated pointer identity, embedded flags and origin fallback.

Previous fingerprint `350745a0eb23e852964aeab018e634985bbad2c7102d1638bbe081c324b4a11d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09b63c039f217f3d3ee6070b90aadf7ffcaea66627849429740091b9fa354340`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3c2ed3a4c65f9ccd41bd7b965a0247052589ec6be4dc46cc6edde7a0b0aa8fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35d9e8b588b856d076ad8e6ba8c743039ff0ec57078cf20e3f991e6769f824c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf83409a318c99c8d8611cb6c83575878312f9a38ce7893cb814ecc423423369`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf1a68f745622cc4d9e304bd92b118b50d6f174330f7f6ad80f011bb82785886`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b3f521be588aa15865ae05f9ce6d118cc3b061187ae0a97592b5d8e1487af22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e5ec58f3ccefe66a0c6d24256eefc14099d95152a4e67d418995165cdb7a359`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `120556a2398541aeddaf0f0ce4821f77519fc5df0f6aa5d7b5aab4f5ee33714b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f1003b15c72261e03091bd6d65848e62f0c64d6d255b08c26911842d177a1e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6c4777825675e3f8249a37022c9aeb3202cd8e74ec6c431bea58c4f0922a4bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a035ad891ccd27ecfd368c1859658f407eed35cca556ed7e9983d787ef75b8ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59f847ff66e866b35d5d498dc965e347604eda55f41de6566d257691fde00655`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0c1fce1c7eecd2bd1dcd5f9cd043689dcc456abf67bceba9d83715d63a58b15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fec37d139c819d6be56030dfde412fed4895afbb4049ea2b07dda2ed7e4a090`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d037ab4c6aeced73fff5e4744ec1c579b69e7970d6ab41e936f03d40e08edab1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa8f0f86dc0ac6732e9ef8b2fd01aa25b92c055dad14aaca2e624587aa8e1488`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34ad407b8adb932c82671a0080c43d9e99b794fb79a1cee3072ddfe3f44dfaa8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa56a97d114b4f2ff7891bb1705da2c3ad66e269169f8aa5046bc08ac35e4b43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbb38015bc0635fcc7067d4c7ecf774966839c1496601a90e23eda36e6e2b28d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ec648bbfbdf3aa8677f0f13c4db7c71cbb8d691d235babbd1dc58e21794a308`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9903d8308a27f428c89e534694abaf42f92cc7d5bc3e9cff1cfb00c1c62b9dda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0de9d79175b4f100004f023480fbe3a17188a9cb0994889f11397586c2d9bb20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `abcb2f6fbb766e1643ca72d8264aa00afb95d2fb5f1d65805700b51102ec584c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86b1caa9c03474722ec23fc627eafe30f0384412988c5429670995f0a71daff0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7ff840931df630f48246b65e59817086596e6f95aec0cedde81333f8aa3b57b`.
