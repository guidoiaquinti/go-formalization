# Independent review of `path/filepath.SplitList`

**Verdict: FAITHFUL**

## Current revalidation

The model preserves empty fields and platform delimiters and tracks Windows quoting for the alternate profile. The native fixture also checks the empty result's nilness. The pinned Go 1.27.0 darwin/arm64 target comparison and reviewer controls passed within the registered scope.

Evidence SHA-256: `6bb2e23c5e76dc4a414c0afe23f734d7c961b2f3608eb6a30377ebf2251d45d4`

Previous evidence digest `2a37354f5e96546ac3528e19c2a4f1b00021933025155befed5330591989beb6`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `26f60f36a1efe9793303fc19d36762ee082e9677e211d77129791963b8f5a7f3`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `cb8cfdd6dfadabacdb992eca57f0ebea4de68a3cbe074b27b24ee69ce38137ff`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `6376553340afe6f96b4c660d470ece60d00f71eb73c09f1d4d241ebde086cc9c`.

## Independent review, 2026-11-28

The public wrapper delegates unchanged to the platform splitter. Go uses raw colon or NUL splitting on Unix or Plan 9, while Windows toggles quote state, keeps unquoted semicolon boundaries and removes quotes. Lean combines the quote removal and scanning without changing field boundaries. The driver checked 524 native boundaries and 60,000 sampled paths and observes the allocated empty-list result. The three-profile controls reject ignoring quote parity and using colon on Plan 9, with four and five failures.

The registered differential and reviewer control passed on Go 1.27.0, darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The alternate platform cases use the recorded model or portable oracle profiles.

The preceding evidence digest was `7a857dac57a44e9f613f7b6554eabe9e12c61d3d8e7129729793b3c779e640c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `443e32ea8e9925ecb598093696153b5c4907e922e295533aefba107b06b9e83b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `955941eb598a629c07ebcf8486c0e919a68a3d2a10e5de692bc682cad6b6a945`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af3bdfb0410e5004bd58e3f3a16cbd19a25238b92aa9c5c6d60fe9c9c6c52b37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3d258cd0a584c4457dc28c819b2c348e83c058e3d004bc1f99271e07ceae121`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8da0afadb3292cf95d5fc4e0fe27f451cc3f41cc6a037a946e6e8e77bb7c805f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7d6d219ae4eab79e1c9c895dc9b88556467e9721b2c412fa6f5ee9d491d5f34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f8508cb41ed58baff11ece7b8021e9ba8afd4b5e427364036c9ec15891750d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c269a6d51bf64668d3077d923e8858cb9138264a6acf56419f49c5993f4158d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d448e3003bbdf5f4bbf9cd9164a69fb9545be584443758018d50e85456a92fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bc09725ab710daf1f6fe18c8194107f737f4ca34bdc0055a369bd3e6e89a78f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bd0b9845e15c2f04e7396b3925dce60aa80799f1d13c4ce6535d49f1d5ade0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `205ef079b8d99c73ec54edd9c51dd7c2b63d9018095c20e0166d50af15fef575`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d6ab347bbc30ac3c66f206aed62049f51207cda2896c171ca551f3f367821bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a517166786e40c2877208b6724e1d7150a2fb044956938f2fa7e27dfc846709a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aaee7cfcbe6d0d5cdb5a76963fe06c11a9c2cf75c2cc1630aba80956e3ec7bf9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d67690fe44ed0ce66692c655ddc3f2234b070c984d7518dc6e3dc36b94878921`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afdca6631dab8a972fe0348811798b8f3cee4023e86a09ac7d6ec28eddcdc2d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b14c0234392f8d229aaaf642f09fd4c92e7727bbc58db1b5dbdda614039ae3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1408dccf98dd31528b5218d6c49ada8eab9004a6f26e6d4b70639c64b8c209ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8efff0ab37925b8e2a5137f71c86184a68607cc2d686cf62c3ff44d594a5b19c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2054b39be947db3b0544defa009fb101b723c645085e33cd9bd9109ed19ef3c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `649471427b556389c416c21558d93649939fd4ca4c6d8b4bb4b17f37ddc4c4d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de8abb27730e6a0730983d318bb7b8944d059979950e20bd27e28049ef7963b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c178afe6d1980840becb3721584cc1b5000f68272327508ec7ddde59680b40d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be5953502c271fa3c3a2fc3419ba9d5c2e8dece5e40e9e52d232bd72c316eed1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c76d4e46d86266fce399a1c5f5beb2d7ef6ff7d6cdf3c0b0a08ea8767a8fa742`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e618d8b8131cdbb5ec5ffdbd56d1776368bf781821a74614c08eef0242d7d26b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b706e94d47b4e9a06792bcbb9ed5b96cb96b7101642fdf4dfb037c0f2880801`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74d7b36dc7272f27dc1db2e4e3f5d31e2697104a2035cfd0d9a9d92af2b2a721`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6de8c18c77c772c6c3808cbc295843c6f4dd83a1e11bfa7e9b6981a6335b18fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9dd85689a713fa04dbf8788af057494c9b60ca8688d7958b82931c605072295b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf4b11f9a75d63717a538be9533d3c80656831bdbf19345f6e2f3010122e1658`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `871e8a7729ae62ee7a46f5521bca59e83dbcd2bd81c768c260dcbe30efd071b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7f722ee52d8741d9db46d194bec10a1a124dcc97d252e280fdeb462a1c0c69c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18209b7446563a9efeb46049fa4c7443177cae1af442cfaec2387da62a1819fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `257fded419eefbfb1745effd44772fdd736c43619c8789fd251e6a6ab1a0b949`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31a666e3c4bc594cff555ae27d20fea7cd1e93acd27ec702021c09c0d6cce04a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a29e2dcf2ed82ee6f24793e26b29f5b9d2afd7d2681830061471ce945f6caa40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f810da22e3372c060879344ac2285841396da4d48c4b95c82b34b41c2ef7f87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fcfc713ee7101006ea834416abc31c48d5276bc7e56f2cb4add236979b5ef030`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f11af362b6f4546e965735087d18ebf05b0fe9e1c8cbe842e19b3990cd995fc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3f12e234e7c9ce88c212224a0dda09e288d668cb4db6ef4961740f42c4cdcd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b20767fab6d1dc6c1de48cacc96fe129aebe8449ad1e9188aeb8377dbc809d5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec006dbd36b28223985831858be595cc947de0e9ffb356a65ab517940ab7ec00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca4cb496efac6f83709163e66bd3a63537ae7b1af224099c59bb983458c30ad2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `072fb510fb8f9199711fb2069298a8b0e1078ae11deb51e34f9dbfa41f6aec4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f1e1ac246406b5301963b9e324a795e3a45a20d8f8a347d1317b5fe6206894d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cfa469d6cf7c936f3e1bb9da4f6c1ff3febe047f92264aec4d838322158b3cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee5de8c0ed5a9dafdd6434f5b5b8287d7d3cb0dfb69d727cb3bc62227e3bb6cd`.

Pinned Go 1.27.0 returns a nonnil empty list for empty input. The
Unix and Plan 9 sources otherwise split on the configured colon or
NUL delimiter and retain empty fields. Windows toggles quote parity
at each double quote, splits only at unquoted semicolons and removes
quotes from every field. The Lean parser combines splitting and
removal without losing their order because removing a quote has no
other byte effects. Unmatched quotes continue to suppress delimiters
through the end. Backslashes do not escape quotes.

The author comparison checks 524 boundary inputs and 60,000 samples
with seeds 17, 2718 and 65537. The independent control checked eleven
host Go and three-profile Lean fixtures. It asserts nonnil empty
output, both quote parities, unmatched and doubled quotes, leading
and trailing NUL, malformed UTF-8, and delimiter bytes found in
other profiles. Ignoring Windows quote parity failed four fixtures.
Using colon for Plan 9 failed five. Native tests executed on
darwin/arm64; Windows and Plan 9 were checked by source inspection,
the explicit expected fields and Lean, with native runs open.

Run the installed control from the repository root with
`GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/path/filepath/split-list/review`
after building the model executable.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
