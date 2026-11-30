# Independent review of `go/types.ArgumentError.Error`

**Verdict: FAITHFUL**

Evidence SHA-256: `0ba084577085e1d386c2cb5cdf4d01e155a12757b5eebfe5b2d93dc9280e20b3`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f2311adcd169c1b867194456c9028052cc48c268319d1346d8c45bbfe87c1a70`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `79b1e425739da796bc6ae5663660301918103b99e960a1b872efa959d325659c`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0364d9b9ba10fbd7afc1339dac6b0901b0a303486b1501518a2775ae4a564011`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bfcdf07c43a8ef3fcce59b81f2df018c4867454105c3e3c84c3c8be0e0fb2d1c`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `526594f9d3d80934ef10734706530a93e9f3f43ddaf9a3e638e9dd047bfa61e8`.

The source delegates directly to the contained error. The control distinguishes a typed nil error that implements Error successfully from a nil error interface or nil receiver, and observes delegated panic occurrence.

I independently replayed 128 fixed and 60,000 sampled argument cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0. The family control passed seven fixed fixtures and distinguished seven altered outcomes.

Run the registered control with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/error-views/review/main.go`.
