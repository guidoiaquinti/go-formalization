# Independent review of `path/filepath.scanChunk`

**Verdict: FAITHFUL**

## Current revalidation

The model preserves the raw chunk and remaining pattern while tracking leading stars, escapes and bracket classes. The fixtures distinguish stars inside and outside classes. The pinned Go 1.27.0 darwin/arm64 target comparison and reviewer controls passed within the registered scope.

Evidence SHA-256: `cf6108748633c06a82fd3be9baa3bc871cc3a918641ac06978bb23156f366568`

Previous evidence digest `c35f8b7571cea2b3d4765cebcea502f5e8a9ea227250168a3474d9b7b2f4a375`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `824fa7caafc0264d00f24a3e61ed9cd9ac5ac7023728cd8216fbe28caff11325`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `c8ff1e35a802ec65a733cd0dc7460758060e29a6ac689bd2109bb47ec4cd6951`.

## Independent review, 2026-11-28

Go consumes leading stars and stops at the first unescaped star outside its single Boolean class state. Lean records the same star flag and raw chunk and remainder. The check covers 524 boundaries and 60,000 samples. Controls reject ignoring classes, applying escapes on Windows and using nested bracket depth.

The differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. Alternate platform observations used the recorded model profiles.

The preceding evidence digest was `60133122e2ec666e766d9e8685a8696fd9b72fe66263bceb47add2983e18db92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0dd42c44a7ec8aa786883805178d4ee9326e4e65bf8132809b57b69298a1dccd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86b0b1989a0169073f7caef78b318b22eb4db8a2143a80c723d3e6a0038056d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ff7ac4f83ca9c8c41c548c236ae1e6b34e22d71188002839447330dda6b53d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c418e979b0fbf0fc45330b74dbc9997aac82b96e802801acccdaa72520bc94d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f604f61567af5af7e59a25cfb5c7afb989b516e330ecaeaa65aca894a5eb4332`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e5d285672069fa71daf3c680e66963c1a3a37d3f799a37c8e856e86acc0f3e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `adf8085fb9dbf31071d49e5c0fda82ed9757e47340b601e25ad607e94a6b7c9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83bd632bfdb1871b38742140dfcc3b94ab10c5a6673d5c42db954630024f2c65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9777079b929b3bdf1c25305d6bd1576efb982457f16c35065d3dc7e4f0977ee1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93aa9e045066f1bb560e9f8c3c43079f26de56af7afda825a820e50d5013bf73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee2d0e48789ba192bca762a39d1d9ce7bf25b42c1d3d22808c7437a38ec6bd66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64292c4ad593a68636257e5bf148dcacbadc609efcbb9785636a99484d098d6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e841fc42e8678af16864802397b5dc42b755441b4b2632f0ec405812a5113c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e3ea754ff1a8e6c85b0aa7f6c1df59412e8e4ddc57b37a9efce3cbe2d53a437`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e08dfa6a81fe12062ca7bd997a7f1259df62925373c95ebb2300e1eb09998135`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5754e7d7bc397d135a4011c2f9b214f44213127938d934f292bb0700cb4b68c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f13a13adb0981f1a1e4ec7d32500f54add5c1b8bcd1d5386f605c39037673ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d5264ad976f483b56e15a7ed3b04518681da500a0eb6c4fcb4e723b62f5d634`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e64d6b652638e73f16634fb2c0b0bbb813e9975e0935d2a0edeb6591d62a60d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `253e0834e93d4710696fd9ba3ab1e10295c380b97deab39c0aa4e1a5fc82180c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d674a8075b3fa9f59590cca6bf71b1117bde49f1cd1b3641706b6c3fb58685b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ec98764061ffc05dfb6572572d0b62fb8c13b27b831a8b1a2577b91dd356502`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0110b9ff7d9439bb3d436236a96473c698e5b15dc656031169dbe6f47fc1ee45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ccf81bd6e2d921823d60fb85cfcc37569a54dff45ca713409e2df3c1d29fe8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36dafc0c04a1fcfa68259ebef8d603dd2aca396677a4d439fafbda4ece7debb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44646c2588c09d937698b116c2d0405e4c2c9cc29282236ed70017fedd57590d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b429d50fd452cbee2a08cfc4f5b828212cb598ac3030b3de4b2454f2bcbc5831`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6e643ed97a047cea5cc6f938eb4e2c597c46b7c45c7b2e5b1a9319be1a1f143`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `369173f5823e2b91f5e6ccaec7dda9f577ae083e3e7c432ef685832df1e90926`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b40452f184e1fb1368fae52ba8d0a41aa09ef2b32af869864af2d99a27ea260`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9ccbc8d94c235f1f4c1d2b136ad4c94564222d92706b97fb1679e921e5f2f54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8cacbecad34e8616fef017df330a05d18cef713fb667e8f5b9a1a82a630b5a0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a12ab9f5334cf4612e02cbe60b4b66482d16d88566c59bf1be51a79a87755c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98ab661c2854c29d026a2164b808fc58a6149bd931ed576d60419ea6b998aa66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a81cd573758eca9774c5613e16f495325fca7699dc2aeb5eca54b5039267919`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65fecf8fc296e749400c3dc8db218b6a62ad2c5e7d2b3fc6835d65868e7a3e40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3fdbe6923d78c825ea50a8cf182aba6bbdc5fed14ef8bd6c3a5abf24201e97f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3079974ea8aecc4f2e0b540ab06ff9f797fc467fcfb4a53d25b61104148f2b36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `075a45ae166a48663a7662acef2b1d78f9acafe43861e4f501791e2c144abc57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca7d070ef7371d049652a09ed1831d21f6e484ab6a743434ad529d5d6893e945`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `157581e1a9bc377c488429407aa27d262d7430526370fdf20fa39c7447aee640`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59ef2fbb5726a9609a304f1193c18dfc28b8db6e36957f901d2e22d79c498e7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef7148ff38167264dc8c75dca1eb906a7a757a9fdcb59400bb8875be64c3e43a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fe6193c71806e73eb89d25a636fe4eb7605140e821f9483ced68e1482579bbe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5653c259d63b89ff9a234b1d1ff3a330c8628fa44a2d8ac9f2fe59ee2ac62a67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87bebbc2a84e2a1639ce55f1336116c7d695012c098cf7014e1385ec33eb1f2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffe6f638ce2f5362d88b2d97675ec44e90a06a4111dea16c7ed7bd50e9df44d8`.

The pinned scanner removes leading stars before scanning a chunk. It tracks a Boolean bracket state and returns at the first active star outside that state. A backslash skips exactly the next byte on non-Windows targets. On Windows it is ordinary for this scanner. Malformed ranges, trailing backslashes and malformed UTF-8 stay in the returned raw substrings, with validation deferred to the caller.

The pinned native Go and Lean comparison passed 524 boundaries and 60,000 sampled strings from seeds 17, 2718 and 65537. The independent control passed 13 direct darwin/arm64 cases and 26 modeled platform observations. Ignoring bracket state failed three fixtures, enabling Windows escapes failed three, and treating bracket openings as nested failed one. Native Windows execution remains unverified locally.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run ./difftest/path/filepath/scan-chunk/review
```

[Model](../../../../lean/GoLean/Path/Filepath/ScanChunk.lean) · [Comparison](../../../../difftest/path/filepath/scan-chunk/check.go) · [Independent control](../../../../difftest/path/filepath/scan-chunk/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
