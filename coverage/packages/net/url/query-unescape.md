# Independent review of `net/url.QueryUnescape`

**Verdict: FAITHFUL**

Evidence SHA-256: `8aa77aad343a11426137c8bb439288a6bd1e186c5db425e6aa0a5c89f89a15ab`

Go delegates to unescape in query mode. The model preserves the typed first malformed escape and maps a raw plus to space only on success.

The current replay passed 71,168 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 9 fixed reviewer fixtures passed against Go and Lean. The malformed escape control rejected overlong error payloads. A supplemental check rejected preserving a raw plus.

Previous fingerprint `0c1f257090be2f83e56e43d94b000b6a48cdc8ab40f773227ad0c8d0859f456c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a082146c73d3fe1e6fb5eef3ce56be8854f030b9d3c0105975d70daa8fe0baf0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d2471163314e270c0758c4e23dc24757d61e53a29a014ca33a30a28adc232d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5efc312b4e017418e907844e41ff6e00f070e990985b8dd37fa52b4f4d575c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bcc0831d6580aca9bba32acadd4f327b03391b28c8ad259921bbb9cafccc5320`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `014b9ca70deb9f14575ad471ad8a192864f84e6e701732e7e821cad42b1b687c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `409041fbe4aad60f75a8be072e1701027e9e526db990213095fbff151d978e62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a695550f2566d570f28a0a2e09a42498792435856436b538f953e250d9166b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7dddfcbe6efdf55d7f48f2692ea5131e2b0695481b9c92d0372230afaabc2e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3c99af4d542a417dc784bc8ad8a2f48dc9b07092c5df13ff6611ff8ce54e55c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be03dc0a383fb30ed5ba47003916f4c7da62116a790fc58863b5bf3270cb6bd9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e1690899624c38d5c83216b14b0ce5ef5f0d09a0e7cfd7cb5044ca84bf233db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e9cd326d0707dd7eb0528d9fe2ffb176f7f5dea37edf319bb69b21a2aedd3f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2439b4a2167ce1bcbbc7fab24d5a0331a88ab880ecce7c89a4c89955e0ffa9f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d14ad14d7720e1f8edc0e5c380d423cd4c58959ad4aea2b9e839d6754bda7c88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0887fe1bc9c4a4318f0c1e3309417ee139e716dcd023b694eb55ac56c2a7216`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8959a92648af3b79ab41d91b25f837d8385aede9a06ef6e73396b071c11cc15d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17b3e183338acb1c44eb693206ff7acb1d49a2f00d926d2045822c39d1692181`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a07cb720a375bff9dd1c52fe72fa1d26d047c6c60950dcc24a7385df4b09418f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b4f0997236f3b515d548a6d1b6b30a7d8a07ad1256c0f283d01d58b3b27880d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df3071d887d0292bf3c53c9d9b53d315e4ed833fe0600ef89d3e6d41e244d104`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bf0b3f45eb8661657d1136cd54bda5cfe68275f86ea32a0f94dff3e89b37f0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f80ae5b650176a514d6b7af0b734df6029abd8eb5d733d65c18cfca7080a320`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8af99c1b6d84689d13b7f9f742736c11d34cb8e952121c1bd5e10f58340d01fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5454a00fae76a026ee5c0679c57192b32d5862e39742ad4bcf8360e8d8f7b30b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1d562a2f35148f318e450569c0525036720b20acb9fd603da56c574ca99e1fe`.

I checked the pinned Go 1.27.0 scanner and byte reconstruction against compiled Lean and the exact private or public Go call. The query wrapper decodes each valid percent pair and maps literal plus to space. An invalid escape returns the first malformed sequence, limited to three raw bytes.

I ran `go run ./difftest/net/url/unescape/review` on darwin/arm64. Nine independent literal rows matched all three native outputs and compiled Lean, including typed errors and raw payloads. Four mutation witnesses distinguish converting a path plus, keeping too much error input, accepting forbidden host escapes, and rejecting an escaped zone space. The author comparison passed 71,168 boundaries and 60,000 samples at seeds 17, 2718 and 65537. [Reviewer control](../../../../difftest/net/url/unescape/review/main.go)

The domain covers raw byte strings, observable decoded bytes and the first error type and payload. Error message formatting and allocation behavior are outside scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
