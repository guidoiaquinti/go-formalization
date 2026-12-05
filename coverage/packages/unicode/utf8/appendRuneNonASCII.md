# Independent review of `unicode/utf8.appendRuneNonASCII`

**Verdict: FAITHFUL**

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. All 19 comparisons and 17 controls passed. RuneStart exhausted all byte inputs. The word check compares both Lean widths and executes the eight-byte Go path on this host.

Evidence SHA-256: `347c636d9af8734b9ca0b3bc48e66a41de78c5e7fe9cf22dec7224296930903a`


## Independent replay

The Go switch includes direct ASCII calls in its two-byte branch. The Lean ASCII theorem describes the concrete two-byte payload, and the complementary theorem preserves the prefix and appends the scalar or replacement encoding. Nine native overlay fixtures passed. Substituting the public ASCII behavior and skipping invalid inputs each failed three. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/unicode/utf8/utf8.go#L418) · [Lean model](../../../../lean/GoLean/Unicode/Utf8/AppendRuneNonASCII.lean)

The comparison passed 286 boundary cases and 60,000 cases across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. The registered reviewer control passed. [Comparison](../../../../difftest/unicode/utf8/append-rune-non-ascii/check.go) · [Reviewer control](../../../../difftest/unicode/utf8/append-rune-non-ascii/review/main.go)

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed for this declaration. The control rejected its altered behavior. The registered model and evidence continue to support the scoped claim.

[Model](../../../../lean/GoLean/Unicode/Utf8/AppendRuneNonASCII.lean) · [Comparison](../../../../difftest/unicode/utf8/append-rune-non-ascii/check.go)

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `6dcdab3fc138cb459d17705e5aafc8ea30d1e7e099094cf24402b003fbdb211b`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `e5b379833914bc4e0dc7ca7b6311314ada97a7b6e2b7d27907e8032c65c55ba8`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `9231f5016765592bb46db41aaed55091939fd26bbad43a76205d12eb653825f0`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 19 differential drivers covering 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `0bfd0eab5e4cf54729fe6e6d6a9f2f39d6aaad7943e7b788b68fa3e131d40e9a`.

## Independent review, 2026-11-28

A direct ASCII call enters Go's two-byte switch arm, so Lean explicitly produces the overlong bytes with upper and lower six-bit fields. The non-ASCII theorem links the remaining branches to the shared scalar encoder. Go passed nine direct-helper controls. Using the public ASCII path or skipping invalid values each failed three.

The normalized replay on Go 1.27.0, darwin/arm64 passed 19 differentials covering 20 entries and 17 reviewer controls. The comparison exercised 286 boundary cases and 60,000 sampled cases with seeds 17, 2718 and 65537.

The preceding evidence digest was `65e8c22f1634b071b3532609326e42a63e286895c05e9b9805bc206cb0ebf478`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1eebfc9b3112fda8bcb910df42227914be51a201316f4f562296004aa48882f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b576b93a5d573062664227a9c82f51e5446eecaeffb5d05e433c40d7c46a4bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a2f3889af990974fe3e4e84da49a1d1b022257eaf690941ed07b654c87fb6c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54f2ce035deaebae9c15c58cd6acd5807657ef8c9182db12751975f4e4eba427`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ec1bf0abd937a9f2aa728bc0ffd75e125d9b3ef23a6320abf7ff9482ef792fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04593f888ab6efc812e6a62170f074b02ccd67b04d5ff818165497d5f47481dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acf8b7987aadec633be0601f6ffc83c40030c74162b78a5aa35c8c760744923b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43ecfff2e06e386986c71af945fb5fc685c19d948cb6708c0dbaef7f1682a7b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e9bc42eb219fe9f98e242413ef623787b901d15ea5bceb2df7106d953d0f347`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `838aa0e7d131b4d67936ebf299ea1e3dad5113b30fcc3bc9fc5d3cc198c66109`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8ce7e8411ac93c468360ecb5eda99fc46fbc26721c742d2089b1cb657135b85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5cb9e5c912d27dba523a86cce15443b1452fd695251eb6d49787f831cf3cbdcd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `275fd4a545b1bbe25420d8b8d113d32c2fd68969a59126203ee97c7cc42c7d72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23d45790c6c486f8781922646a99b62783b3714e1edb054fbe6d7301f3cb253c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8046b4972883b5020bc454bf92d38b4d31ab9dfce20f8fcf4d40077df2da8fa0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `796a971d1bec9e9fe51553677a9c7e930a27d07b691632e287d4d9c1a84deeb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05e72a01041c116b2319d016c9b140e2a36592efbcdf21ab3856e8cf142c0ba3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6571e021742298de53f5d13b045c3700c593b53ad949e9176c86bd49212d3ec9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e874d6e4f2927e26a95b7fa25cf66268d9f2a2a8b7096e5b269e4dd21b5053be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec0f70d7ab9da87e19cc009b9d27268eaab15113a2ac82f15b50fd3b3255d476`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6365ac8ed32230fc84b4556af247dca180a616f72fabc7a3a46b3c887d2d7d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b653e635e8dcd5382c81c9c776cfe9aea3ad306b5bd70071448e59b90f222388`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3526946574a0e2cf69db442caa61e7c195fe581e2371babcfd688e85640ea261`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09e0450c7fdb4652e4a7a21de84b8466372c40792b09fd7ec100154939e78da6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08dea97ca2eaa66df0544bd6b6580574619c95de2805727c2d3f300fc7d5633d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fd914f78e8aeb158d97078a84bd13017010e3b3ca40395c54d226079ca5bfd1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53eae0d2940b680f1c7cba72f3b432ee9decd1a67c3e21b45754de92d3392d65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f2280b6a70174c68b6098187b83c6aac9a7c0b35d17e94d482b16248b4da5a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f1de1dc7b251572d5d44b81da17628c832870938f1392f1e03bc575e1109263`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4cf2b5dba001e8a4386780d41ee549a806cc7b853f585ede7a7e68a2dcdb770`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `edf7d0c9432bffb2a7993d10a7fb386003b52dd4af9cc778120acf5ec5776239`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1e9787f7a13c0c8aeb01281f53a99e18c0e2972adbf12de08719fd0e875aba0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5420c70ff39295446e30eb6b0d62ff8d99fab81fffd317f55ec9262f37ecf140`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3c29a41762996449fc4803255cb09ff0619555ce2f8eb99693125858644d921`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `942901ecf396c6ae5a9fe98004d44117a4f07f774a5b3258dce4f4439dda2b45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `452bcd5daa305e88b1cab5c9a2563f4f0fc45bf3f188d769ff4503643a702406`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a796a71a34d9ddcd450d6935a2d9e8d8d18639f6b0c87723e17f1d7ade6608b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47c76d20c8ae02803b2a6e550b0f37fbca28d25c9c03881c7088b2928bc7c28a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75872134977179ba5df415d973370c111d128346ce3bad296aba801cebe91ac2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4805d816ea1a11a161427f14c60b9826284b922c31ac49d74157775d965ec5c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1053e2cf7c3fc3fe83cf023d2c1ec3ac7f6fe244ac7c8387fb87b5a64eeec085`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d6c0d809669adf963c1f2273d72614afb8c58224040f1f84fcdeae7162957d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6808e227f2ee4c23b7d978d06c1951d7b0c50b2c4f908804385545b2196cc3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1eb78ceda40954c635a6bb440f1acfb9df4a869f9a7ca833edfc74ff27493212`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88a21517f69995c70e1c8bb313473cf18470495711659e69d0bafe5af21a4712`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bae07b50fbf61524e1fd635ee00f2c2cc94393754f6e99b8ca377fb76f28ae55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa9fa859de9bb84c6ea0a2b079fa595e9d9ab06e9da63f01dab801fbdb444ede`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d5e26149ef37caf1bb246b60645b0064083b226f74890dcbfdfce610f02e699`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c8a6dc006b664ce1fb92f248c442a699f2fe7cb91095bede2aa9f03aafd5726`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98570444a6b3d3864326109afbf3ee379daac56abcccbc42e4c512f4bb93fdec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f145532317e78d062acb55addd75a54f40b4d57be42c87ca36fd578d5d18aa6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8d607b9ae43d9be46ad50d717a3a4e206da0f9fb7345de0f134deba380cf967`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32b28ac11689cbc4f142aedca7666e5c7ecee32409a4685f9112d00996be7bb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b5c85979c71a829be3af2c612e9bbc1e3acd3a2a3627901a2b94a4fa372fed4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01644dd0cf8be189de42fe01241ce4b0f2dcbbdd54ced0c8f7cb3cae5eb22a52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8b00ddc73690cc9d069503386db5b845e0bffa35b73bfa9f4fc31e1a22cb348`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8875cb2ba5b31d2662a0f9feeb48bb6eb9514ac2a889ffe370604f7d0aa005ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62b3dd48261ca45942bb902946ee47b2622c9942387706de43c0bee2d589d51d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ddc4a9c14923cde8a933b402da83d9b5e8a134f5525a9ace8408ad9dd669c61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46bbb331f79e0273f62b2004072f705e4705f3ac14f6a81486a91d0bdeb4bc17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77b25621adc275ae770863a22a3a1c9408225420ae071bbba385dc98ac8c7256`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0ba1a3bf835eeeb119156a812fad2b1ebc7b4dc85214453945724afe52d78f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ad7a6f2c40297341793206399c6d7ddc37ac158bd5eb381d9a08ecb8980a876`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e60c1bca9ced6f38af45d3946caa3eda4723db0e7970b73ab2cfacb759b9be3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab0289781d66fe178980e4f34ef03c661dbbb21931ad0e63e87ded74eba8ce4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cae486f8c520262552f48a34e12e4829e9a6b9f00904e2b7a213abb7685288e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d91bc474b93c96afd8e6ff90ad58fe242b2b4a5f2b7a12b0517efd27483bf65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f32c0c5d8530f092ba715b8232f21e09e160b1059b25a1d28493d9faa5f6da8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61bcad582b06ec502b4f4f1e5fd0b2f05c2d37bf04aec8deaa298b69a1eb8ce3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75ae31bc95f5de922d81c052a7f9b2bbe85cdca6d6e149a6f8b2a54c77ad32df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5295d5a610ba556e61615eda5d2d55469b761cbbce3d0d9135463d46ec955437`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e61167be8a01d05afa33f313c5aee01ebf82589e1788cee462f264e2104ca40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f0cfa28e63b3abd627388c11edc1dab6489799084d14fbbc34cdac79320fff9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9182fe2b2de828eeae8063a3b06a064f455ad0bca1a0c4e13a6e375479b8d38b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `167598a8f5d6f5818dd8a9c2821e239783d422dcd67f56ee335127184ee3190b`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b9bd25f40846a64a09bed09cbd1d3627dac5339e6465032b064a8df84ce299fc`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e972c1e53603cacc9cdd22379bb8235fb60d5b8fa6889d5a8956c84d1a9ce98b`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ca57166f83edba2f9eb9f0b8a8b0ee3a3c0e1d509269d31ae9e379d1b39fdc8c`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1475dd264d022e29f7e591ecaa5af3593b2d49b746b4292ed35b02cc529db243`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8cd1e3c5aeb30e599fdcd617afc6c9cecd9ef066927408ce043466c730e3d86c`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `64177ea817056d4f08853ecd7709c2445c6bb188de049253dea141af637e7322`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ab8b35d290939682310f121568a117f4ee60a35b040afe67e9307f6775bc529e`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `838572b56760c2fdd06bc74a2b672d4415cbb6b201874977ea56864f2fd9b26d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `39f79faaa131387f81a661db96467ea61805cd5e262ddad720bb5cd624e0fb41`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `32a8b5324a788114a94f3f4f22d40a931586426fc54e55546badc8d9496ea93a`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `83c984f10c9c05831c93afa928c953037bd9563167ae1f7965758435d801c812`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `282e7483dc1d3d35e09c8d18a10d1bb3139b0e9737ad00939ab56550b180f0fa`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d8e99bd5a70071be50e8ebf1bfe615f7e09795e8e05ee7e327fcc1114ecb39bb`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c51bce342be96597fb8d63d97a95c0cb773e41cd1fc86baa3ac5fd79d3f55728`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8b2dc8d9372da9f86bbe14e31517dca81eef2b71558b47540db60f642dfacba8`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d167157cbabf917d4dcbe1430d67c7478a3228f1d99fb6d122600cda0b5d465e`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `486f044c076cca0ae3469c85fe7cf6be5823e61f1b3bbc89cb4bcd678418f392`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2fa23b602a045bed40b3b414cc24e5650d1d802a55050eb64d6c5754f6784ef1`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c07688f679c3af6e241001ce34b48e76ca08b5b0eed4dd1581e4c37af8371f68`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eb90f2886bc357f7aa8329f5b77a51fb2b4cc87c6440a39a9ed111c2b1534807`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `425a40705641adf1ee9f85fde252ef35a10b41be7d7afada9d4b68ea2b6edfa6`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `31d03d0c9442e999192f127ccc422f96eb57fbd5ed717560b5eacd4236a64dc2`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4fdd899b8903418bf058a5f25d6fe40ab52d57655dd210aa02ae71cc1627bd97`.

The private helper uses the two-byte branch for every nonnegative input below U+0800. A direct ASCII call therefore returns an overlong encoding. The public entry point handles ASCII before it calls this helper. The Lean theorems prove the two-byte ASCII result and the preserved prefix and modeled suffix for non-ASCII inputs. Negative, surrogate, and out-of-range inputs append U+FFFD. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/unicode/utf8/utf8.go#L410-L430)

The direct same-package overlay on darwin/arm64 matched Go, Lean, and the byte oracle on 286 boundaries and 60,000 samples with seeds 17, 2718, and 65537. The boundaries include all ASCII values with two prefixes. Run `go run difftest/unicode/utf8/append-rune-non-ascii/check.go` after building the registered Lean executable.

The independent control passed nine literal fixtures. Routing ASCII through the public fast path failed three. Skipping invalid inputs failed three. Run `go run difftest/unicode/utf8/append-rune-non-ascii/review/main.go`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `9c4c6c5f505a542d0958dabc99cf4ae35d9830c9201347dc53c7475f62980a48`.
