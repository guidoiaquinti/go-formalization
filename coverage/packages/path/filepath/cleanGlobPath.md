# Independent review of `path/filepath.cleanGlobPath`

**Verdict: FAITHFUL**

## Current revalidation

The theorem isolates empty and root input and characterizes removing exactly one trailing byte otherwise. The fixtures include a direct input with a nonseparator final byte. The pinned Go 1.27.0 darwin/arm64 target comparison and reviewer controls passed within the registered scope.

Evidence SHA-256: `28cc5be22f18acaad4751ad641594f21458c2085bcdb1b32fd020043617f2c2f`

Previous evidence digest `b08f041aad40012b2c123c2bd9c086f661a186db07749f9a33c7450601838dbe`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `3c46d4039c2d6de8872e202afa5f43a02a4dea78af17e0a3370297f228f49b70`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `336be3f96cbe5070541e25e0516dbf5af5ca04aa2479b2a7cd521bb16cb2c9c0`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `4476b84929a9fdc9dd1eca2f0290566bb624ea6b402f00585a407e675516443e`.

## Independent review, 2026-11-28

Go returns dot for empty input, preserves one native separator and slices off the final byte otherwise. Lean has matching case theorems for those branches. The native overlay checked 520 boundaries and 60,000 seeded paths. Requiring an actual trailing separator failed four of nine controls and dropping a decoded rune instead of one byte failed one.

The registered differential and reviewer control passed on Go 1.27.0, darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The alternate platform cases use the recorded model or portable oracle profiles.

The preceding evidence digest was `c22b26dcd1dd461869c4e8fb5e27f0e9743bb3266980c1cd61cbb301534f8be8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c8be77279ba4a421ace8bef8040936e01a9486fa56b83eeefa7f60edce8cf6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6b79f8e4cefabe61da44faf6814e547992cd8cbd39c15129c7f4e550fa365ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aad567a48ac2e5b2758ace3796fa2ecebbc874c81024d0a75d17a7fd7dc4c6ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e7d90cb680fcee3471fad3ce1d64b2c32917d44a6bd657da1355d07aa66442b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce23fb3af0321ba738df9daccfd08de8f6aec45cac22d4c575346744534e56aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09ffe4c266c31a8a2e7e8a1652027d1756719f2f0ecffe86f2df0645678f9f0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee6382c44f7236b0f5ba45da852513ac192ba701796d642e32d19ae3534f2f41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9905608912969f9640047d5c087a45276a0a8bce52e6dbd45c69005d2ce970dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c06bdcaeaad6b9261f3de04feb619e53204622a15f700be38b98603be4e7221b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `371bd4589a46ab8caefa9170dbcfa16be609db6fc00ce5eee57f264e7640c035`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `184d86f0186e5b1ff9b5ec44dc6b4151caecc20049266d3cc7d8f8d06fa5612e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b4849f99067e5beefd2acfc39ab88a855883194dfae7ef45351d4b86f2434bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5615df704415ea5792421fdd39760abd189dde533ab8c70dfca8fe050ad8fff9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea8696c7655ef8183dd827273a66e1f68b73e6dbf7321771ca16b1134b703f85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `880cd833a1d4a06f295c8ef17d55f9a6df38c529a6fe2c1e0915271236c3c97b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b827bb271b44a5cea1d03b0cc00482c9d25c8ef1d9019005d05366ae0b6b9b99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `932237aa52006c950dc0321c3a1158f2d600da8ade2b2436d46b5746581d9fc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e455698eb3ba886afde137c1312efce51b8601c1b94d12cb1ff7e8334001e178`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b32706d7f25519426c44529ce5229093a5fd72ea9b61e24b39170d2e337a6101`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ecf42ff361fe2fb1a5c0987a9b8ec51b65cf41007c012acb453423c74382d5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30becd9d225b8a67bb8861909b81446b9e23001ac66343f3ef92d524f3b093ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7873ff4ea48bad3a9ae9c8f4a5f80a4d0047f962e97b40e2f0060c0040eacd03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d44fffe1753a1ae525ac1bd642b310abbf4460435e13f083d03bee4fac5ce74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f9f4609fa085df80d59727e540a81569d7be9432f618a975a39756f28427ebd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af2afdbaed7324e06084a2a91de5c195c8507abd87105aec08aa1e88add7d5f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03fafc315b62af6a8af2767a344feef98f0bc73a74dd1d0ff6c4d8207fdff7f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28c6b50509287a36187c23ed477a240e03267c010700a83f4960521740538b4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6907248f2401742a7eebe524cbb04908ecb52b95a1860535ebf5caf30dd577fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17c22f32d21c9a61b3794db34d51c0cfbb15f79abfca9b044c65ff1e5e7e409d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df7feaba565afbdb3823461d2db1a43155d497bb8d37ffc8a4cc3281d27a2df8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83bc410f4f283bfac8357cfbd3248ea5ff5105789a9e0b412da1f05bf415cc33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01e8b7d9500d9f10ae8a2a05e0038e1b9b18cbd2bd1f4b190bee9b754d217803`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cc505dc35355cf237a22f792b32578387c1043348b5e84dde1c546412b6e44a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `909c62a26cfcac111ed08092952cedb9161f61c6a415aa20b161e3e9cd15fc52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7290cc43000dd225ca320c72086765dc6d9d948a7825d2040f1cef6583e6dbe7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5291fd1da0a8019e50d36b99004c7c9ea674fe2c25e65b5e7584a99e1d551165`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4424d83af87db86a1b3ce12f89254aaa1d3a30eb34ce78962eb4378e370f7fea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a6cf74b9fe63b239a73989e1e7c1580eb4c4d653d3f4ecee3776252bcf6fc31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97ba341c728f8a8f87357928a2197c380021297c7475a47407d3b0c7b3ac0fef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0eeae8fd3d5244fdafd303424cf7a22bdd8a8d507aab5fb8b2f804fef365f021`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5827a2036b7c8da2f9329a82697b2892c93562c1b5cb98c11f9b3824cac4e94a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b822b810f82edf0d7b8533638170171a6223374467b969ade46842ae412401be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38458295d3bae726d4e56dd425d3dbc0f5401d765a09f0bb54560f9d9b17eee6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a97fadbd686097a3d0b4926252eb382af3544d95a76747cd74740bb9c5cb48cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd3b9baddfc648b8961ae721de56a5624e530a59aaa5c41669fc007e38f5b3d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ce9bd5ea7cd3777d15c0018b818417801949fcedb42adff41eac25026bb7946`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98d64c01709dc85f538d3f9f76bba9cab167fe1f12fda7c403805d31cbf25635`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2474535b77a27c7ffa9a36589c9afb882fba320e822c04e5a4a7f18de10413f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86c76d62aef6222bfc3b8df5ddd6d311d8833fc304f00e18edb4449c16c8dab1`.

The pinned helper returns a dot for empty input and retains a lone native separator. Every other input loses exactly one final byte, including a final byte that is neither a separator nor an entire UTF-8 rune. Lean proves each length case. The comparison exercises the host separator. The separate Windows glob-cleaning declaration is outside scope. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/path/filepath/match.go#L285-L295) · [Lean model](../../../../lean/GoLean/Path/Filepath/CleanGlobPath.lean)

Pinned Go through the private package overlay and compiled Lean agreed on 520 boundaries and 60,000 seeded rows with seeds 17, 2718, and 65537. [Differential comparison](../../../../difftest/path/filepath/clean-glob-path/check.go)

Pinned Go passed all nine reviewer fixtures. Requiring an actual final separator failed four. Removing the last decoded rune failed one where trimming only the final byte of a multibyte rune preserves an incomplete encoding. Fixtures also distinguish the native separator and its opposite as one-byte inputs. [Reviewer control](../../../../difftest/path/filepath/clean-glob-path/review/main.go)

```sh
make verify TARGET=path/filepath
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run difftest/path/filepath/clean-glob-path/review/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
