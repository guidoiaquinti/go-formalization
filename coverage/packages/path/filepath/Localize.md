# Independent review of `path/filepath.Localize`

**Verdict: FAITHFUL**

## Current revalidation

The model validates the raw io/fs path before platform conversion. Alternate device and separator behavior is checked in model profiles, with the OS predicate supplied. The pinned Go 1.27.0 darwin/arm64 target comparison and reviewer controls passed within the registered scope.

Evidence SHA-256: `73a608b7bbba439b93445c4335819524bdeefebf285bf512a3b2b1b3c1f2d674`

Previous evidence digest `b56e60239a1f331380f4d4ec78cbe2746c885855d9b0b48d9abe2635cb8c51af`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `365d1a7d06493089237fcd3f2225ef307c7edd4b28b4d5e72cd5c84756ab146a`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `7e68fcd8e50088b389fb7b5ef789643353e5bcb06228fbc4c22bc9d7ce7f01af`.

## Independent review, 2026-11-28

Go first uses fs.ValidPath, then applies platform-specific NUL and device checks and Windows separator rewriting. Lean represents the input byte validity, individual components and supplied device predicate. The comparison covers 533 native boundaries and 60,000 samples plus 21 fixed profile observations. The control distinguishes using only ValidPath, substituting locality, omitting rewriting, ignoring device outcomes, and accepting the Plan 9 leading device marker.

The differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. Alternate platform observations used the recorded model profiles.

The preceding evidence digest was `5d9f146f757e880bd64928a358b8a6553e11258e18dc82650adc4adc42d3bd9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `854dee22d9986c2644707bc7f91824e0c5a5ae762cc947fcd48a7f214cc193e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0d643d0870f9220ae529769e602a6227dadd613e04a40f46757850d61040b94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a18032b5c8d091102edad499b0d607540d02c952d310b25b5473492c50e4e59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29749ac5eee835dc778a0a85821de695b1a2e78f1095364e3549c570ef68533d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17b3be9954d048c5aa14ac709005bd42731ba4a9e488e4937d104a01f490923e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `668485ea9fa5a4a527dae4e544aa490810a61751c4cdfd9da4f945e0fa85d45b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa1928d13c402cc9651b66adc3e92f6a78b4c4775cfa8e4387f1190489b35e44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d053a9b0c91bd91e3a103044df6ab3a98f9b95d1d4d1715ec6695f3cfab4e99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39e4bf633fb2aa7ebc6296b9ae7d74deec9036832d9fa3e56244b21a22181b27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc2e182a0f5f5b5ce3acdcf79d0a5da934dba4846e0ee0b477286976c2ab9075`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8f8e89414ffbcbdde6a2a1c62eb32479862699bfa46d1b8d4e9181169843e92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb7de51353ee96c51bc43e1da576d94a99da8005036dd256e75a32313d4669b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be01fed1ee36c348d85e4f37731daeae517411d1859370c78b0cc36a11fa4a0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cd05f5ac655afd6b0c4923c8b8b783ad9f8a8bfd11946d848660b001a5f95ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3aa1c2ad2c7d7fdbce0c26be774bbf3a4e8c24ea5df0597585d0824d7a79a665`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ded3979bc78e24eaa94ed88f3ff312e698c541d7a7571f9398e44eb88630805`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72f54a01902c15d1906593a383dff784f9c6d91de59e943b8dbfd22251baf50e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb9db33fb331f787c48a48440ed73d67f6291100d5651574bfbc89d682e98486`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aabb99d5a63e1d550ab93e69803a02ecc6459130c7fbc0945457d52a2275f416`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b941ea7e1a33e5ae9879ba6a116a669fd84b6583856c85963fcc58ae4557072`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69711cc8713da39115c3c749c0b42df26e04eeb978c56216d43fb55eeda92ff0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5321f22fefb0fe4b64431c0f930cb03bf10ceb9ba8c0139e557695e8fe0421b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c9d86a627f0e256b6c9d00b55597d88ac6839d230d66b1f3a1e12e590f4feda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37129e92658f0cf59bf1abf7dde656757128173f8cd2a4964afa873c9603263e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `304a8f875e440cbb5d73fbead0745eff9bc4bd18671546617ce2d0f698ad25e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d73d072a23d3c093d34ab496274eac7d4a2186fb0f7e3b3950a9711d869f8e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `689f277bafebe6d6b9e22183983041ff5fc41ec849f02df0874c72726d0ab306`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8e6b8b27810475493bea82ff0f043ec4156a4c0d674e8b690b35036157dc0b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c64a4f859470247e1847d3f4125d35fed6c22b0c5382bda07b0ad2c80c4d89d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c4840cb3a78776e2114572d6158500387bd79f3d0d4506bf5f4bb8a286631fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f6a33a6c8c83fba9e28692f74b163579a2ed7f778ba272eb7495cab19b652e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9536f0388fa430fddcac73cb049f3739d12cf1f1d13494eda5f5ea659bdd63cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `722fc2193c3041fc6bdfdfab6855c10af0226a5e13159bcbd976fbb27159d726`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a970344eaaac07842bed729f3d7a8191e1106415bc8f6aef51ed4988687a774`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfbac2a3ab92c8d4890b6d2f7b05eeaf53a312c94a98e444c83b2762cb737b51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30c1dbf971c6843ab7a96cb27622f4d578d7adfc66e1375834fb18e651e829b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b32dc670dfe108abed3e5a657a43c49bed43e539ee65df68f0617c1739e25ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9313b60c63c101e894ca4b0591a500f355ddc014329d1a268008a86ded41c2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42db3056f428aa72a6899697b2944efbf57c45783cee167271cee1129bd8cefe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `091c84a0efb55fc942087e53d600e6f31337b28586f43793e36065eec2fe6cb5`.

Go 1.27.0 first requires valid UTF-8 and nonempty slash-delimited elements other than dot or dot-dot, with a special case for the whole path `.`. All profiles then reject NUL. Plan 9 additionally rejects a leading `#`, while Windows rejects colon, backslash and reserved device components before converting slash to backslash. Using the Windows locality predicate for individual validated elements preserves the reserved-name decision because valid elements already satisfy its other checks. [Model](../../../../lean/GoLean/Path/Filepath/Localize.lean)

Pinned darwin/arm64 matched 533 boundaries and 60,000 seeded cases at seeds 17, 2718 and 65537. The author also compared 21 fixed profile cases. The independent control passed 13 native and 30 Lean observations, including malformed UTF-8, actual RuneError and noncharacters, NUL accepted by ValidPath but rejected by Localize, lexical dot validation, Windows raw device-predicate arguments, and Plan 9 leading versus interior device markers. Incorrect variants that skip the NUL check, substitute IsLocal for ValidPath, omit Windows conversion, ignore or alter the device callback, or mishandle the leading Plan 9 marker are distinguished. Native Windows and Plan 9 execution, OS device-name detection and error object identity remain outside local evidence. [Comparison](../../../../difftest/path/filepath/localize/check.go) · [Reviewer control](../../../../difftest/path/filepath/localize/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
