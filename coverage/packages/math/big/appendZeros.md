# Independent review of `math/big.appendZeros`

**Verdict: FAITHFUL**

The source appends the requested number of ASCII zeros for positive counts and keeps the input bytes for nonpositive counts. The control includes non-digit prefix bytes.

Pinned Go 1.27.0 and compiled Lean passed 61,232 rows on darwin/arm64, including 1,232 fixed cases and 20,000 sampled cases for each of seeds 17, 2718 and 65537. The independent control passed four literal rows and rejected eight mutated field expectations. The scoped kernel audit passed the registered property. The replay stays within the registered decimal windows and output sizes. [Independent control](../../../../difftest/math/big/decimal-round/review/main.go)

Run the control with `go run ./difftest/math/big/decimal-round/review`.

Evidence SHA-256: `f574fa1a585813299d085dc1c3b8e1123574ca2baafda51c78c278575c275b61`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `37baf8d944cae1279a104988554349d1579eb15d6a3c0d28a750b89d4c675d1c`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `baaf82c0be54f2d1163045be385466fb093f46c6df5c8f140febf18df8b19c5d`.

I independently replayed 1,232 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed, and the scoped files match the isolated evidence. The previously documented input limits remain in effect. Previous digest `521e4473600f8ce243f6687b852f6885ada31c48fb5c13bd79a8e8d3628fcd84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9dfa02f3ba87fd7f1cdb0bda19a196eb274cef96362f58abc20cd6583ed6bb06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a8d96d998ab89018a18e6b610b42ebf139d24f2501f94be881f0c4fb982de1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4dca3d255b154af29e63735bd3fb3b8521010e5032952d69543b956773f9f4ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f833f270e09786897acfbdc2692459425d5e4de49fd9def046426d6af06edbfa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fee37366e896aa0f46da1d10c7b9930d4143df6d21acd2d327af2f2edca021ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41147262ac8eda078ca2952ba18c7605c398722e923516b53b0a801acdb3cca0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff33145e6d9bc314176b913cb9dbac47cfd9a8a6dee2f6550146647ae90b1912`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7dfb0a9b002ca6903f54069d399f67a43cbfe7541e8d53b000edafd8540518d`.
