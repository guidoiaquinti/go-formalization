# Independent review of `bytes.NewReader`

**Verdict: FAITHFUL**

## Pinned replay

The full `bytes` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Bytes/ReaderSetup.lean) · [Comparison](../../../difftest/bytes/reader-setup/check.go)

Evidence SHA-256: `2780a714cf9416504572796d3a2324007a1355367110de5d58e0c9ad800db84b`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `846d3aebcdd0b386642d91bab2d582319f05b9a039745871adf3f0d16e808537`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `db2b07979eeed8c8017f60f2359fedd854136fa376a5a74c6c69825efa2bc8a4`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `83ef5a4bec6033f1b0a0a1ccdd56352f3015e1fb279e3697f8230a0d48ba8682`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3ad2e24f9c3387fb10ab5ed80d6078ce55ab0e237bd68cd9db62694ee90437d8`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `82dac4966fe0a83fd798c3268eeeb140e2f0e9039a62430e725601b263feba10`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2f824200d0911cb36268e91ba02c545de275b712797d2c1cd437b58a78477a37`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `b2e3e0fc2c2de40ca3dd3fbba0fc433e2b736cba9037b08e19074a82d434f246`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `2f1b571ffbcfe8ad8eabf5b8882b537c4451bcd9d874964a8339d56715496104`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `20603bbacede3adf6638764bd59556f33b3177fe02e19ccfe22376c2c38d0459`.

I independently replayed 3,170 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. The source, model and registered control matched the integrated evidence. Pinned Go 1.27.0 darwin/arm64 and Lean agreed, and the reviewer control passed. Previous digest `9592053d7a570aba511fc8025a0e66c2d858c6d3beaffa85e4d5486b0927d0ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9a3af7a7fb2d613fa411f46a1b9e30f16499383becb9f9b2b5db6c0a5e2b73d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82b4641cd77eb88046f88a3664ced3030cf29ead3209163b01c42d1f4c25b96f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `033d5cc47a3418cc2742cf7284634abb5d3a5342b2577929664eecaed6fc329e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d28d95b1ca5466b0d589bfe9c4300398126e7c0d4f4ad07af181c3d22deb0eb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `025325fe9dbc729b7a193fbca258cd2b3a6a47e59ad26510c6f9d743cce1471d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `141c0f060465198327468bf4e6147fb4d20b371adc04ff41a54c6fd57030977f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55bba60a12c308d32ae15fda6b09f621664bb72c646a4b4f09aa51465957a0e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64ad9229474203e6378bdadddb5f777ddca14964a9bac799009e60b0dcf5bd0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91128041c97a656e8fc08dcb675b28ee413794fec59603245994ef97e52a7041`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `512eccd0571b534fbedeb21531744584b8fb8536ae3fa2c5918aac2d655df695`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b32404c06165279f2cc99009ca3b93c8f224b22e11bec30675a7beb0cdd3751`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32b65e611de24a72628f7500c4808d8a948a7a358e9c7f7fbcd3fb9e2cd1d0d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4cac98b3bac8f1647fa2b4e13c634630299e002a8bf5908ee939134cd38493e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dddb9a3853906e8f58818ca4b9ae2b2d57500be585c8c0b285bf17e4abce86d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c630527aba265513039f75538b05feacbd3cc5ade0c37c5e16c4544d6a7da953`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2636b34acd4474c4b23d42663d1445f303927538a65114ce0732781d004a445c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be21880d5494619208afb02eb7e6c01a8e9834b379926f689012ecede212f3cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41a2d7d41ba3cc31c6493639e35ee0c1a6cedba7d5ff481f62ff144c4d18f559`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4706d6ba641cd749b8db99f247751c169519e2f2481c3bcec32d918647608ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a68b5ce75caf6df6758c927bee835f78d8a8afc695732fed7bb284a8f3fab809`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `feeaa3047b67a960a822f2805e6a4b89ae615929fd36468cd17273d25ef48ce2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a79cf8be601a9771de42df77ccea4b1bff1266a8e9bab215d60f63bf0542b68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd106b9ebc3e6109f2fdb04bab31b2d2c4c1341ceae5dc37c640a464a4632f09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9b90966c0f42cef407f58a3110cee086f4817b53360965363797d46e74b4bdc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6ef7842b974acc844120ca38c0fe677db83d8edc6cba64fd929fc7ace09a17a`.

The Go 1.27.0 source in `src/bytes/reader.go` copies the input slice descriptor into a new Reader with cursor zero and previous-rune marker -1. The model preserves the scoped slice bytes, nilness, backing capacity and state observation.

The author comparison passed 3,170 boundaries and 60,000 sampled cases using seeds 17, 2718 and 65537. The shared reviewer control passed five literal Lean fixtures and native public state transitions on darwin/arm64. I changed an input byte after construction and observed it through an actual rune read. Nil and empty nonnil inputs retain their respective slice shapes in the overlay. Initializing the marker to zero failed five Lean fixtures.

The model covers legal slice geometry and nonnegative int64 cursor states. Native execution on other architectures was outside this review.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
