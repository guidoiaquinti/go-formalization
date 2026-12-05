# Independent review of `path/filepath.HasPrefix`

**Verdict: FAITHFUL**

## Current revalidation

The Unix prefix is bytewise, while the Windows model compares raw bytes first and then lowercases both complete inputs. The alternate profile covers lowercase fallback. The pinned Go 1.27.0 darwin/arm64 target comparison and reviewer controls passed within the registered scope.

Evidence SHA-256: `2246ae284484588ebe464f23404402629a3a4acb719ebef5500cac8f39269c3f`

Previous evidence digest `218cf98fabffb2e42b588df015d05c9ae6a3dc95a9032f76c058537c30155ad7`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `7832efec7178c748cfc617b9af549786981a6eaf22c93b3592f1af2881d0a00d`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `a8032a34eebd634b33b083bd68b3d73b8a83009342f59779814baadfbc7126b0`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `2e59a177016db676b65f28d45accd0fb034dc6fddfcc45a733de579dbc279277`.

## Independent review, 2026-11-28

Go first compares raw bytes and on Windows also compares the fully lowercased strings. Lean uses the same short circuit with the pinned lowercase model. Testing lowering first loses the raw match on a partial multibyte prefix, while full simple folding has different results from lowercase. The check compared 528 boundaries and 60,000 samples per checked profile and controls covered fourteen native and portable fixtures.

The registered differential and reviewer control passed on Go 1.27.0, darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The alternate platform cases use the recorded model or portable oracle profiles.

The preceding evidence digest was `b629ddbd0e505bf06a8766dda557c767f15d366c226afd34f50d6b1474679533`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9599dd65c3101230e7c389f0d6ae62073be4c10d986b9a063356dba9768e74e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f8f448b58848ed137e13421005db4bec9949029a97137a86c32913cfab8e318`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9233cfca7f3444a7af1dbbfa1173919ee5c52b01b2f041ca4743c751b8e65426`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d479af21b9dc007220d6fcd714c8db05ca09a0b676aca2078949ae7bb33f95e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f73411b73089a03eee664848991d4edd330d15d05a18c07357cf9401949e85c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88cccdd14701e36faa1d6cf448f6608b27c2b2db030d436e88a91cba98f5a002`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d23fb63ca30c7f7617994a8f21e1aeb6331d0b448d6e7f747973d2c006e0c7dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6a638f7019dea62a3045d99d8f14f172856cd105578f08910872b9536a3ec55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d834fef4c0288cfa51e0d7d03b316121da0bcb25741c6d9199f55bd1661d010`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15c13b24e435915b89eb6b4e4427d872d6b72b4194d4f99fb660b3d40a05dbfe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `def74324d5c1c6375368c288d96c44f367bd276cffc7c156b89c278fa17e362f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ad4275d33cc65fb6ec9b1f78842aa5c2ba4217e9d5d0029f63be44baaaf6a5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07a630e7539aaf1ab8b6710efbcaba12004460d079eb6c863c6e7394ceb7348d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `331c5c25129ea356cd89e3376bb97260bd9d74479063250b29372485b4b0f7c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bcd0e06e7392dabc50aaf888205a4ef6d1be674165d6ac3a4f0c3731b956186d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5af54945bf577c35c153cf073ef32ce40773fb0f892ba4cf39f106eef6ba8501`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe7663206fd9510aba0190001721704d20b15dff46b6cf5af4375659a00d6bfe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e509d5a63f622a2b4c0ba5ca1a35201f68f0578e60c4babaa54131656207fb6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26887ebca34227ab9830026af23a819a07be78882de60490aae8a4957f6efedf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd432184ac2be32ec06d9a0a5d13f1d29c72f10b7b308d9bcd836e733118ab32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6920dffccec5e460671da64c0a9ddeffa0d159c24cfbf6d2e73b4779251948d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5354036bf7c07c07d550e9028235d07c6f900777ab5f9f3c85f3a0edfe322f9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2181a6343cf51de8a1e4a7b9f8d5a866e506e2275e2d16b09022a6fce8b6b10a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5917fb3e6e9c80d7407bcc4bd7a411b574e507241cd3fdf3a42c37d99dde234c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb0034b1edab8d982c91931f1dc5568cdcc9036810bed07a42a1b37c22eb13d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d99a32bab42a0b3c018fc2bd2bec77c0cb7daa11999be80e26f690f56183ce2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `204ae26dcea54378f4f609d5b219dd77ca77a98a2634fdfd6b578ec6ca2cf5a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4f36e2a1818869d60de8e80ebf38f247f86c38cfa0f46979613332cfae4fe98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `680dd103c06dd2b734697147741a0032e776e18796788f3a55e6849f7dfb2848`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de8945f60cd0f509ce3b15cabe813e4d11cadcdbb9d76cb8eba9f0337629cb71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee2b450b04649e87152fb1fff0eb46bbade28ff9f5d8ef241d104a5b01f90da4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61ca976dc34d2491e7cf3ed0cd36821f48e0b58ae8f5760e1c16c12d27fb0938`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22850836c31dec1d3484dac84bbed840fc7a2f7f9cf69002b0ecb268d68e5e31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2f3ab4bee98dd95d26801959204b78793c408e7e33740c09d6a3aeaf90b22e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fda95bac5654bcce767ba49a8c262a49be02a201e85615b4a9a979a1fe2430b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9bc322feca115e6fb96277e915b2224f54f1313df6609a854107c14d5eff1609`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cab2b10e2fbb63bfec28f3def00b8d1fa1092161e4603cdae8963075044129d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `919b12a048a4b42b52b60eae983e85864ad00059695337e4550d4a7a984242b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2990774ffe90dea4e4c5229354c578e18282d1b58d93845952a633e8a6383656`.

Reviewed 4055983 against Go 1.27.0. The Unix and Plan 9 sources use raw prefix comparison. Windows first performs that same raw check, then compares the prefix after applying the pinned ToLower mapping to both strings. The raw branch can accept a byte prefix that cuts through a valid UTF-8 sequence. In the fallback, distinct malformed bytes can both become the replacement rune, and lowercase conversion can change byte length before the prefix test. No path component boundary or separator equivalence is required.

The independent control checks 14 fixed native and portable Windows expectations and 28 Lean profile results. It distinguishes lowercase-only behavior using the first byte of `É`, simple folding using long s, and raw versus lowercased matching using malformed input and Kelvin sign. Additional cases cover empty prefixes, a prefix ending inside a path component, NUL, and distinct slash/backslash spellings.

The comparison checks 528 boundaries and 60,000 samples per profile using seeds 17, 2718 and 65537. The Windows Go baseline reuses the pinned portable source body with its ordinary strings dependencies. Native Windows and Plan 9 execution remain outside the local test matrix.

Run the reviewer control from the repository root after building the Lean executable.

```sh
GOTOOLCHAIN=go1.27.0 go run difftest/path/filepath/has-prefix/review/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
