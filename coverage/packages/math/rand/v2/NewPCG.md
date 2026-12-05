# Independent review of `math/rand/v2.NewPCG`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/PCG.lean) · [Comparison](../../../../../difftest/math/rand/v2/pcg/check.go)

Evidence SHA-256: `c9eab2975e561c6b189fa63b86da8ab6b803a19e076a10d8ce5c0f67a9402550`

## Independent review, 2026-11-28

Go initializes the two state words in seed argument order. Lean proves both field assignments. The direct overlay observes the new state, and exchanging the high and low seed words fails all seven controls. The comparison covers 8,450 boundaries and 60,000 samples.

The registered differential and strengthened reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The preceding digest was `eb685e38b880586798bb2f6afc0b31d22e31c9a62f6e678c67cb372cab596e22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cb071ae4e1b0a809f33a953dced09fcf36f7cc39c6c3b94428f5c129c25799b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9b0722a947af10bab349ba0a8599900d2ebfaa860d0ab121b3d36c91cef397f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a06b92a82769d048661f87850e605fb871fe7be59fe8e5a2aa1dd79c89fd3a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `914e38a1a5e870730d49a4611133de21e055c5f0e7e13c0c61a4a20143585f3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ba2e71b82d4b88fc10d8c34066514ec1dd96ed81e86f111e2f64155a1f0c4aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a841497561c52fbbc85902e9ad2d3e6d3c9fab6c8009f1a8fbe1e98386459969`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89606ea31d5909ffbb8e4dd9e1d1778795d410379fbdeb3602a1d9a0b4d7481b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b567da137aca0749a40ce44d52b0551c95334b87562f5b46151333884b818fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4602f38c7936a5ff9b11e7a0ede3e98c4eb5ed32335c756a38387793bdb1e026`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3365bc37da07a1064d69fbd781b8199172bb7e0f9dcba7dd0450afe5b8fe612`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d25bbc2e08e1fd53a296130a14bb1d58329fe43febd94c24c163bb236e33231`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eecd380c974e6040fc6dec41d18b4a52bb16f1f63d8c43cf6918596b66af9fb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8d502f275e4b4874a85039e210f5f9ee87097ca24eba71748bd0f6d54ba6961`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f51cd1763ad3db783bc7ab368edd4c36241f34840277c3e3b38ccbda873d53a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d54a9cb21d45622df5608f054d6e54d400113b24a4ad21edf7a605977236a010`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `722b9ceccb9a1e2c0554c01badcf3ff29101a92fd6fcfa7440a72fddab6cdc10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c041dd1e754cf4996d5f2872ec4d6a6660f2fb36e7403c18e5b2c0f7b3ff89a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bb75729b233078b2ed3710ed1c1c34b72ace7cf01328e64ed34e1bd28190224`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15a48b24b6947f11f20fddc525b77aa3e80661031c9ede4cfbaf3474b5beaa46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c94a427d3bdc6089b99f903a8bfa781e3f0f5ae348525231db6106d6980e10f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `782299206e7a597399e5c37573ae59aed57392397984a590c22785f12d79d1c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21acfb05bd007917243bca5e4901e1e1f33fefea78b7195813b956ab0226699e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e6263eb88be933896acc859669a181851bd65c422f1be997c375464c0574566`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2aa5046964bef170b2eb856a3cc49c486ce70b4d55abf04452c9834c65269cc7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a3a039a01a81888c895371c228947fdf4930f5e633ecfe772d7fc6fb72d306f`.

Construction stores both seed words in order, including high bits. The model and pinned private state read agree. The pinned replay passed all 68,450 author fixtures, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../../lean/GoLean/Math/RandV2/PCG.lean) · [Comparison](../../../../difftest/math/rand/v2/pcg/check.go)

Seven independent native and Lean cases passed, including a deliberate low-limb carry, exact capacity transitions, and valid and malformed wire encodings. Exact allocator capacity is outside the append claim. [Reviewer control](../../../../difftest/math/rand/v2/pcg/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
