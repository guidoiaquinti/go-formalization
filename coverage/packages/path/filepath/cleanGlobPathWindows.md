# Independent review of `path/filepath.cleanGlobPathWindows`

**Verdict: FAITHFUL**

## Current revalidation

The model computes retained byte length and cleaned prefix, preserving the root and two-byte volume branches. Windows is modeled locally. The pinned Go 1.27.0 darwin/arm64 target comparison and reviewer controls passed within the registered scope.

Evidence SHA-256: `bd7f8e3a283fde088e155608d54c0b357cd7f5c684753b5b9c4ed26e78b86558`

Previous evidence digest `a83e25fe851fe9835d10724c3d24977b4fd8b428515dd8fd52ba06e3cdd75c23`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `60bb1780405c7e1d9afd00eb6455d0082c986f9e91e487ae047c189e4fe51485`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `fedbca977162296de2361aa5efba671ba5f66cff23e834e59e9c7535448a4a18`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `9a157f28e09b3156ac985022ee0d77e56b64db6328ae4f81eb244147aacf3a03`.

## Independent review, 2026-11-28

Go derives a volume length and then distinguishes empty, one separator after a volume, a two-byte volume, and final-byte removal with a clamped prefix length. Lean follows source branch order and proves fixed drive, root and UNC cases. The direct native comparison checked 528 boundaries and 60,000 sampled paths. Always chopping the last byte failed four controls and omitting the volume clamp failed one.

The registered differential and reviewer control passed on Go 1.27.0, darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The alternate platform cases use the recorded model or portable oracle profiles.

The preceding evidence digest was `9670f3b11203bb0397d983e0cbd376015628e55a685e3591500dce94de2efc3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd1a3ce617f8135f3139c58b7e5d408fe6dc7a0aad49fdf78679038dead6c2e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8858f9c854dd01d26721679c818378021bf40a1db450f0f877cae4d3a957acfa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `401e4881a8fe981f825f0eef54aa58c4c831fa00815307619bb09df8b6fa8736`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b491b046aab8c6d7cc9455157c2729121ceb3dd62a3c12114eb9631959ad56a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `641f92bd6e87ec31539652b3fac5f2bb6d3aff5db039f86c11581d8db1ce727a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7ae8b04811058c55257698c5622466d5e7657c00172993b1e9d0fec8bbbf74d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd24481596f3ca8e7979febe1144574112751797d48976f13d4934f4d3dbd543`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6994ed0601d2d567fc4eac701283852a369a0f4940c295a29acc7c5dc13993b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1278eb9a24587ab0577e97962f71c5b11902b107ce9da623c8e4b63da8c2f2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95ba32c6c22329e639ce7050da245bcbf50b8510c7f015297143c1c5ed3ef043`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a112b36c2d9231a7b035c7c9e0f03f10fc5acfec5188699dfd1b90e3560a0b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cd442545d84172366a77d9d4ae69ca9554915e3652d7de2c60d8d480c826175`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d5a4f0a3367b0f427ce2cdeac3854206a40fdc2fa16ed7dca5f51bbd6b2b0e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4183849f54d20264a90e522901b6e8b8ffeaaf9f2c0e29eee45f6e19d65314b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ecbf035bf72b3e48398fce3ab99aaba670caaf9f97ebc25c9be0000183182382`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4370b089188f9ba1a7451e7fd9edcc0bdeb4331a9b03ffd77aab878ba8cc6f5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b23f0001d4ee6be1e126ac50b3f58bb0f202998058b1787c2e90ea5d6d59f2d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00a239782656813c44cf0866448561e8d82c7270d03b14925b76ac72ac2a5ad7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6735cee0b02c7b93c65e8bcc4eaa717d9683e87e475bffdded42f9d56eaf6fa3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9efd68cf7fabd53edcbc1e7ed06b9879e98f41bbd7b7417c2c9afa7cbf0b222`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd39d5ac6f9d64a6d52407d19c132eca641ac265e811a01bb939e813bd2d6f50`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dac846968c23cbfa60bae7150b61ebf708f931230e1f47bff95609362511f561`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17a596aff9c2ac30030bc61b30614e5e6b5a645918c7dc103bbee19a8b80d7a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0a9eaf15499e06a51a8b6f8325e5baed2a617fc5575d4fd8417568fe828078b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `427ecfda0900944d75367adc4a3ea20f3d133b5b87aa454037862130065661f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7ea38a4479c06b54a833edd97cafd8103496f37d1ced06666e9aae65c237034`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a9502e39b2163806b1d51c80d3642364b81ed0efc890888f41e26281d9bed5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d8ebe1c7b8427a89998f9f2783c8e00a602b9c5053ace77f5649cebc671e23f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85d385dd146231c5b9abaeec3ad152f5d74bffa28fef6ca3b25fdaebfec826e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98b52a247bd80e3995dcac8718ab77a6e091a126132398b9d80b62345c1264c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c963af8d2b3f23a4ff1bf4a40e3a98f0c8263f1030ca6f8764e9a3f42c80526b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f95e9f53c8a9f38ab070bf037d74d89ede0adf0e1d33c5e16f33da6d71f6fd9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8c34a2480c4e65f685c01237ffb49c04268e099969c15d7f089075801715ac0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `496de680475dd888ef2df5ecef46f830824228c4003170c3de1264cc40d27ad7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e2a7e7e3d791c085f89dbf7982e82c9b5b8c9a42941caa35da3fb83e9503400`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `459ca2df06b3c674db8496e22177b7b0cd7ddb9ee69a6f5a448474b829192df7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfe76f85208501b07759bdb208633461d2830550a3921e7c6d3456b1a418f283`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfb617159a7a2e2c04f06aba9ddb8a746ad06e96341baacff6c1c0a65742b1f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e91e9bf9199ce10cf2759359819165c4a1f333f1fb919924c8504648ccf0943`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c02818381073017725c809caeb1796d01f66adf69bf720ade2ca498f381da08b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `241e93c865490db8a453d23083346b4007a70a25eef14670745c6dcd5fc43c39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `801bfd75b7a569a8ee733cbfd3b34f48023eb1c1164ebb39a89561530ecbb81b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb36e185d1cb99d813616fe93bfeef9e194649aff0650ba21ff9b8d001ecceab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ced67f6ed1ab1c9ae3107a5009526f2ed6a93d8c445c2b562d6d18bcb9664cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f239f00820fba56dda3530af4a5d3dbd143b4b617cb0569fa4a6ca92e3b1ef94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01d73b8c1aaa756ee4e71e2f19114257a4d2036f9db5f0d865142c4e428bf132`.

The pinned helper uses the platform volume length and separator rules. Empty input produces a dot, a root retains its bytes and full prefix length, and a two-byte drive volume gains a trailing dot. The ordinary branch removes one raw byte and clamps the prefix length at the new path length. Lean proves examples for empty input, drive and root special cases, and UNC volume clamping. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/path/filepath/match.go#L297-L314) · [Lean model](../../../../lean/GoLean/Path/Filepath/CleanGlobPathWindows.lean)

The pinned private Go overlay on darwin/arm64, compiled Lean, and profile oracle agreed on 528 boundaries and 60,000 samples with seeds 17, 2718, and 65537. The Windows volume and separator rules were simulated locally. Native Windows execution is unverified. [Differential comparison](../../../../difftest/path/filepath/clean-glob-path-windows/check.go)

All eight reviewer fixtures passed through the native helper and both Lean profiles. Removing one byte for all nonempty paths failed four Windows cases. Skipping the volume-length clamp failed the UNC volume case. A malformed-byte witness checks that only the last raw byte is discarded. [Reviewer control](../../../../difftest/path/filepath/clean-glob-path-windows/review/main.go)

```sh
make verify TARGET=path/filepath
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run difftest/path/filepath/clean-glob-path-windows/review/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
