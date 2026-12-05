# Independent review of `encoding/binary.PutUvarint`

**Verdict: FAITHFUL**

## Current revalidation

The source writes the successive unsigned digits into the slice. The backing theorem and controls distinguish a partially committed prefix on a short view from an early all-or-nothing check. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `84b9fe904e398638fe859d1549e4e1fdfaef9d722f1373c95a353916c7d22b5f`

## Earlier revalidation

The independent review found the registered claim, proof and comparator inputs identical to the previous review. The comparison and control passed again on Go 1.27.0 darwin/arm64.

Previous evidence digest `00d9a6ef2e51565f83ee861d1fe3d00b4cfaad1d06685991ed4ccd17b3d27cdb`.


## Earlier revalidation

The independent review checked the exact general payload and prefix or backing equations against Go. The pinned comparison passed 1,070 boundary and 60,000 seeded cases, and the reviewer control passed. Go 1.27.0 darwin/arm64. Sampled seeds were 17, 2718, and 65537.

Previous evidence digest `936e8f274c58f2e508210bacc4957b156c1f9f9681d8c984c7499e84c74fabe2`.


## Pinned replay

The full `encoding/binary` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Encoding/Binary/VarintPut.lean) · [Comparison](../../../../difftest/encoding/binary/varint-put/check.go)

Previous evidence digest `3a110564e44ee1ff63b794d28b42d9a85ab5c779efb287ff73fd202fb534dfd1`.

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `93ecf6a4d245a34b5d21c4602706f7bb676b40bd120540ea7a39b46a32244873`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `318a0d3a5672606cb133583ce48d62adae473b3bfc5fb558de8bfa61840bdf7c`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f52b7c88548f0577e22a3a8f19115ac52fc6e43a84fba2fc36c2f6ee71e30005`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `63f46f558784952852847d8f9553357125b6406ff8661fb842be63513f35d493`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `39d5929f89270beea51389818bb1aa2e61919318dc283b3dadf167c0c87ea8d9`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6b430dd8578e6111c44763ecc7884b45a25b36cd0b534be04d8bea26a40a4281`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `0ede8a5f7c47ded45e79f424f04cfec098fc29dd0186baf9b9232f71f7481e90`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `fcac0775b78ee22414ae5517b7a02e2fc2d0e6016076576a1e08cabf83a5737f`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `fee9fd492c54a7747e2d2658b953bdbcfa5d94b2e863f961287f5c9c20c6ea8b`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `77ace669629e2693109ba622cf527a43893b96973acd5278a69afcd1ad898522`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `068d942384a08d995d6d48c5bfbd86f8afa564c6d660f0a2503ac2850ccb3f29`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `226fa7ccc45e8818c514f53a60eea6249ef50bf05a850d8a3673ee420ad90694`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `3d3be8053cb5e4c6066f0b872be59bed893e82c5f009cc0b1e8cee1af26f2c5c`.

Pinned Go indexes the visible slice for each successive byte. The Lean model captures its completed prefix before a bounds panic and its exact length on success. All nine reviewer fixtures passed. Prechecking the entire size failed six unsigned and five signed fixtures. Using the unsigned value in the signed wrapper failed four, and using capacity as the write bound failed six.

The independent bit-position oracle, pinned Go 1.27.0 and Lean agreed on 1,070 boundary cases and 60,000 sampled cases across seeds 17, 2718 and 65537 on darwin/arm64.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `954a2799f58e25b5fbfd59ded8a9b148543a0964818c2a383632a43be76f6130`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41f7d54633f0f30002dd875278b275e9f3309cc293524cd4f77a1a93dae23c57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e55a85f7c9abd5356ab010d169e9ed24264c2976543b74bea68ee02c25b04848`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4869b0ea551176cdc2417bd6e5b099c7814904510c850c19ae4ed56245b614b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `185e2736d6644899ad6aaa23233cba8920b1187350a0beb92c5ffd6f5dad8890`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b88d38a8fcdc6c46e28ac1a79b633876419031bab879ba68416e1b57eda38a7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc67afd9988a3f267f4d4a5dd180c80319321289f15670fc85b5522918b490fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16e3ea24f8c0a8e17ec40dfdd5f85667ed3dfc784f748da3dfdca19ccd271c4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdd69752466e5456796e71a115563b9b41c5164b7e2340a1b9614de313b34f6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb7be50651cac2fb64a398563d86af302cca89ab5c91fed9e837425bc8ccf4eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d714cc8316e7a766553a2d11287b1baa95eec6c59a963a6012fead91c74b1218`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a81b5d25917ae374232f6a43c389ff6ca089995c0628ccb4498b5eef9304251`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7825c5f47bed2327820fc9ffeae68dfd77ffb05e657167554ada07eb2dd1e3ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42b8708068bfef0add6de5fab6e3c013a38b32cb44cfa235f4e050cb05877068`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f2aa74a0fafa111806e03fed802c24a657afa3cf3d9ed42e0e0e4657ea4321f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb33d8671418489a2d108e0a6e0346d3b1ac1c4b429e3ce7babc92bc399179fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab6e723d93259e843c6a2d4e2f87d3433c8fac0bc58cb8aba5380476d87e28b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `140210d502bff7bcb72c0e001fa729eaefe25c3b2bf28ab46c775323412f062c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8dae0c0e9e2640ca540eed37f0f33c92ef9d407f47efc594b6a4a0bf80bdb9b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d56502b003a379af50813ea9c6e3e93503636e9790b8e579f8e5141b7e0d56f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8aa0384b2d4276f942ff08c1af4c0646bbdd69656ce151955d12329070b6cae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04ce9f132352ec04fb734607aa453a4d0dfe73ae28ada0f1d7ac9caf53dc317d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eec66ae30dbb6a8f890967106ca614304295e23cdc4cc2bcba65d4e72513d7d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0011be36be573a283e9323d0bfdeea923f4c7623715cff03214a2daa0c68138b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50559deef5422cb4e3f7f0991db91751a22f9dc3151d64b53d1d04edb906afdf`.

I traced Go 1.27.0 `src/encoding/binary/varint.go`. The writer stores one encoded byte at a time. A short destination raises the index-bounds panic after the writes that fit, while prefix and suffix sentinels stay unchanged. The model's payload and write prefix preserve these observations. The signed wrapper folds the sign before entering the same unsigned writer.

The author passed 1,070 boundaries and 60,000 seeded inputs using 17, 2718 and 65537. Nine independent pinned darwin/arm64 and Lean fixtures passed, covering zero writable length, positive 63/64, negative -64/-65, machine extrema, capacity beyond the visible slice, and two completed writes before a panic. A length check before the first write would fail 6 fixtures for this method. Treating backing capacity as writable length also failed six unsigned cases.

The comparison observes the index-bounds panic class and exact modified bytes. Exact error text, instruction layout and other unexecuted platforms are outside this review.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
