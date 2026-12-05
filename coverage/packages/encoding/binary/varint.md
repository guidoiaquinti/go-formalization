# Independent review of `encoding/binary.Varint`

**Verdict: FAITHFUL**

## Current revalidation

The signed model uses the unsigned decoder count unchanged and inverts the low-bit sign representation. The same slice boundaries exercise both functions. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `01c11685e8acdf7b1bb5cf282ca0f2ed82326cdbf568f466ed4c5298b4e55d35`

## Earlier revalidation

The independent review found the registered claim, proof and comparator inputs identical to the previous review. The comparison and control passed again on Go 1.27.0 darwin/arm64.

Previous evidence digest `e86f3d611b305341b2802ea347658fb07a8e9db93251de65213dbf71d88d761f`.


## Earlier revalidation

The independent review checked general signed zigzag decoding and preservation of the unsigned decoder count. The delegated equation applies to every unsigned decoder result. The pinned comparison passed 3,330 boundary and 60,000 seeded cases, and all 11 controls passed. Go 1.27.0 darwin/arm64. Sampled seeds were 17, 2718, and 65537.

Previous evidence digest `8ad66e036f7023f2b6d86d8006dfee4bc6e86f92af5743b7ce161efdc063d298`.


## Pinned replay

The full `encoding/binary` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Encoding/Binary/VarintDecode.lean) · [Comparison](../../../../difftest/encoding/binary/varint-decode/check.go)

Previous evidence digest `ef955cbd11a4e8d6b992e05da203121e4594dac51c5fdf2999b74390ae4ead57`.

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ca18a2dc34aa981a2540f023e28a324f007b5db43f0fd15dcc001201af40efc5`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d441b0d33ea3bc601d0950a197078a0a25acc08db79c278b2810df00aa1f33e7`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2d05508d72da2ff0255e3f533e9460e4c356906ce85f7dd60da1217eadeb1961`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3254a435506c40f56a71a09ba09f4710f86b961668f8c8b66b85185ca95b6d8f`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8677ac7d8e183cfd5bfd95d696623ef93d75548822dbd52b2590822ed5009ad4`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `caa81f11b87f64091e17745faef570666922d33e77c286de3bee7d6f93b51f1e`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `e194af027cdc49fb094214c9abfdf0b859974bf8ecac705706658f97095d7ac1`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `af67b626700e4cf177c3bf77af3a2fe605cdee948887a2cd8eb61d80996f8039`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `e92c37d3a9d388a3d93223c79d8ced8d1611215be0a5f559b7306ad7db8f71f9`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `b7b18b642c4713ed9259b0e5b8f46b80edb49ec077097d88585ea972efde9f08`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `54a5f24723eb081ecedb6d2b84cb22405949051f66b397d17d2e019f332f57bf`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `92a899ad21f606c0df4d6df1f9e2ac6d4ccf5911775128e582364a58cf91eb35`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `c58d1e802c5cffd2b3a544981e4ccc5350567972a4119a76be37022a5ecd7e79`.

For the unsigned result shifted right by one, Go complements the magnitude when the low bit is set. Lean represents that complement as negative magnitude minus one. Its two theorems capture the signed value and exact byte count.

The independent terminal scan and reverse-fold oracle agreed with pinned Go 1.27.0 and Lean on 3,330 boundary inputs and 60,000 sampled inputs with seeds 17, 2718 and 65537 on darwin/arm64. All 11 fixed reviewer fixtures passed. Early rejection of ten continuation bytes, full-input length instead of consumed length, and omitted sign handling failed 3, 3 and 2 mutation checks respectively.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e4405fd330deeb12d94b97f37d6264f802e628d2331fca5451f9b42416142c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6657a29aefa6f8332dfb3f052fcea66186b9dec6b43af0375c54ede8b5feadb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a506eb95b7861738f7b1d84f270294c4693bf38045015318faa0bba9024ff36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b73041e471e0803451406fd5a45ac0df496776647797bdb4f00f929bae84a53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2fc9653d33d37b5e20482b6a250006c1a79f663b8838a7f77c8abeec6492d65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15ab1f5f0e3c86c3c517d6910786d46074f662ef661180fff8f5cbc89f13bb2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aacc2f99fb8862b37344c20cf081519e401a55e20344496b3918941e2669fe08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `545f006d7b3a32169694fbaaa5c215c36220b4a7e89419dae9589ecc989174d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b1e65e58191fe290422d239c7eaa1560eb7e2806e8db1a2e983f9c8959db66c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bf1aae5e7b370b9a1d6921ebb80e977b7431f6a84b29c5c498d119ad08ae984`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7133f6b030e522aea89b4bd0b5b0f4bf7e4208301e924f725d4227d3c8ec8180`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5819b826979c431879f7fae22fcd245c765514f6761455e14a0c809f6c61bd73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d793a00afd4894ea4c0ec3779575c8c1246b73cc428b686ff91dcd3ffef4a92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3bce5c6905156677299372a6f57b26973bfeaca6632a3194084315797d7196e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb2e97384f3034c646667d6a2b0498e2a569092b983a9df347ab5afcdbe02e91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca6e03e369a2310d39d1042fddefba52a2ba8e746547859440c584fd34035fb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `037ede9b11bca4ea70b25a44a7386f83134f5ca46cb00268c2f308269755c606`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0be77b1b362364b3dfc693608a32137fba8ba3ca23c1de507b0231f8f35be6f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6abf2e44a141589653dd2dd33f9c9cf7385d9583474d144fcaf42bc6856f3bcb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84952cbbdcb96e769a0ebd18ae0a6f7c5057bd958a68b538f2a9cef802dd8069`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2de0a7ae3dff56e58669932a1777ba0a1866cf85fc69c66940415a051fd6540a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `649aca9167b531228b2567d2cb553f590fad666ed2ea64ac7545e478938eed90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ec1de9dfc494250110b28de2674381671ad9b584bcf33c884168268029f8069`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b3699bd550d54cd642dceac918ef10ed02078b6d74fbf597e499763ff3f1118`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61466e869502c74f9277ff021f1e59451216bba03a28526c362a4e818fb286cc`.

I traced pinned Go 1.27.0 `src/encoding/binary/varint.go`. The unsigned decoder accumulates each seven-bit group into a 64-bit word and stops at the first valid terminal byte. A missing terminal byte reports zero and a zero count. An eleventh input byte after ten continuation bytes reports -11. The signed result inverts the low-bit encoding with -magnitude-1 for odd words and preserves the reported count. Omitting that step failed two fixtures. The model preserves these output classes and reported counts.

The author passed 3,330 boundaries and 60,000 samples using seeds 17, 2718 and 65537. Eleven independent native darwin/arm64 and Lean fixtures passed. They cover empty input, a noncanonical terminal group, ignored trailing bytes, truncated ten-byte continuation, eleventh-byte overflow, overflow and success at the tenth terminal, and both signed extrema. Rejecting a tenth continuation byte immediately fails three fixtures. Reporting the whole input length instead of the consumed length fails three successful fixtures.

The scope covers slice decoding and returned words and counts. Streaming readers are separate declarations.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
