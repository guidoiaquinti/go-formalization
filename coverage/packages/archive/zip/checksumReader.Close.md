# Independent review of `archive/zip.checksumReader.Close`

**Verdict: FAITHFUL**

Evidence SHA-256: `3d379fa7d5a5d02af3180f0eca55c5f4ad79aeae701d84ea7083763d79ac736e`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `28855794fa5e93b8f9815212f9f38587351ca4a41251192e262fc51a9cc6b99e`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b67933c329db64cf9592e0a5a09b47aa39f0e7822bd70f554e926cb30ab91b7e`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `fe38ef122a8dfe5ff2e1391a52b1ef9305d4673ff58d3a66c0f0f6720f339391`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `93d1c6e54a102637a684c76cdec039c81e21a3e8d786792603380ad87816f01a`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7b9f33a24997ef2db6a742cb85731c48b63840675f859ad68cfc10b3e929edbb`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `61a97a46d91d17fd855f97020da868c5d8c473c0fe8cfa6f6996328b921696d1`.

The pinned method forwards exactly one Close call and returns its result. The fixed controls distinguish callback error identity, callback panic and nil underlying reader. Native checks also observe unchanged checksum state.

I independently replayed 1,080 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. Both implementations agreed on all rows. Six independent fixed fixtures distinguished eight altered outcomes across the group.

Run the registered control with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/archive/zip/directory-io/review/main.go`.
