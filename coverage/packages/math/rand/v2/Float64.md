# Independent review of `math/rand/v2.Float64`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/GlobalWord.lean) · [Comparison](../../../../../difftest/math/rand/v2/global-word/check.go)

Evidence SHA-256: `fb18fb20926be62bc5da9df657db2d6e2efb3fe6c401f0eff252ed11b664b0b2`

## Independent review, 2026-11-28

The Go global wrapper calls the receiver method once. Lean proves delegation and preserves its exact low-53-bit numerator over 2^53. The native injected-source check observes the floating bit pattern and failure cases. The high-53-bit alternative fails 64 of 68 controls.

The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The comparison checked 1,152 boundaries and 60,000 samples. Sampled cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `e9d07170bc60e9a7233f27ccbb693347e41cedebfdfe9bb8d9e931c157872af5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4eace31f6b0679933bd0a2c899c7ab381be7a64fa0b1795433f6750ba75fddb8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc4a380f44494764d315d0c3b05b872353bc53eca406231e435006b2c3652717`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff72fa41ad6f71a2a49675eab7d476c18d05a771f86e3ae820d5b9ce254516c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62d23e8398a7f930144eceb8ea81e1bc980dfc511e679666bdc65f3ae9d4c67d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1a935946e05bbf832bff71251625c332aaa14ba7d4c2b4279e0abd404a4e5c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `265f8537ca8983d5eb713fae053cde32ce604ff13f5ee36489e3a0db86cb651f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ca0961103a4882266c51400a98e1704174fd1033ac906686f8e3467b4b5a807`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40dc77215018a21fb44e0c8c565f456a68cd5f0693af4bdee801cddc5df5923f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e4990b474e6338a4c782a848a740bfe0e6799f902c29de92c1a0b033ca65dee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d9d2b06ee62aa869b98e0d825100c93a9b06f64212080b02fdad7e38aa136ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a10dde811575577f40129f8c331c50a628f7bd26a276c7b014fb123d0fbfd74e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f03773fac85de4c7bc79573b18c4034dd25e626603ed6561c298606b92e325a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa2fb7b04262bbcfa2f94ebcb05dc2a91fcbf2fa193cf3729c422eaeb6aa0f70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f08da8d1a0664493ec3ea63030e95599fbf3ddae0b814073bcc5f31456ab9fff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `646799f1c79a04779a5dc7fd1f0fa56ec907627e1af365c2c025d8bd44a8837a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d33f0c9f0063b35b5c96755183d0ec06ca8771f108a8f8155868788ae03a1659`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86771b17a218e0c9699262fe3eae1f1914eae22e2ba596d7898525b8a0c39ec1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c83187510d1eb20c511f601d8955a5516728ba9823ea2d66e294a3a8bd58058`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea4b2586331145ffe93d8d0ae82c480003905bacab2a5782a23c8de229881aba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29a595192b6efb5c27ca4d7b8eb34899f17a161976f466777908a7f517e5a4b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78aca47158ae676a6e473a24c6bfeab3617fcd9f44398adbc4d63e0e5a596642`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f84c9c44911bf84ab68db0b8bd87d926a2e5a513916d5e7b0ab17781d2628bde`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be2a60bb7236bf6a1fd704b313de92696377fe48d9e4488b73aee82a53d07b05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4580f848973b2fe12edaf3dd07ff5819b26a6f5e9b22fdbf99325ac3502aa6ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c08f7e3e98a975b5a12df5e3671a8cc7e2cf76ac487c2049da7ea397881fb5d`.

Uses the low 53 bits as a numerator scaled by 2^-53. The native observation checks the precise binary64 encoding. Direct native calls with a temporary serial test source verified one draw, exact source panic identity, and a nil source failure before drawing. The overlay restores the global source after the observation. All 61,152 author cases and 68 independent native and Lean cases passed. Author seeds were 17, 2718 and 65537. [Model](../../../../lean/GoLean/Math/RandV2/GlobalWord.lean) · [Comparison](../../../../difftest/math/rand/v2/global-word/check.go)

The review checks the delegated result and source effects on native 64-bit Go. Runtime generator output, concurrent mutation of the global source, and native 32-bit verification are outside scope. [Reviewer control](../../../../difftest/math/rand/v2/global-word/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
