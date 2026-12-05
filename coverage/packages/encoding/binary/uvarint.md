# Independent review of `encoding/binary.Uvarint`

**Verdict: FAITHFUL**

## Current revalidation

The positional proof distinguishes completion, incompleteness and the negative overflow count, including the tenth and eleventh byte boundaries. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `1dcd4629a6eb26dda30b1892844b2a574ce5fa72586362fb9967cd88851b6647`

Independent source review checked the order of the tenth-byte and eleventh-byte decisions, exact consumption count, and the prefix payload. A model mutation dropping payload from a continued byte with value 130 failed the generalized proof.

Pinned Go 1.27.0 on darwin/arm64 agreed with the compiled model and oracle on 63,330 cases. Sampled cases used seeds 17, 2718, and 65537. The registered reviewer control passed.

## Previous HOLLOW review

The registered equations fix empty input, a standalone terminating byte, and one pair of continuation-length examples. Successful multibyte decoding, exact consumption with trailing data, and the general overflow boundary still need an equation. A version that drops the terminal byte’s contribution after at least one continuation satisfies the registered witnesses. The decoder control at nine continuation zeros followed by a terminating 1 distinguishes it because the expected word is 2^63.

Pinned Go 1.27.0 darwin/arm64 and compiled Lean agreed on 3,330 boundary inputs and 60,000 seeded inputs across seeds 17, 2718, and 65537. All 11 reviewer fixtures passed. [Model](../../../../lean/GoLean/Encoding/Binary/VarintDecode.lean) · [Comparison](../../../../difftest/encoding/binary/varint-decode/check.go) · [Reviewer control](../../../../difftest/encoding/binary/varint-decode/review/main.go)

## Previous review

## Pinned replay

The full `encoding/binary` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Encoding/Binary/VarintDecode.lean) · [Comparison](../../../../difftest/encoding/binary/varint-decode/check.go)

Previous evidence digest `c23d1a00271344fce7810ee0467c9d1fc51718a7366d30717f19a69ebfdc4fe3`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3ddeebe289d603743ac8f0674d7c3938af7ca1f4b276393673fcd15ec99f4ebc`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f4078f032728fbf8f1a595927e097bf11a38ff776a08166f5421144ed2d4c903`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c6acf8ef46ea9102a4bdc5caa15e233ea67125863dad9339a29d58f34bb29226`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e844762b70a32e172a8e393f4a18f4772b11d39de68f851576040cf9e7934b78`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6aa4fa3b3f36cdca5b29898a54f65ead2e19e248386e8b493d18bcbd34c0c574`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `05910a02d911374d328fc20864a126bf06018fca130f7dae59c3f57b2b344219`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `df0c6deaa1ca7d4d02ff31c85ae6e06397a5d22222bcd315a48f16a8e9c9ac80`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `8ce0f667293ca3a02e847daa6e622376c02666c24156a1b2a6b6d0dfea53e571`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `1ee4dcaee5c437c774fc80a377f217792975c305d8bffd4a3f01dcce08cdc62c`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `37f814b6e0349bc182a0f5baed913c1d96a521ede9fccf9311bccdbb3b907c1d`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `b3170ff1783822555a86cd3202a35664171d1bc61f956a15dce82348daaa913e`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `beda005c56b82a799ebc60104460701b2ed5d56b70fe365a5adc04ee33f41693`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `053904fab4be19837ce481e1c3dafe7abe31a2edb6d3d8249dc27d9d5248a4c4`.

The model matches the low-seven-bit accumulation, terminal-byte rule and separate eleventh-byte overflow check. Go reports incomplete input after ten continuation bytes and overflow only if an eleventh byte is present. The theorem records both outcomes explicitly.

The independent terminal scan and reverse-fold oracle agreed with pinned Go 1.27.0 and Lean on 3,330 boundary inputs and 60,000 sampled inputs with seeds 17, 2718 and 65537 on darwin/arm64. All 11 fixed reviewer fixtures passed. Early rejection of ten continuation bytes, full-input length instead of consumed length, and omitted sign handling failed 3, 3 and 2 mutation checks respectively.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1039a4d432d400f0977c413fdec11b7df25a4e9cc346811b04fbabfc45a78987`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1246cc31bd4b2f08396500f02cd6cc093aceb22586e06d25cff672f5ec399dae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb038816415c9143f3710630ea3efcdb306a22f0ef4e7bb074c017aaa72cb720`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46e2505802e7b7bb310b28811135691d3b0b7259e7762452cc83165bb6c30f2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e98e2c5b8e2cb51dde17356a503cbf405eb2e0a964e9a0812919c9e251a3d61f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cad73bae02831be65920809df0b9f91d707d37dde902c30adbd6fcb715dd79d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `181cd68511c931fc20f6c1299c02f57c8280076af0ccfb9968aac3d3b1a53b1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4dfc8db31b49850f39c0822da66ca76213513e1746118bae31f375464eed42a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e30af28d4a8b196360192c3774e3e00b46bd03b738a4dd99e25a51ad33e87320`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8dc690e75ddc59cf7b91f21e9af181e79fdd0a07e1b2f193fdad50f3bb7a691`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24d1b03872d78451162765099c2c95cea9e96a2c08028c34e52ef3262845e695`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `208bcede2fd474d092f5f58ec2f28b7f021c17c1ad0d538c78e58a5ffc08fcef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f3800ec758a9d589931923414bd6d2f3981a158d7da5736074406c90f30087e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7227d1210d6707a199960ea3b6df90c35f6c5aa4912c69283639b336920d50a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83c68e0931b619eedba32cda7042bd3bb11f241279032c834bb5cb7b1969854d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8f9d48ea4e8b6c8ea3f8d6a11960c7c35ca58d409d96defd718013c69bbc97d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55652c2acf6515fc979de45e59bc2fd5908f025e9216a4e4609917e1579d474a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d932b22072b1181bfdeac14992ada6cf49efbbb775114f42a998836d4cad8c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8607bff74d819a1aa89caa8d974bd25eafd5d216cf44b3c8e27e06327ebcfd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83b9e9515da2009ef9f90732e849975d401aa38818346214e8fc5b171bdc1e85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10d1768aa1021c612f7ab1bf4b80c75e4bc12fd7ab7862741221991b67c61797`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce319d9e1febd65e2cef8fdec207fd2f552e8b938015d53aef047d97aac8f472`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d7221d0377d43e942d5113638fde3c813b357c14e4339c4f08efab256030ca1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3150f1beb98a3c3b6b4dd54913423f9d946f95bd6da73e9aa003b9164804813b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c19343f35b3011c86a2cea1b04c20b2468c782db43e20bb6122fa412c7588623`.

I traced pinned Go 1.27.0 `src/encoding/binary/varint.go`. The unsigned decoder accumulates each seven-bit group into a 64-bit word and stops at the first valid terminal byte. A missing terminal byte reports zero and a zero count. An eleventh input byte after ten continuation bytes reports -11. A terminal tenth byte may contain only bit zero. A terminal value of two reports -10. The model preserves these output classes and reported counts.

The author passed 3,330 boundaries and 60,000 samples using seeds 17, 2718 and 65537. Eleven independent native darwin/arm64 and Lean fixtures passed. They cover empty input, a noncanonical terminal group, ignored trailing bytes, truncated ten-byte continuation, eleventh-byte overflow, overflow and success at the tenth terminal, and both signed extrema. Rejecting a tenth continuation byte immediately fails three fixtures. Reporting the whole input length instead of the consumed length fails three successful fixtures.

The scope covers slice decoding and returned words and counts. Streaming readers are separate declarations.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `14105a0e984b9fa5e79115d8356d862a349379e897a4444c090cd20bdc840bcf`.
