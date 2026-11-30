# Independent review of `encoding/binary.encoder.uint32`

**Verdict: FAITHFUL**

Evidence SHA-256: `c4be035833a5a450323662a22698307b1329f8b757b34496262425eb93f2e37d`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `34d3a853ecb312fd38e66e0356dbf192ccb9a5f192bd3b630d67a71663da47ae`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d2c6517e593fe41da6ed4d799b5074d27ce6785a2632f57203f1b640015f606d`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `cdc801082d14f38c46ec88f52112820148ccfc38c6920e08921f46c31bd51ad0`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9c34d94b7742147accd0cd526d8131648092988abe1e79d9ceae5a1726a89164`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `36525878bf0436762da2d52572234ba902f60e0edf8647ac027a2e28d4b71f32`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e1dd4a68645f562a68b09ff0c250fc66fc397599020d6ecca800ae86e8b2a049`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `fa861acaf718651e6d5c10009c82b22de7494a5c02c4caa7c1767a65b138a0be`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `60e2cc92ba606b2e7f34eedb6327ba05aebd3ed1ecb02b231fa6968f9cdb9443`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `72dde6ab03f31383ba5cf6dd9fb707cbd52d31d538f8e6dd9b638dc03355c354`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `e46e05269c818584b3629bc046e6a28f63199f552066cac7d1230d84dda7324c`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `1df633dc85883bc8ad9fa1fcf1c7c6d5cc2052ec2dcaac0c6a5d7681774d6edf`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `cbcd598be45ca642314cc85fce21a17b001bf5ba91411d72b7dc810909d4fa10`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `e116d40a96975c6e749567bcddf4753da8998164bfe575d5918d531f76f8f1f0`.

Pinned Go delegates to the configured byte order using a 4-byte two-index slice. The backing capacity beyond that slice remains visible to the callback. The offset changes only after the callback returns. The Lean model represents the same slice checks, byte order invocation and offset transition.

Pinned Go 1.27.0 and Lean matched the independent oracle on 1,995 fixed and 60,000 sampled cases per declaration on darwin/arm64, using seeds 17, 2718 and 65537. The shared control passed 15 fixed rows and rejected six mutation families with counts 12, 12, 12, 12, 3 and 12.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c981b486344cdc89a27c9424236d35911304b99002d5d30c860bf8dba0ea615`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e60786853e3be42fde1a1ef88238ee1035c7bfb2f02a22d01a419036b2385ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df6afc00d79c68c3fc141135236cadc50897ec1b8f1bd45dbcd8a4acce6a366a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3ce57a99693dc88623b12eb62705ba4f672a5490e2a9ef88ef6ad7eb74a9ef5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b0e27ae64a9726aaf7ee2f10ecc87e737960e348f982e9eb2460d6ab6174b03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75701c564f14e247fdf71bea9a57eafcbca824f422f2071a3a8982e5b7295ab7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `519b8c71208fc9d4598e5c48fd17066490f9d25c368be08c1787d2f7d359ff3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d23f68760cfcc9a25fe5d4e47b411af82c3a228cc862db83a43a7ea11229c9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1eaf8789351d4fea8f3f65da35c4b2517bfef2805f08245d389d85afee33cd3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0d38aa7347248edd9ea1ec77c03c27c360caef0761670f1f8105e37186188f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e09852718a7bb4f08487faafbc9f03838afb0ed818c63a3ef70cf84b9c50a8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b997fd3464e239e2bdad7434c1b24626ebf873bc27e48cde122ca608ad20a543`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b8197017b1b6ceb7f0d5faa7afcca43ff8de3fdde76c3e4d6015d09499767ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f72107fe86f9ca216a0ab52b2db118499b09b9fb813440e5cc0b512e37f1e4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4874112eb66f424bec4824856c8aa505ae27e363dbba9ff6abe7dd46e65935f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9194a277a5e3d96baf3dbccc2da7407ac5b9eab61883907c0094be7b0d93365c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `248b95a7cb352a5acb27904bcb9d8bca929ebcd7d9ed9c6d0e81b85b3e691da4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8ab22d233bb6755698f4fc005d4262726ecfd005e166c961d44bbb44a6e75c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb1186216a959aae028dc96b76da39b94fbbe1071081a64ab9d6ea85a508d46e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec50229315e369aa91b8ee0ef3c32866f6cca6dae7552685815b2e4cb11699f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ec4743ada42190aad263b3195c1c5e4c27f5fca18f25a23fa732242083840da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93ff2c13ec132a6cb0a86fb3f158b7dc9cd1f48157ecc06eaceab1bfc78308c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83533b080a6365661a37e94051bf806fd6bbe44764889a15071577062ed129f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d2aadb034bfaf900d86040e1ac6652af92d9f516dad6213909b832a91ae84f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03876ca60a3454bb852e5ead98de2ffba94daa17c6679261469c745687be19d1`.

Go 1.27.0 calls the selected ByteOrder method with a 4-byte, two-index view at the current offset. The view is allowed to extend beyond the logical slice length up to its capacity and aliases the original storage. Offset advancement follows a successful callback. A delegated panic preserves writes already made through the view and leaves the offset unchanged. A bounds failure takes precedence over invoking a nil ByteOrder. The unsigned encoder passes the original width’s word to PutUint and the native delegate observes that exact argument. The pinned Go, Lean, and oracle replay passed 61,995 inputs for this declaration, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../lean/GoLean/Encoding/Binary/CoderWord.lean) · [Comparison](../../../difftest/encoding/binary/coder-word/check.go)

Five independent rows for this declaration passed. The shared control rejected checking logical length instead of capacity, committing offset before delegation, rolling back delegate writes, looking up the nil-interface panic before constructing the slice, and capping the view at its width. The signed decoder controls also rejected zero extension. The scope uses nonnil constructed coder receivers, the built-in byte orders, a nil interface, and the registered deterministic delegates. Other delegate behavior is outside this model. [Reviewer control](../../../difftest/encoding/binary/coder-word/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
