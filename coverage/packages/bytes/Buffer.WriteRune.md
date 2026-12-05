# Independent review of `bytes.Buffer.WriteRune`

**Verdict: FAITHFUL**

## Pinned replay

The full `bytes` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Bytes/BufferWriteRune.lean) · [Comparison](../../../difftest/bytes/buffer-write-rune/check.go)

Evidence SHA-256: `49b02cac6b6f6376d869a9bead687e7205f4d81ee0e54e7dd28b9cce3dc2b727`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `75bdadf546e5d0a0df2d4ed42ae028a2efc5cdc13acf8354c22f24853afd4e7a`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6b951f7a8d4a6ce58a35beba5fb168341b4a478928b4258bf167183d08abe7a0`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b531858ee6efa08433ba1c4b6e4ea76ad3487c4c717b08ad4a6a1750edf26eee`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f6cc491061582a0084e703492f873fd518f7012911fcbbf3e38bec072cbf45dc`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `fc4ce7876f4255e5e6446c693d526634f7cdf702ebb462d010a45a3996f7a51a`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c819e7c41affa431fa4862127edffc75565fb1fcdf67c859a6f04f4d4e667e53`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `474d092e2176556756f53a54b09a2def2e558b4aba5012b6640a8dd194c58d8e`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `bb97d3b734ebafb270aacffd949b28e9a105baf1e949fa120dbb7dafd9f957a7`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `97ae9243dac2a7af9f363d0bf3d75ca493ae00aea9a7cda82526fd4553250e9d`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `0f504e7475ff305ac0a8616931d170e2520a0f26c560cfe0939edff23065c915`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `bc2bb4630d7bdc19942f05ae2230579b4fca359041d2767e4d261964f32d9e95`.

I compared the evaluated model and check to the current scoped files and independently replayed 17,179 boundary rows and 60,000 samples at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. The registered reviewer control passed with the observations recorded below. Previous digest `f2c5445987b2056ee5af566130a9aa850dbcf555539fe5baf9fb814fc4f5ee96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1762a14cca3af1f6c2185689de13757ca9a43fafbfe93a445b9ecc4398b6d08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `102cee77ea687c05ca674a814cc9e79325a404b495ca1fce59fac68cbe6c6ced`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb7c5b4d83d1eb24a58672b1d72a74f72b2860a759268b21845038dc89e64c01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8e096677acae5e8310b925966be13c48c9a9a3f7266e152d393a501a7545ae6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dae8f3990c459928ffa0f7686bb6a4174cade0b2b9283d701d5fb67ee6924034`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d37d4c2bdf4d2b0a401a6282ee873fa1c362c525702b896d890f958be268c6d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `959cf261d7dc04cb59d56feca745cd135206e06156dc2779f69e3340e0b1c7e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c6f3f16a76798aa7b2d341f2d648dc333ef4072b3e6f79f2f93ad0a8f080c28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77d15be220d453b320f1c813db8e44139d603302057d75612aa986c37c33e2d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9d3a1fd4d1ca4c5d5abe6c23d975352b6b676343e20a679c308b2a7f1e8f466`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `888a6814bf996f198db69d748950653fc7da4aa5247cd1524c202ba774d5c988`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9525ac054f0be84af967791535f1c0b9c453779095c493170fbe571e41116bf9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6b1f114d28564f8496ae7c6bd00c55b0ed6d8523c9c5439f099af56fb5b1f8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5bb0425a3c11bfb5e87422a9c065f689634f10c09bd09102bccf5ba814e8e0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `081981e67e5f92a2c0e51c763bea2eb273134c0efea7b53e624d8b4abd7a69d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39cc47b1359b961798f4f174575ed3d19addd61e6e902a6688e6b794a25a8ef3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81b5f11dd0bb3be5584f9eefe113efcca132da3a92504c467f4abf9dfd4782f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fd9aeeeb17003d0d5e00d100ac8bd0ff4d3d40134b2f83433e09b7e88fc5a5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1db96c77c39508217ec55c2be1fb8ea7df62561c41648ea7f83ecf0ca50d413`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1eaac3195b454f33389074c8f298d0cd40835867acca9b18267b49189e287b54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bef7843e46f23d98fda912c783403f449f35d559f2ce07e51ccfb1a162eb694`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90cbb016f667d98be23a7c60d2ae9080b6ebe67e1a91607bfe96fb7667d40949`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ab76fc01cdc906333d3a3f4b4491a96247ff06642d598cf6b0ef62454987944`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa2407f91f63eb81435003a49c43a39def3abde0b88d14c5c9be0c46a2974b98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f6ba0a5616b2fa8f2394bf8016567cebb0fe11552e1ebba463c23b50dc5f688`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a13b01bf9e78aae9b1431f961a4257e50f732f09829ef4fda1edf98fa5562d69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2bb966055afd3c21fa23d2eb179570a4dca4dafee3e254cfb61bb8c0b706278`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef66a5f8e9a8abf3efe7eb7522ee50ec3d0145121f753f558f26d96eadd94446`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af2803d52ffa1dc2adc97f34a7b420dfea92e61c2c99371e3f412e22b82f4ef2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54dff9d3523ab1edac485f9686113aa7707b617f25717972522a12425fca73f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd0aed507e3b2e783438ed7bdbc098a0db1813901497b78a240cf25dd8fde8fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5489c017f6b351ef5d5f7a05a6a51665b87aa7c2634463a2adb183f4e8b074c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbca8e4ec8d54295fa3a74bc9c41182c6d15b568e1e30500a48b5fd37895c85e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df7d7bbcd3b86a325987c55c52d424376d90e395af5713ac90b99a32da2c1814`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc776f10f77a5cd132265014fd864e278d10202a770b41d54ef3ebe927905c20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec337d0893e2848e9b54997fa6b7cd735a51c63bcdfd291f2029dc27aa62bf92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `997d68b2ba17d06eeac7ed36b11de14f2bb7440b06385d077e979f5924bc86a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20d348967344f27a2c3333aeaab40999ea07d0e801adbaf89b12c89d6a5fdb2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ede956e3684227b91a341df56dc568e2d67d21c18bd43d381f28bc9223adabff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17619a8a9d22a71aead17ca8513c2f00c85c41950a2c7a295fbe8f412b8cfc88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba4e1adcf946dd2a5b735ed0c6aa3179a7b294435a8b158019767a4d3841ef53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90ef444d2b7ea382d9e801a3ef2bcb3258cfe354cf5009663bbff7d712573fd6`.

The pinned Go 1.27.0 method uses one-byte WriteByte growth for ASCII and reserves four bytes before encoding all other signed int32 runes. The model matches invalid-scalar substitution, reported encoded width, flag reset, exact capacity and spare bytes, and alias reuse. Independent fixtures cover both nil-receiver branches, nil and nonnil empty storage, invalid rune extremes, two spare bytes versus four, exhausted reset with and without allocation, and both sides of the compaction threshold. The same-package overlay and model matched all 17,179 boundary rows and 60,000 samples from seeds 17, 2718 and 65537. [Model](../../../lean/GoLean/Bytes/BufferWriteRune.lean) · [Comparison](../../../difftest/bytes/buffer-write-rune/check.go)

Twelve independent fixtures matched Go and Lean. Two live public alias checks distinguished compaction from reallocation and verified invalidation of the previous read. Incorrect variants that reserve the encoded width, report the reserved width or encode a negative rune as ASCII each failed a fixture. The old WriteByte helper changed only in visibility, and its ten fixed fixtures and two alias checks also replayed successfully. Larger growth requests, allocation failure and invalid state geometry remain outside scope. [Reviewer control](../../../difftest/bytes/buffer-write-rune/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
