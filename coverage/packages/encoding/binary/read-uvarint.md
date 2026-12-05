# Independent review of `encoding/binary.ReadUvarint`

**Verdict: FAITHFUL**

## Current revalidation

The reader model fixes the partial value, read count, overflow branch and direct EOF conversion. The control checks the ten-byte limit and wrapped-error identity. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `dfb485ebede846c4cfcd5c79f823d2b56188334e76735e13c1708b1c23fcf327`

Independent source review checked the distinction between immediate and partial EOF, the ten-read cap, identity controls for Go errors, and prefix payload on failures. A mutation dropping payload from a continued byte with value 130 failed the generalized proof.

Pinned Go 1.27.0 on darwin/arm64 agreed with the compiled model and oracle on 65,124 cases. Sampled cases used seeds 17, 2718, and 65537. The registered reviewer control passed.

## Previous HOLLOW review

The registered equations fix an empty read, a concrete EOF after one continuation, and one concrete tenth continuation. They leave the general numeric result, call count, and terminating error relationship open. Returning zero on successful reads alone still satisfies all three registered theorems. The successful tenth-byte reviewer control requires the maximum uint64 and exactly ten reads.

Pinned Go 1.27.0 darwin/arm64 and compiled Lean agreed on 5,124 boundary profiles and 60,000 seeded profiles across seeds 17, 2718, and 65537. All ten reviewer fixtures passed, including wrapped EOF identity and the tenth-byte read budget. [Model](../../../../lean/GoLean/Encoding/Binary/VarintRead.lean) · [Comparison](../../../../difftest/encoding/binary/varint-read/check.go) · [Reviewer control](../../../../difftest/encoding/binary/varint-read/review/main.go)

## Previous review

## Pinned replay

The full `encoding/binary` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Encoding/Binary/VarintRead.lean) · [Comparison](../../../../difftest/encoding/binary/varint-read/check.go)

Previous evidence digest `eeaab50ac8529cb00997459a7602a3d03454c69bc36c9c186906e694ccc68ba4`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `aa3ba10b376bbe685c7f85923227198d9165e7b1d8312e3ab7a1dd9b26950d4d`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `54ce664102692cd81c0193d79f0f785cce51c4f3b56a823e6570f9c3394307b8`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ff3fbcf3b4cf1e3ad511fdfe4488d6f6e861c1aca4b3cc7519978bac503ca972`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ad678fea2ef431ee09a0072195e3036c89e7d180e9c203585a8aa3e4f0a49cce`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `716853a34f845510d654ec2787728f0e7f50ecaf5d3d9437f74df2ef9e94fb7c`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `db7191997c8b19555e3dd25e50809eff9b56c9c7dffc485a361921d87901defa`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `d78b81b92e35d91ede1f299dcf8e2bb78e57a68f4b1016e96cd341a09e3bfe61`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `ca9bbc4eef002ee6694ad66a1b0ff7ebe5177d9eba9d666656cfaa887ea645c6`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `c5a2379efcf02c8702ed0ea2df26e2d8afe912b806134df0085b4a08028e93bc`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `d0d257d898c204530ca8bf440acf00c9a1396288bdde88f6d4ee10787b3a0dec`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `8d2e573d857b9385e2ebfa9c458dffd5fa8634b3123fd28d77df963859da7caa`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `058c768499e72fa94e8f098e016a3cdf7b284f7cac49d87e45a760c8fda2043a`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `09f6bc8b947bfc25ac4383f9c910a4950e2dba2bdd0e6d46599c4bd40a09f618`.

The pinned reader stops on the first error or terminating byte, with a ten-call cap. The model preserves partial accumulation. A bare EOF changes to unexpected EOF only after consuming bytes. Wrapped EOF retains its identity in the Go comparison.

Pinned Go 1.27.0 and Lean agreed with the independent oracle on 5,124 fixed cases and 60,000 samples using seeds 17, 2718 and 65537 on darwin/arm64. All ten control fixtures passed. Rejection counts for the five control mutations were 1, 6, 1, 1 and 2.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40063df03d83a827a44741cfd23bb6953e4f3dabb4897099b13a920258af9f7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f04f27ab004c53c13ecaa50ded1793f568e151d2172675f9fc844e0b0a0b153a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e6b7dbab7740f30e23228257cd9681e6913f13b1b8c1f211947d8ef09c57694`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a7af60de61f226211b6192e209dda64a972aa12736d2d7139f2cdcc1adff22d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17257c81502034fb4132c2dd2fc3ea933b71208cad498578ad1ead1a9ec2a9e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `870583356eab9d566ce32d5c6211e8086aa94a39c82b8a4170d5e5bbbb57428e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `412d813e2334994baebeeea33959491366e88a17928fa6b7627a84967d5da862`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c19dda8ee31db0592fa0956fcb62cd56724b6349c5e8e2d65e62434e1fce414a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fd6371bccf8ef6239efb26f4e9d900fd138c3743ecab8ccef78b081ee17df0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `914f02f5272db83b80d0f139d7f0b640b7d117ec30968cdea7d013ec92e82c08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `407f80998f2fd770509f01093f2a865b945698ccd293f856f389bba970ddf464`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `305a5455f53c2e1b3e79920fc855e988b087efc5a1a9c06df740f7f651aed167`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a9dbfa6700d588c8df6ae48fcb397af61209a1e3c55ce18700dd48e464adedb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c24d22b46b5dcbcee7f4899a12a84ca38d785242e71a2cd97fcbd37241b2ce9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85526300eac56c4ebe2a057570f7701975c1b679ec65933d90191d648fa311b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `760630cb60cddddf5538bd401900904ff564d464f9230bd01bbd2aeaf644ddc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d740dca608dfcd3f8d561f516ce2fd3a4077fe60dd06b4633e38353ca81649a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68d859e01a36c57d4d509c58e8897effd1ebc1dd5cbbc1c415c8847e68146fbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f85355691602824b44195c37f2161e59a931f286557b8a133353589479b9d13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b43798d74dc14aeff0c26df9ad8104f498b046486539d06157b0df14b19941cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fb9247387c9e4f99067f14e6b0ce102e82e55feb09e80b7aec4c3dfeaa28039`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bed7f45573a41d22e87efea61f4b1b944862bf0cad4246fd6db6234e1f6eb042`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c9a1d38cda033636f64b4aa5fda2590dacaf9b58ec25550dc6767e7bfbf3b54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3773eb1ba484c5711a7f1e5505de1acf9384f9adfb8afb7f94c489a2fdbdc09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e429e862089b766d45c97d020ac6244f0952ba7de80bfa66691652da02fe5e85`.

Go 1.27.0 returns the accumulated value at the first reader error. Only direct EOF after a successful byte is translated to UnexpectedEOF. The native review checked exact error identity for EOF, UnexpectedEOF, a distinct error with the same EOF text, and wrapped EOF. It also checked that both overflow branches and both public methods share the same overflow error object. A terminating tenth byte greater than one leaves the accumulated value alone. A continuing tenth byte contributes its low bit at bit 63 before overflow. Both paths stop after exactly ten calls. All 65,124 author comparison inputs passed, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../lean/GoLean/Encoding/Binary/VarintRead.lean) · [Comparison](../../../difftest/encoding/binary/varint-read/check.go)

Ten independent native and Lean fixtures passed. Matching wrapped EOF, adding an invalid tenth terminator, and discarding the tenth continuation contribution each failed one fixture. Attempting an eleventh call after the tenth continuation failed both corresponding fixtures. Lean represents error categories and read counts. The native control provides error identity and callback-budget checks. Arbitrary user reader internals and panics are outside the scripted reader domain. [Reviewer control](../../../difftest/encoding/binary/varint-read/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `57c4a293622f1713ccda7687d8fa5d8ebc6e0e02ee744eb5bdc57b6004c85969`.
