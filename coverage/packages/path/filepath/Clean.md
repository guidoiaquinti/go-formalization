# Independent review of `path/filepath.Clean`

**Verdict: FAITHFUL**

## Current revalidation

The lexical model preserves rooted and relative parent behavior and separates the Windows volume before cleanup. The local Windows guard checks are modeled profiles. The pinned Go 1.27.0 darwin/arm64 target comparison and reviewer controls passed within the registered scope.

Evidence SHA-256: `05ce26bf2508c3a040bae43191ebada2fc3cc6c78845c718ddbd84fba8f23502`

Previous evidence digest `c32a95a8311fbe461dd29412e8ed2d050c0d6649caa156709f6a8acbc2cbc27a`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `7c5c9b62c69d0343e9f762bc657fccbfb23118db455db7f5f6c40de9d33a4869`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `bd808db9e145e29e03eaffaef6e40ae78a9355cea6a97bde9b0dfa50efeb442a`.

## Independent review, 2026-11-28

Pinned Go separates the volume, tracks a rooted barrier and leading parent components, and rewinds its output cursor for removable parents. Lean models this with a component stack and preserves the materialized backing bytes across rewinds, which the Windows colon and device guards inspect. The comparison uses 536 boundary paths, 60,000 samples and 24 Windows model cases. Three stale-storage fixtures reject checking only the visible output prefix.

The differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. Alternate platform observations used the recorded model profiles.

The preceding evidence digest was `58d3f5d0db0a484653161ce66f32c644ae1ce6c5359ab735aae970dd12010068`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce17e97d7906408fd690b426b1eef4eeabda4903f5c64acb8b10d9c55d6f10e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d7f96a0ab6ed74ed1111925795599628da214b7ec11a66c4574d573660d0f63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `146e5856310793e62c166a6ff3555aa09b8743d05abaeeae9058628dadf3e288`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a67997987617c2abaf60ad99bb586bac386e6bdd2b13c99411ec1bde0ddbd5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33849dad59ca28b6e05a48aac375eb05194c0a72c50498a2f8b797740dcbefbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `661e1e7fa402f87d68c99beb24f8667f1b87734c820b3901d4facbd0ed751843`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39853ed9ff90665fe57a2f659bc405711a23a0faffb48bc10999d88afdfe98fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb90816100d66833e8e32e3e10eae9fa5d0abdd7251c095aada0f6236b51263f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb89adb41eac597dbdf041876024b99e6497ce88d9c500c78a73dbb4a6b58149`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c60a22ad6f02b8f4f9c9e72f791b1c3efa81e32100364c953e7e32ef10382c38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `661588968d2f9ee42bdd48968bcc8f762acfdd1a3e04dd299f383281af26b8a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e85c0986e7066c3d55b71e7dbf2ae9bdee50bcc89df25bb989a100e2c28f2bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dedec5584a2d3a815260fde1b511ae8e5db1ef3572499ebf0d7d8ffa2023558e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ee95f12b8e4b396ce103b6b20af01dfd76bff05ad6313108106f381d725f57d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ff75d08a0300ff768a745064b68868e69b9004d257741de72fb17481f69fd4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e0bc92f1e690096fecbdce0ac1fba581b15b894322e04b5c6c54cfb85ae4809`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9286b3e8c37e8686e40f324f3b54350b75e3e336944e293d162513390f74346f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec860082641cba4721fb927c33bbf3159cddde4d437943ac93e9ab2b7b262096`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f037c48379fde1ad0f8eb65321c8a60870b3990436649a2a8242a3e6db1d7cab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2322d4b152578737c8baaaeec69d9421440edd6f277ae35688f6304d6a826895`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fba8c73e9d8806bc8ddc9970c858c2d1818d71dce8811c4c9523788bb9686776`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91312d44f6b019b176d2f84ed0fe598ccf59b07f3501acf472da1a237c632ca6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7af96f912e7404d51cc029a959aae09138d6389d5a4ce59b145ae41a69241ac8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd67c683ff452a232499280edd7f45411ea890b16a4a5d301205ba412e36c6ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4907b2dd4f3d06be17facc3affa6c0172b16bbe1b722750d70db3f0409960745`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8d884d386bfa5534476939f1ab32ca3b102736f9cd93545e018320d19c9650f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b34487b7105500bf2d43177e790c093b048a90a05da07a400a8c07558a97893f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77d94c2d7f4b87bdcd177b75601bf911e54cc9da8fe9e1e334747e73f6b603c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc30f340a23f7af737c13eb53ceeeedbbc29e7523398d98241741137323dfd56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bd73cd2d0c50164823885c5edcacd0edf8fe574ac54c12ab1d99debaf23c648`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e213621e6caf24b0a5d848cf6d539ea4d82e284b987ec75b60af9d559eae547f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f8fa904f65a2203a7ab49c2668325fcbb2d5f8ca87dd923b23aa7c9f088f09a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27ed0bb6cdc3df68bb27a36a3ea08a9ebbbad94f54ec97e1651f788732783acd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2104d38e1bd9756e209fcffddfc18b9343671138298ec13213d1148b63bcc960`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94e0e9a29c02c101a9663c86a7914a3116c52008eb364ca27b1c249f07a4392b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `312fd0c107303e2722f1c286e31d2a82cc6980349101d1d7473cf34e0ef666d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46f9dae6875d84e18838b45565f18c21ad18835611f33226516dd8b4249d64a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef334635c70865c2729771472a002d49680272b5b15af44caf85e8fd9c301c24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e40ba43dbdc13ceb8af314eca96b9bece6cb26033d460172ab390101385bdf45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `503b99eb24fcb14df2f4d7335f783ad00a2dbad127ff203b0186a212e9f7f060`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66697f5c9217143fd039fbe10bee6cf557dc082acfe410659431daebb9f57b17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5324497d96fb15a70fda953d222a69da8da53e7d3b60a717d4ee24ccdba72ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `184b0241928b41396882fa13f573e5ac44b33ecec3e0d4ba695d492871ae41ff`.

Reviewed corrected evidence 1354d68 against Go 1.27.0. The model preserves the lexical stack and the raw path volume. A parent component rewinds the visible output and preserves any allocated backing bytes. The pinned Windows postClean examines the full allocated backing, so stale bytes beyond the visible output can cause a prefix guard. An unchanged volume-less `foo:bar` keeps its original result because no backing is allocated. The colon in `./foo:bar/..` remains in the backing when the output is reduced to a dot, and the result becomes `.\.`. A discarded question-mark pair can likewise guard a rooted result.

The independent runnable control checked 14 native results and 28 Lean profile rows. A visible-prefix-only guard disagrees with three explicit Windows witnesses. I also extracted the pinned Clean and lazybuf code with the pinned Windows volume and postClean helpers, with portable equivalents of the separator and slash-replacement functions, and compared seven fixed cases and 60,000 generated Windows-profile paths. The earlier model disagreed on 43 of these inputs. The corrected model matched all 60,007. Seeds were 17, 2718 and 65537. The author comparison also checks 532 native boundaries and 60,000 native samples plus 24 fixed Windows-profile cases.

The claim concerns exact lexical output bytes. Native Windows execution, filesystem resolution, allocation behavior, and backing-storage identity remain outside the verified scope.

Run the reviewer control from the repository root after building the Lean executable.

```sh
GOTOOLCHAIN=go1.27.0 go run difftest/path/filepath/clean/review/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
