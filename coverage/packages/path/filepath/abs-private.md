# Independent review of `path/filepath.abs`

**Verdict: FAITHFUL**

## Current revalidation

The private entry delegates to the Unix helper or the modeled Windows FullPath branch. The Windows profiles verify the empty-input substitution and error preservation. The pinned Go 1.27.0 darwin/arm64 target comparison and reviewer controls passed within the registered scope.

Evidence SHA-256: `c3f71e6d54dc6a711e25315789ac900cebcd9e0c763d5b4be3b6816cf98c847d`

Previous evidence digest `c14cfb690aab83088eef47eee4b126d9d8279aab35c5609cf0386d50fba79eba`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `aab0249f0495d5fccb3dc5402ddd6d7fbaf2da640cacfb1fb69e2e70ce585906`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `3fa6a25409df10d05abeb0e20cc199c319a066453b74b5f1a48b9796a1d14e85`.

## Independent review, 2026-11-28

The direct Go helper delegates to unixAbs on Unix and Plan 9. Windows substitutes dot for an empty FullPath argument, cleans successes and propagates failures. Lean represents the delegate observations without implementing the operating-system call. The differential checked 522 native boundaries and 60,000 samples, plus ten fixed profile and error observations. The strengthened control passed five native fixtures and ten model profile cases. Eager Getwd failed two cases, skipping cleaning failed two and bypassing FullPath on a drive-absolute path failed one.

The differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. Alternate platform observations used the recorded model profiles.

The preceding evidence digest was `2fc2815dd297d83672f00597c7b0c2f97fcf1b66598d12e2ca9d66fdbfac6218`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `339d8110fc09cf60a192af4ed30299c872e6fde35870e4c871e833c19c26a7e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d4e5f999b0cbc0476e506e545a79391a2661fbd6d1d66ac33d2e1795b807a91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2dde29cbeb22b000b86d23f11ab06fd9ac4b7de526032cf9812203319256b977`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f138d72dc3703f0c8b68a2f59099ba799158e7a18c4ffc1d65e7af225a04ee9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f9d89b3efd4e8f3931921144f106801e7bee3a591b96dbaf9a9d19df59c3a26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18a03da24676ff48707ecbb4806519460995ce4b061b85940d9385fbdc5d2aff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e5e41379895c040eebb2001582f97d0642d4aa753c72ee1fa494b79e8c41cd7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `796195d2cb5b7656b98423149ba7bd0c5c4f9c83cfaae92b5c3e3b43d5dcd346`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d68ef73cf3c1cfd862d480c72ec4a6c590561f68b743d8aadbc998361cc98fcc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4db674d6cad097334edf380a756c4ad3d7b92b7d8fec6d57ab61947758d99a79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7834b0550a4e7aef147fe836b58ce77798b0820abb7739c0130fe109cdebe42b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4d6be037c44ec4202d53cf1c9a8ffcaa68e0f4e08110f05e90a91d2618397fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59ca9c67eb487e37ca43bf015ee0e84499e3442ed095f6ac66520974c9ebcd26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2df127b1bb6625cd02ef18e964203e9078c8d0aded6aaa51bc5f85c25b9a828a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d57cce6eef642a5ee2457d51a5f7180e2bdf038dc65e65abb2574b252dfcb8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `843ffedf7bf83614f35c15ca318eb09bad1fa9a4e77334d56db76f03ab82e731`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8cef72591ecc1b0293bcf23ab62be704652af2ba34e9f7e39eed30d5ce4e28bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bb0625ec6141b6939b18587549e6778620d30ed48b8575d8903c3de55cde869`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8766091eee71bca12601faeafc8dc34cf7f7a34d35db018aac36854410c43886`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f729ea748a50b55f2a40a4bf33c873f9455a707eda0e115b4d26a8e41f1e7e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a043566262e4db2fd09159d4081a341535642253eefd0c9f9c430eb74fa69762`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64f5edb378023746581f3abfd8a88c356cdb4f3b0484fa26e94e94816dab1eb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `615b0229cc75cf4b6e3047ebf0b0881f60cd0f1e44b978a584065b44ead220c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8a7a0be31a66863db5dfd51d7ed4da5366d1ddd8c27574bd94e7730bbe5073e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `835c05af225318e688f0f53bc0293a64f17e114adaaedb80de8fe6f633839f4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `753e393fd9944b65371bcec1baadb2348b3c3ef1517ba09a9a255d2e17b61837`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8454f5e77ef16148126ff948e7fc73cb9ad06607796aa28cc019a300bb26e3ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e5e1ab011d631925fa417bf6f6d8d6d2d08450d15e71ef704e7fcb5fd7039df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d8c9173d519c3d6666c863b8aa994e875b358d0ce28b9d54a50fae2c263b797`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa547e8fd4526bc530596c1e1e09a70f9870e93cc1a920742fd9dbfb8efc4278`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `522610fb48e7aeda9d0e93db1272de213723e6800074192b880dc91269e49911`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be431a2c551c116e9722ac3119ce82d62bbbf477794bf47d90c88e2652486e40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52c22166b09560691df537aa26b10932d853cd50c989eb37efc8aa3fc6588978`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebd5c2baaa1a3519f52b8267f02fe8524f5e526f6d1553e23c7c0db859d537fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05026d589780d0b7f88830c6554236fa9fd67d04f90864f89c74d78172a26f79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ced1ee4ff82a53cb81747f154665e422bb6c89abd92a66b8ecf3cfdcf492c1e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fa0ae2996c905d5e559149f4b9a2a75967c0ab248a613bede5bfef189f1a817`.

Reviewed 5ab5b78 against pinned Go 1.27.0. The Unix and Plan 9 implementations dispatch to unixAbs, which cleans an already absolute input before looking up a working directory. The relative branch propagates Getwd errors and otherwise joins with that directory. The Windows implementation calls FullPath on the original input, replacing only empty input with a dot. It preserves the FullPath error and cleans a successful result.

The independent control checks five actual native calls in a real temporary working directory and ten model profile observations. The model checks Unix and Plan 9 working-directory failure for relative paths and bypass for absolute names. In the Windows rows the supplied FullPath accepts only the exact expected argument. Cleaning `a/../b` first, passing an empty argument as-is, or bypassing FullPath for an absolute path would each disagree with a fixed observation. The control also supplies a raw NUL and distinguishes successful-result cleanup from error forwarding.

The author comparison checks 522 native boundaries, 60,000 seeded inputs with 17, 2718 and 65537, and ten fixed profile cases. The reviewed scope covers dispatch and the supplied syscall outcomes. Native Windows and Plan 9 execution remain unverified locally, and the Windows driver cross-compiled.

Run the reviewer control from the repository root after building the Lean executable.

```sh
GOTOOLCHAIN=go1.27.0 go run difftest/path/filepath/abs-private/review/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
