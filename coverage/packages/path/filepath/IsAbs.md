# Independent review of `path/filepath.IsAbs`

**Verdict: FAITHFUL**

## Current revalidation

The model distinguishes Unix slash, the Plan 9 device marker and Windows volumes and separators. Only the Unix profile is native in this replay. The pinned Go 1.27.0 darwin/arm64 target comparison and reviewer controls passed within the registered scope.

Evidence SHA-256: `ba7fc20da2bcb67d140fa1d1e1e323e12a7a7268f0ec852e8a95265834c9e826`

Previous evidence digest `9b6bf5b4c03e6b4e997af09c276b601893893cd3c6a266dd991880c7ea8466de`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `b482fe7413c75dc51f323c14d0f315f4ff7ced13884d20955eae3d4fbe78d206`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `29f990b8e3e31bef2dc15610e5c2042b57589c19511f341671c16ebaae4f0db3`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `60f01a9d69a8f0b2dae9f1a39ef9e7eae9fe4e4704a42d131961b7f551aff5a4`.

## Independent review, 2026-11-28

Go's Unix branch uses the first slash byte, Plan 9 also permits an initial device marker, and Windows requires a nonempty volume and either a doubled leading separator or a separator immediately after that volume. Lean preserves these branches, including root-only rejection on Windows. The comparison checked 532 boundaries and 60,000 native samples, and fourteen controls covered native Go and all three Lean profiles.

The registered differential and reviewer control passed on Go 1.27.0, darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The alternate platform cases use the recorded model or portable oracle profiles.

The preceding evidence digest was `01abfcb303a6443f24cb8fbfce1f5ea999f9065598d9307d3f4f921cb2805f83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `499ec1820db843c3805063f581340b8a7fc1d4bad057c321e128964f4613a104`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e61561583d41924db3f1770b1f8a708e2187aa8dfcbb42d3e39f10a7ceb69dde`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b12ad11c49f0de8d588200ef5c068f7280972691da8727d0f51883bd0818c8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `918b9dd9bba0dcd9732ac079e31abf0dbd3e93265e08aafb6eb5d5b0d2a899e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1252a5d3523c3920c2d0c6b426f2a51e83f065125d2dfd3f6fac3ff2a486758d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `687d906594ec1f1118aff3f844796744b058a1a50913912c5724e5bf14e55a4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b1ac1b8211d0562acf7134c569315e178dcb7e397687e9689d2c55d00714e5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffd78a85c6f4324b9875813e81d0d52cfd680a93c867ced2e23ca5663b16dd47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d882a17ba9d1328f7f4eb06e7f76ee44e565cd6ebdc4a58b915a7c2c2c760d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d65f68b9eab78e673ef3ffbca6e1d88b2b214a0ffab80aa9e2732cbc006a03a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0eb09593991948a939688dd022a664d0c8cf00ee8c3750bba14637064ccbf67b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d5e82067316a2b1e37ed17bb0a82a2270a326f84863df9a288f6bdaf70d0d84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f73aa8afc9584f357b6d773fff73ad9e17841c48ab8d12cfc59c898c76340bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db04f97e43da6394e24e8ccebd9425243fa5935430096d1c44a75236d98d96c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7226417534b7d600a02fc15a9ebe2685f461b7067c22a2c956d17234fc08dd5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da8a42638125ef8236461a2a3596a314071c560895bac669778e1c9634714120`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94dc4062431fd7c692d53bf5a712b203f0d4d8212a40f77c10be8ec4bc2d2f97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a114e4e31bfd5ec0a7b7b0628f1c766eb4ed9c93e270e1446cd291b584973f18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0f87b9e4cc3503b5d38f5c5ad1e7e32bb28dc4140e3592824b910f925f73f65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd7d4b5b91d8f87a530dbbdfab8d7b4804b513c4a82d72ae0755cc56db82cb22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `892bd1e72fbf58a8ca76da022b6fd0219f2baea20559147c5c3f4916ab8c996f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf957f21c12edfa1feac2b76cf9eb9f72041336c950c2725f5973a3bf1da8ac0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e892d3756372fd022d61da1962575088f8fcdeb34214f39bc9b3e4d3fc649156`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0f540d66ef470e7a6d9e86c932acfe18d9b7c53661eac05fb12ab423547e5cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61de67f827c8248b9c1e67aaa8cae1f34b1869d95c05679227a4bb5bfecab1f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6517c9ecfc0ccc17f39c942353ec39d7d30b1e50dd23fd3f246af3c0623d953`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35d39a6e52a15328ce1eff3ae659b9e1fcf0a6c30a2a9f2301f04bf1f6312ab3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e83e1d3b3cfea313173437f7b059691c07224398cc0f918befec5459ceacf6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01b04ca02bbd2daf9dab36caacdd85bc07e1937c777e792aafef4dbfa962125b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7c4f0ed4add3a00f9fe88927382a2b1f607938db177fc56152cc667ffa52db2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc25131d6717a9facf8d6ea015383722b1b396b4e343bda60854e2501fcbf0ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a08aa7a6c88b7eab54eb5c5f456eec28e8ccb370595c4cc72f70c1e89afe3821`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a26ad795ae4805984938a86ece0a301d2ec93c65fe1483a5db9e059b8c5c41a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89c27f4c963e3801b85c576e34a9f1c55496ba6fbcb42081a6c5cf040851a7ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58f2aac74708569821a96d8d0a953278067de0e1ab58e040cefa61e8e79669c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1648ce8c352c79cd7f7f8cdd954cce4e78ae6ca362a1ce29d9f24b70b3b1682`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b702d0c3136a885a410585d9834d3f64665195af20912153d6ebc0ffa9833635`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fa303f2e3afd9f2ff7491d7453eb2665fcbed81887360e3e167a20d40d8ac3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3eb1f1a0c5fb1a659a858b61150bf13e011b89b11db21cb994f4fcf3c6e32253`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49e17e79fa264759cd16f567ab98b1c82c6ca8efe512a25ad6e2bb357330a15b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25b4cddf00e0e101b0f6c61f8e6018099bfe603f61984ed154b06cc76c2634a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `689c1ec4a6b325f4a751b2d3724e389eedd2a8c741a26c372e7bc3d97a56f4ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b45ad5127fec16f3c70900d44479baa5be5a55efe51e9546d2dfd9c347db2f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41c0d26e4b73401f4bc6b8707a14db08f06a7f3c4692ec28004a917b0043871a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c018edf1e30e05ee455da3789e22c321a9ebec064fc1d3cfb43905c1c42972b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3d2674c949443c0b9789adb397a5ce447639502776f98c7bb3509237b920c63`.

The pinned Unix profile requires a leading slash. Plan 9 also accepts a leading number sign. Windows first requires a recognized volume, then accepts a double-separator volume or a separator immediately after the volume. The model uses the pinned volume-name behavior and preserves drive-relative distinctions. Lean proves the Unix rule, Plan 9 device prefix, Windows rejection of a rooted path without volume, and examples of absolute and relative drive paths. [Pinned Unix source](https://github.com/golang/go/blob/go1.27.0/src/internal/filepathlite/path_unix.go#L35-L37) · [Pinned Plan 9 source](https://github.com/golang/go/blob/go1.27.0/src/internal/filepathlite/path_plan9.go#L33-L35) · [Pinned Windows source](https://github.com/golang/go/blob/go1.27.0/src/internal/filepathlite/path_windows.go#L184-L198) · [Lean model](../../../../lean/GoLean/Path/Filepath/IsAbs.lean)

Pinned native Go on darwin/arm64, the simulated profiles, and compiled Lean agreed on 532 boundaries and 60,000 samples with seeds 17, 2718, and 65537. Native Windows and Plan 9 execution remain unverified locally. [Differential comparison](../../../../difftest/path/filepath/is-abs/check.go)

The native entry point and all three Lean profiles passed fourteen fixed fixtures, including drive-relative names, both UNC separator styles, and Plan 9 devices. Accepting any drive prefix as absolute failed two. Accepting a lone root without a volume failed three. Applying the Unix rule to Plan 9 failed two. [Reviewer control](../../../../difftest/path/filepath/is-abs/review/main.go)

```sh
make verify TARGET=path/filepath
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run difftest/path/filepath/is-abs/review/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
