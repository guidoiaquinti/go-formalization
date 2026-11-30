# Independent review of `archive/zip.fileWriter.writeDataDescriptor`

**Verdict: FAITHFUL**

Evidence SHA-256: `192caf82b6a7f2fac927a686eadb90b44e7031a8f5734bfdb0d5c44c8c1ad9af`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b5bf8054623950518b209a930037fb293f7e16e975f375bb7f2978eef777d223`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `64f9a2affda9f534c71fe686c4d9a3f53aab27da76f95185dbffeafc8d4df9cf`.

A disabled descriptor performs no write. With descriptors enabled, either 64-bit size crossing the boundary selects the wide packet. Native fixtures distinguish the separate narrow size fields and exact outgoing bytes, and check returning the original write error after a short write.

I independently replayed 2,956 fixed and 60,000 sampled rows across the descriptor read and write suites on Go 1.27.0 darwin/arm64 with Lean 4.35.0, using seeds 17, 2718 and 65537. Nine fixed Go and Lean fixtures distinguished ten altered outcomes.

Run the registered control with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/archive/zip/data-descriptor/review/main.go`.
