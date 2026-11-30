# Independent review of `encoding/binary.bigEndian.Uint64`

**Verdict: FAITHFUL**

Evidence SHA-256: `e1ef4f4c5c85672c944831df19c367b3d8ad72495eaa6a543e54bddadd42ca3b`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `37d9751f83b0a25ed09faa4cf85987b70bf2c67adb8392a3c960aed7335c2558`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a358a4caa86058bff45ee01774915fb827e6046637238561cede5946d9fb2883`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `975fb3e6e5000d7e62065b8407b17bd258ca6083f8ae03fd24bd173031fba951`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `24e6669ebee190644e6879f5b0ffb7ccd646b36e30fee7bea49d75dc5daefb7b`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3e7286d0dee0a0e3823e92c702a1f247f3dd8d07e4aff419df9bd9930ce42e26`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b34de8b3ba8ca26f1e1d5c2e29a55411ac7db147fd28bd6e38a9f565e5b039de`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `668c0d08579f6513e420ce31351bc19f05b294fc33ff32e60deeca200d0c12a8`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `b9fe9105722781c4db89e534c33352408529e5499e8c54024de55c02334c9f3d`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `1dca5795ca781204974e5a134ac1e563c69cabd5e1570310271bd7e730b4fea3`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `f422642a9d472bb896b51e21027266ac3d2cda167cd9f6acfb373cedf828a205`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `8c262413fd79ff65716380d048b6c268543170af5c1bed62ca1ad2def4a37600`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `8d0eef97177176c60bbbde3ca78c54d3a30f05af6d751f41e40ecf3c3cd9660f`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `449b62430ce29c8b43dceb6c33a1ad51a49d49be790cc38aa1b40cae84448f96`.

The pinned source checks the final required index before reconstructing the 64-bit result. Its disjoint shifted byte fields agree with the Lean base-256 fold in the corresponding byte order. The two Lean properties check short-input failure and prefix invariance. The differential compares complete results with the independent bit-position oracle. It passed 68,100 boundary inputs and 60,000 sampled inputs across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All nine reviewer fixtures passed, and the opposite-byte-order mutant failed 2 of them for this declaration.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b9a74646370a34ce7d38cb8b65177cd73a07f35d3dacac764f6166abcbd75ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5fb7f60e6686674c311020f3fbc61070cd4767dfe041caefc7d7313802ed283`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3194eab40a49173051e4ccafbf4a0831bb4bdc41de3236547b14ad8f7bd796f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebbcc4fcbeb349e9dafc95aa2fa90416679708203790b29e2521528324ec30db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dac79a7f3d0dccb9698df03ace486f7434a0a3e5e96f11a10277b0e7e2b7de1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb2e2f4eb6b35fdb4774de514719bdf8d82ef1fe6316bfa3479d7dbde084b627`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `544cc21e4ae1280dcb0588cbc4674ce753dd42ce666d77caf95506ed3d1c5757`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `624b56e1e18e6a2e29822b70b8144d86d0e34acb9c290c8c8733996fc5f5bc13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc4a5361f74eca57b8ab85f990495351ae6cdc703057cf52ea9af720fe45f197`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22a001f5d90df3ceb5516cbdda8f176bc602e36acf62bcbb25d6f12b48cd9b4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbb0828170f14f005ad8e24e39ef64446a1dbf174b21a6426ab8792dbcda432f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff7587b94eef1593f6704f7143a38c1ca5acc60cb3c00c4d57332f696be7b117`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `720ba6405aa5194c053c56c7ca1240b16c40267ebad9c59d75d8462275bd301e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b7eec7c2802ef3149baa325746b4045aa3476046a1bbfe8245165f10b2c8fbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e90f22c9af3573e13d6f1dccdd0014630f9635af6d702487e8cde0e408d2a72b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6f9fc2ef66addc7fcf0a43e7c16b425d9388e5fd17f4e92b9b8bc548d4348af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffa88782d52d188dcc51bc3998aba67ab01a5ea84c2fd24a3f3e71df5bc7bed9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e55858d7b4de64ac3e4144bb7002d4e570c9720d20b86931da9d13864c8b45b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95748afeaecbdff7c2f1b6fa437ee1068e810947baa468600a27f2d0c51defa8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52583e8b1998a20eb83f64ab4a442e7f5992b5e99d2c8dc8064c42aab035c660`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52ee293312d80167718a980f251a5c7f79eda6fe083e128a6fd35a7edd54af26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd5a8aad5b8f890362e99d53b1c7aa384790d811372baa36a58d326ab66a47c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15d8548ce5c56ebea4e5f3d15086d189123f4ee100cb17579141feb8c41cb5dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4665ddb6211b9591afcb521a7e334dff3c8ee401f96d946391c37e6b668dc8ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d80d80dcbfd06db77219932ea7d7f00601e49a634ca973147f46f7a59e24220`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d75ad254e465a6efc34e6a8f339085755f8e9455b62a391206a3bca0315f2b4f`.

Reviewed 2fb84a1 and proof registration fix 989358f against Go 1.27.0. The pinned bigEndian.Uint64 checks input length before shifting and combining the first 8 raw bytes. The model matches the endian direction, ignores later bytes, and returns a bounds outcome for short inputs.

Nine independent fixed cases passed for both Go and Lean. The fixture covers nil, allocated empty, one-short inputs, unaligned views, asymmetric byte patterns and poisoned following bytes. It preserves caller backing unchanged. Byte-order reversal and using backing capacity to accept short input each disagree with a fixed witness.

The full independent replay passed 68,100 boundaries, including every 16-bit prefix, and 60,000 samples with seeds 17, 2718, and 65537. The scope concerns the exact scalar result and the bounds-panic class.

Run the shared reviewer control from the repository root after building the Lean executable.

```sh
GOTOOLCHAIN=go1.27.0 go run difftest/encoding/binary/endian-read/review/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
