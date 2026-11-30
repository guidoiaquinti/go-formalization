# Independent review of `go/types.NewChan`

**Verdict: FAITHFUL**

Evidence SHA-256: `05bfbaf44333d2e770e9f0b82132428034e5ca5176110afafc2ee10ee3fac74e`

The current Go 1.27.0 darwin/arm64 replay passed 61,008 Go and Lean rows across seeds 17, 2718 and 65537. Five fixed controls passed and rejected twelve altered outcomes. The differential checks exact field and identity projections for nil, zero and constructed receivers.

Previous fingerprint `a9d84dce588ccce1fae73b206de27bb115e73affb80229390414f56be1fdd77e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e70e6de4624fbe0bfc6be6413f8b3e417681747147e69fef5ccac2dec53718d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8571fb856b798b3c30001de3d9ab0503d35ebf21c483e9a30698aa9de780dfe4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `253482eefed82a9810f2a256267ee83b28943b2e632f2c6273236e72290d2a45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c3cf68319f075041724f994882bb718475a45e45a759a7bf209400a082e0976`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61d5d3f4dbaf35a791bf867217ae4c94100482d54ac62721b6fa7692edc9dde6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6527d03f22cde561b8f100e759dbb977613b517060e3f3c6f65f314b966a4d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21094291da2baf050a051da8ef5cb9c25bdfce8753afe9c08ee9a0ac85333311`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d05c9a4236a85410a187371836929cda98653e64ee8d767fed467e0765941a23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e3e98e6e9e44927797e528543aa5b55e4680f1ac97a40e695758efd2c832341`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30142c2c7a5cf3edb67fe315454d505b48cf2dca8f44ea4e97cc5d9f294c215d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f3b144d1cf8b11c77f5748a2f217b405c8c24df52d0d11bbb34df391daab7c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e777460b6d9971d7a4bcab5d6a473a7c6ea535c6e12c659a88592fd921e0067`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2040ee72ac8c9a94138d4747794923af7d928b8d20b0d671e4a8672263cc15f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f811b72383ff0574accf561dd1c2e7622dbf71500a533ad0a49b7e377b8a35c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30cdde967ce115b287b8566f24d8571b3718099cc333e0e9d77b362ef7d3f90e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a824bc07e107cad171f4b9759953afdb3c0814b1896eb356369e74cdff818bd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb3ffd39ac60e5492456f1a53a252b8811bb1349ca70d538bff39c997481aa5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `010f0d5ed1fa4709d0736f51c972479da38baabcec5e30454ba8f0faeac36169`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57e607d42f7c989309b4e9c89a870b5460edd08aaa795b356af4abe7dd1c18b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1504fb901d77a46965f3aaae30831b205b804ca8a35dfcbb672f214eb7ce8cce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9df44c14c9701487b2f5a827332f47f31a1f10a3fec2da274463c899b5dc6ecc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `deb39e6105105acec3752475e41360eeea22e48b39ae9fa7c650792f0ca09433`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bb8b5e402819996cf9e818e50b404eff85fa6851f907af34e56a72a4e39d003`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `194f0f45cd3ca8efe6370528b88fda923bd93b756bcbfd2a7a2e46d6a4a886ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c816ea0b39cef27bae6b2ae7b0b90072b85a1e02aefacede71f3bd16b3ac0d5b`.

Preserves the supplied direction and element interface, including raw negative direction and typed nil elements. Two native constructions return distinct objects. Pinned Go and Lean agreed on 61,008 observations, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../lean/GoLean/Go/Types/ArrayChan.lean) · [Comparison](../../../difftest/go/types/array-chan/check.go)

The independent command `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/array-chan/review` passed five native and Lean fixtures and rejected 12 altered results across the group. The native fixtures check object identity. Lean represents identities by symbols and models the signed native width. The host replay used darwin/arm64. [Reviewer control](../../../difftest/go/types/array-chan/review/main.go)
