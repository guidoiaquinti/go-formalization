# Independent review of `path/filepath.Match`

**Verdict: FAITHFUL**

## Current revalidation

The matching evidence distinguishes initial and retry candidates, requires final name exhaustion and preserves the pinned error order. The fixtures exercise literals, classes and separator boundaries. The pinned Go 1.27.0 darwin/arm64 target comparison and reviewer controls passed within the registered scope.

Evidence SHA-256: `7e2fbf36600d99f730304d96400c15386497e89909743952dbbe11ae1c15d3fe`

Previous evidence digest `bb68d6f475e03fa4cb4c85de7711971fd0d39c48d1422faa2f3abc188295ea45`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `fbf6455e17e314a078e1daae3438ce2a39d0e48dc6ff79d58cd3022509defae5`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `728361f004b09685f648487ce1e96f9341d51229bb1d8bdf0b1900c6932c47d3`.

## Independent review, 2026-11-28

Go consumes sequential chunks in source order, advancing greedily after a star without crossing the native separator. Lean preserves terminal exhaustion and only signals malformed syntax reached by execution. The check covers 532 native boundaries and 60,000 samples plus fixed profiles. The control rejects prefix-only matching, eager validation, separator-blind stars and global backtracking.

The differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. Alternate platform observations used the recorded model profiles.

The preceding evidence digest was `fd1d2a778a9e18db1ae535758c935641cb8235c453a84fe7333e1dfc5460f9ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7860aba3cb86e51dc4bd7057a1f5b2abceb32f9b87ebdf09a971e51399caa99d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4406d648e1761234a2c0c847e95fd16ac1ffbc9f624fcb8e4d986fce1fda8dd5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11875083dc9054a8f3037c34207cf2befdfb392ba4b46f3eeb7c3463a768e0a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41e61a7de8680a3de894a79ebed5a4d7cc4196d50d6449a9bf152828e5fa84b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f47c86dec4f49a820c2693e76958dcb322dcdb37beff15fb0ba874c2df5b9175`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8f201db8bbf85786ab6940a3ff60e8cf7ca7bf03e46d6b41b84d273ff522aab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7f1acc1d98c1cf69288015759489329a932698212cf8834e6959bf4d1255e17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34edb4e65dd195dbc169faf54289972a7a004aed560f5699ffb7ba23b8701a73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a8ae88af2c35115bc57674a8388276d17f68331f5fa56ee26c51a76afcc71a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b4279b757315d99b9d277c6473ec8d5934333765e82b364aa0244bfa9cfc5eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3042d2d9c23d8b1adb07adb763096b01a6eaebcd2483e6633d035aca1d2c6ad5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d52f7499cf70a1baab756370d43a18e78bae644764be4d02f9b3452abfb7368`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf55b733b426badc3f778f35492c271643e9e830f25dc3975c40ac74df407d65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6eec335140d1678a40652242be23f73de47c0f0f439cf6f7b2eb2596dadacc7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5786ff025ab814bfe4594b394f51208a2f603da42e290df8881b0ec2b095767f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `289d700cbb85b033769d5885628000813c8ffce88cf35b30cc83375dbfa3585c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea2a856e29e7f57eb69f3fe30469f14e8c640b6e2ec6d722924aaa615a875ad9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8af0d5ba31515fb3a2ad47c144681580ffa31f07b6fd3a801d85e840cad50d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a50a5fe866dcda96864a6bdecb8544c1455adc434908d096fe6c4e1c05f80119`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `086b0e2aef4836531cc33b6b22e109af6fc1f63a3fa593aa2d78ae53f533f982`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f27f321745afd93c5eeb5494c630f4eff8cbcf2b7c94a882ca061d5eb768fe0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9044d8c6cd4671928718a1583b4f91e41caa2a88a1ce587f12c0497beb66a60a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7418d36c9799ef7a7db00fc0d8691dfc4067759455366566ce8e6c9457740e7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae878e0e1dc18a5d724472d68ef73f61c5d4d296951acb18702b69a058918159`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `742beb61258fa6f9e83655458d72a1db827f6ce35ed47e0a3036e5bd3fbd3954`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b2ca08f1d1829ff6e62e68e99d1fbec29754a9dff0cfc563a460f54ce5122f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c366f0bc47ca3a346d8baa600447fe997ce3198feda2b42ec24be9a2d83e606`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3dac5df6f4b8b4b786cb07c7359ffa52ad5f1b777bff805c2df80a49881a1597`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fad020d4e3cf15d79459f606669e23e5fca46563a4c93084d938ec3d8e4cb3ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6edc19bad211b164a203508da12dba109b6821f1b846c9873c6794f6b8d470b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c72d909c9c0b65e4e03bce2737b5e0a2e1171173f5dc7ec6c96fa6b7cf6ffa5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `057b539b8261421269790de64784f2c6d47ad2eaedc61a3400c919c754e14291`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `595d631a63c8fed6626308b32f6cec74026a9e5c7226b8a6d400357425a05b4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63e14c708eb7d30080fdc24a3d23ccbe675fe2980b12c8d515fa4839d73221ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2a3f31aadec57863dcc619f7a346d0997d2b93c5e413d7637f10de7883a080b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c99944fdd4d603e04d5908cc8b8dfeabefad99f7b7eefcaccdee388d561e8c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e59d1371a06e4c39214750da52a8de292a82addc3030c98207e54360a8a9c7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ef614d4e3c7a83ae6cd7087a0cf1a8a084179633005817886c7bebf5447f578`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47224012302c33b936923cb7b10e11d6cf0a578a74fdbcd762fc4b75c9fd0234`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62868f877216baaa046f87d8ad4c636a0f41919b13a0103f4751e11c89c427bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ccde2d60c121ddbd263462210f118d959c1663980f86cc03b990336d44385b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86cd96af3a3de4a2610e877572e4a51bcbf44c852b6611aa6daa22e3bacde9f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ff3f8ad0bfe3f734ac5934f627f42a81667faaf1502af306ef2eab0d9f34d81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de5b890b5cc20f35447bee5e367e7381b2ed2e12fb9ac4809c72849804a8ed58`.

Reviewed Go 1.27.0 src/path/filepath/match.go and evidence 2365ece. The model follows scanChunk and matchChunk at the current name position. An intermediate match commits the first successful chunk position. A terminal match also requires full name consumption, and a preceding star can keep trying positions until the platform separator. The trailing-star branch checks the remaining name directly. The matchChunk helper reports syntax errors in the current chunk even after a literal mismatch. A failed earlier chunk prevents the caller from reaching a later malformed chunk.

The control checks 22 fixed calls to pinned native Match, comparing ErrBadPattern by identity, and 44 model rows over the two platform profiles. The cases distinguish eager full-pattern validation, prefix-only terminal acceptance, separator-blind star skipping, and global backtracking. In particular, the Unix input pattern `*[a/]*b` and name `a/b` fails because the first chunk accepts `a` and the second star cannot skip the slash. Globally revisiting the first chunk would accept the slash via its character class. Separate witnesses exercise escaping, question mark versus a native separator, class matching of a separator, and malformed UTF-8 in operands.

The differential checks 532 boundary cases, 60,000 samples across seeds 17, 2718, and 65537, and 20 fixed cases per modeled profile. Native Windows execution remains outside the verified scope.

Run the reviewer control from the repository root after building the Lean executable.

```sh
GOTOOLCHAIN=go1.27.0 go run difftest/path/filepath/match/review/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
