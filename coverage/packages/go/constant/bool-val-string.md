# Independent review of `go/constant.boolVal.String`

**Verdict: FAITHFUL**

Reviewed author commit `c483761` against Go 1.27.0 `src/go/constant/value.go`. Formats the receiver with the lowercase true and false spellings. The theorem checks both possible inputs.

Author evidence matched 150 fixed and 60,000 seeded rows at seeds 17, 2718 and 65537. Nine independent literal fixtures matched pinned Go and compiled Lean. The control rejected always rendering false on 4 fixtures. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/scalars/review` from the repository root after building `godiff-go-constant-scalars`. The replay used native 64-bit int codes.

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/Scalars.lean) · [Comparison](../../../../difftest/go/constant/scalars/check.go)

Evidence SHA-256: `377d15feba68df7c3693f367ec3a361693d1a4424c1216f13a321faa24d85359`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `0e536d018b30951f9c6afb6b53950752ab317b354f4f65e4cced93f6648cf38a`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `534a8781e90b8cebd2155f4ced37c2f04cb3338952fb520d61326a07b3779e29`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `244d825bffc6ba0f24ec769a3599b60727776a08152602bcdf92453668229791`.

The method delegates to FormatBool, whose observed result is the lowercase text for each of two possible values. Lean proves both outputs.

The current replay passed 150 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 9 fixed reviewer fixtures passed against Go and Lean. Always returning false changed four controls.

Previous fingerprint `6849ff74658ea42856e6350a8b016da4335c8e425dfd3a0061dbebf2f07dc5ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd02602b6eaab02206a7c93c6d54d516315cad157d5f034a1dbf84b2db03f4a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd450bb7327edff378e84334e73e7883acb655b56d0e64dd4ea1ede8f3bace92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a887c2788cbe389d62e26a52e8e95419104d8933e504c115aa4ffd1ce7d140f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de1756eb7fe2d14ff017c80c047cc15067bc4f34247a45d70be755aa7d8b2ce4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `692ecd205d5093599e57a87ee53452f055fe2165c4b956eba8820a67c254b7ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `858a0498ffba00871399e9a86fc6b2d22db4b8f9a30d9bfae6ad3bb66f662ea8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a256130f60add434ff44ea3355c6f8f7bf471cf9f973d0fb18860888c04e1d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3938463c098fa7f1a21e5119a5a8a2eb410b3244d025dc80019acd1fa22f19e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3b415e73d9b9a357c32ec7a4b1783e7c631c3448eb7f6e47a2c01737e919ef6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26987d7f139aca8cdc4a840437a248b80fa4394e77d6f962434e670bc8904309`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4d38834a7b1ae6bb8c8d211a447b6162302252967652151aa52e265f9f174ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3dbddc702149a8a524ebcd87b278a25f86e42169733b8113fa28036778f88822`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `853b6bee8d84d26742306dbef5005675f14a3f82917197aec6936688541ac050`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f476c4bc6e14133f2c60743997557c7091ef8abaada42edcf5a42bb1deccc87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ddc8ecf0e645fa31f7091560d95d344cf0a052164277e0f3c2208d229eb67bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8d5a40ca05474b6e0f558c3c092febfe98f919cd578bc53064528406f65bc1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `912e8954d81279b8ed52e56bef86d7b751eaff076f99e713f049e1bc5614392f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa4a187c04aa82a0f7a3d85e1a281cfdbb3ddcdfd826eeaaa6230e1ec03c9d0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `710699395df8b1d34b419ab48573206711046218e1cefb8f1dd722b9b7d0f9dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f53ae5158250db50c72e0f3bb208b5b76cdaa168ca1b311b6fdcacc5957e1b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e159d60f36f8b54efd46b9caffec9560e49e63dfb1ecce26ad668ac79541c25e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e96a9f6c8d3bb8f77437af2e5e3b333867c990bfe0f53e631eaea37fb1b2209b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `330323c607d4539748440ff3ea59358fbff9e542ff72bd27829cb47291ef083c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d7e6b8c2b6a548269c7290db295b1b266de5a1ab5b4559e3e518116d8fa30cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0100bbf950dbaffe74772d21e7948825dfd27b4a57562ebd5b8da15c259dc480`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
