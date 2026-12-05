# Independent review of `bytes.Buffer.tryGrowByReslice`

**Verdict: FAITHFUL**

## Pinned replay

The full `bytes` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Bytes/BufferTryGrowByReslice.lean) · [Comparison](../../../difftest/bytes/buffer-try-grow-by-reslice/check.go)

Evidence SHA-256: `f7dfab7b2d70c49e8959b826e9fce3375e941a462c2b7eb509274b8e25e0d71d`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c0516ecca02a6911bab6f8bace8c119b86bfb5344d381a1d1c78ed0d76e83ddc`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `13e723bbd57b35b5f133f0856c074507b43efe54a7e30e470a64131a8ad5e495`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `79ed3393b007eed0c98d847d1a560d99fe870d3d296a8d8b58ee62105586d7a1`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a771e70eb31474c69ef160f81e0bc1fa8d77ad00f6e849b78e18250a8b2f32bf`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `959ccdee2d659366941418a291161d911ea26bc40ff399b9b3140bce00b3c21b`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5fe653b9cec914cf945dfa5eead76b2a1651a7ec2c3290e09c635ef7354816d6`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `ed74642f7205a929b0b54d686244d18c001b1553daae6a20592f43365afc5bb7`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `8aae130f065d2bd5503e9170092a6aca85d6db85aed5cda7c247e9f3f74abea2`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `b2a73d6ee6ca2c3439ef1d7acb6016b954e304f3e1a2426d8e71f11af4117422`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `b377139dc1537110bb808da797e3181e4dc23b66f13376bbe9fe314bd810cb19`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `bfc156d419a2ad8fa648f67905c51d8c84c4ff9773dc254a3b2fac65f9048421`.

I independently replayed 40,400 boundary rows and 60,000 samples at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 in an isolated worktree. The registered control passed with the mutation results described in this review. The scoped Lean model, Go comparison and control match the integrated files. Previous digest `59b028a79311264e00bb486c309cfa5c80b2b18a41d984a59aed09e7d2b91cf9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77ce998bd7bf95850eef809ab31c7be755950cb3852e17654fea282192f2293e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6360e2273f5f77b1d8dea8cd38659968c8d95b501ce2e926cdf4092e914647f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29950f74c75f3e826fa086554ca80c70d1c9d28160198f393763c1b5386b9270`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a37f24ddabd27a9f8980920805bf43ce2084006d1662958a8f88c9a94966684a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cd510ba446497f8e1ab191ae3aee41987e03a3ccb6629e0b84e1adb8b764397`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `801655d8a40b01fbe839fd838c6dfd4f3a782d09024dac0d27f4945fdacb0b72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a250dc348a69508eec4a277762c3f786d08921773af0ce76fca7833668882112`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8f8beef46722bce3e5a0a935fcb08cbc9a29561677ef8edb73779d46a3c5560`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8c8503b3b8ec67615c8e4e90deb54b92fba0d15c6de02940c11b158581a43cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5684f6353fe43dff8101ea84713e42b3e98131ccc2dd67d66a873a6b12fdaa2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `797e81057dc20b18024c03caba5342e94f3b33caf23e59f4388ea02f788d6f5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3ecbdf0d2a3d48f0a81d14200275baf0626f5c5211f01be9f65bfdee6986135`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d88046001598bb7ae8019830e626bdae9aa5c762b6e4330c29564c3be4dd9e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `952b517219631986d48966fc8a2d63fabe130cfcf37159fd7cc803379895393d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `151101edb6af68e020e7303425694bdbfa48c9dd2e2026b1a352574b33630f93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `190f9aeea7b9ac000e82e8b5e47e65fda7fc7089c83d1d5646786a32e45544b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49f0c6d9452f23231aa105149f20817153d4f1156f7bb6aaef4cefd905ac1bc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5cdd032e98dbc5e41bb5615d27ee918666e3a0505e82134dfdd1c56c854360aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1904b2942ef685588bcbe6b4acd878981605c115a33c5af648f3591d9e54792`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30d472b3112a075039d2832df3033f9b209562b1689b04efa0c609e535dfb8b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f6821ad7d297d3cb1ad62a2249983a5fa269e987c154caa2aeb70d091aca3f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87aace894235a39b651323273c66148f7dd10e6e51dcb242b0a1745cf1071ae5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce1f4dae5f5a5ef56718395cc0f45c6e647cceef264594b7425d0a5ffddfae5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fec922661debd64b2cb79d46377588e98bc2afc7dd65c023bffd0bbda1ff34e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `402f081b2f50d15986b653e2287fe33974113174e890f6cab78539a99ff89e4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cdf13251bf71bcfa156dd96478539dfb68542142f24f81389b83d2b8653b3625`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `852cdd318b165bcc033cc4f4710cdec38701dafdbf4d558018900a910f6d2a5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9178e75b07818695dbacdb64f1958b1f86e1aa54a553cc3b6c9a83f3e8bd0fb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb6d4a84417d8e4ea9a36685ddf46c6084dd4bfaeb884db417512a213b65b9fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `764ae5591c7370f08f8d1597bb4ec996bccc559a8414b9d9cbf697f11ccf937c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e989646982f13662d1e4aae0eab6d9d8c999c6bece2513fee0be1b3f4795b98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c58319c7062c1fa8a4d247f57093ff6152156788762c76dcabb4fa8f66c7d611`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea7dd59484671cd274f56d0c09c5248f6bc800a949733f028b1efe71c8fda6a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e2cf1e46d96131d6910adc1dacc81983d5f3ba7874b6fe33ca74b20348ed256`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4aa2c09e17bbf08a594f1aab9d9745d5b01ba23d8329b3766ab2082d4d2aa3d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1208a147ad79433a9ff0f0adeb0785d9dc1963d208cdd1498b7c1d6fc5aa1727`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9c3ee9b1cf3d74c0690c5639aa806aed827541783aec46284c859f1f924047f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f73b85864216bca81e8a6d0b42a72d39536c6f85eea8ab22db17c04fef8976fa`.

Go 1.27.0 applies the capacity test before forming the new length. A nonnegative accepted count cannot overflow because length plus count stays within capacity. A negative count plus a nonnegative length also stays within signed int bounds. The model preserves storage, capacity, nilness, cursor and read flag on both return branches and on a bounds panic. A successful shrink can retain a cursor beyond the new stored length. The earlier length is returned for every successful reslice. [Model](../../../lean/GoLean/Bytes/BufferTryGrowByReslice.lean)

Pinned Go and Lean matched all 40,400 boundary inputs and 60,000 samples from seeds 17, 2718 and 65537. Twelve independent fixtures matched both paths, covering nil receiver and storage, zero and negative counts, minimum and maximum machine integers, exact capacity, and shrinking below the cursor. Strict capacity, immediate rejection of negative counts and cursor clamping each disagree with a fixture. The checker also confirms the original backing array is retained. Results assume legal starting geometry and exclude concurrency. [Comparison](../../../difftest/bytes/buffer-try-grow-by-reslice/check.go) · [Reviewer control](../../../difftest/bytes/buffer-try-grow-by-reslice/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
