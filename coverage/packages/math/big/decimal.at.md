# Independent review of `math/big.decimal.at`

**Verdict: FAITHFUL**

The source checks both index bounds and returns byte ASCII zero at either out-of-range edge.

Pinned Go 1.27.0 and compiled Lean passed 61,232 rows on darwin/arm64, including 1,232 fixed cases and 20,000 sampled cases for each of seeds 17, 2718 and 65537. The independent control passed four literal rows and rejected eight mutated field expectations. The scoped kernel audit passed the registered property. The replay stays within the registered decimal windows and output sizes. [Independent control](../../../../difftest/math/big/decimal-round/review/main.go)

Run the control with `go run ./difftest/math/big/decimal-round/review`.

Evidence SHA-256: `0d21d32ed59cf06f92873302cd8e23899701cfd53fa4b6099ba74ea33c95e168`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1f1b60cf1354391efec857c71898474c3abed386c92c78edc2f9a8e8a1733939`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4a7c591c578c97ec1ed97b8b87482bb5c021434b1bcc83712fff897ad70e9d94`.

I independently replayed 1,232 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed, and the scoped files match the isolated evidence. The previously documented input limits remain in effect. Previous digest `5e0f40fcec014aa9fe85827d77b194cb699af555338f4170f2bd6a8918555027`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b60f4541507a87689555ca0d721511fd2344c955aa4c4be8c1468fd36dd56f18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22bdff95cbc34fa5daefd7d7334fbc0d8eb09482c8d3d779eef3032cd8437dd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ff4b7036becbbc890e320549f6555acdea568ba4acb96e8769a0e4874cad5d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e28fed65340900791ef74440ac153fb6d2f59860a446debb535338a0047f3a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0eb1e5173d7484f9609e97e930fe87e540fef9f0e542d9125605bbd8e6f53a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1afa959ea63d4103e0226df974c5c494298409def68eab2ec64c66bc8cd7662`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `001356d1ad256f20b70e7fc4b5f644b5e460c523a982204f974af344ea879e14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab90ff279eb922a636bccb988da7293b709899edaa6e0d342e0a166452895c2f`.
