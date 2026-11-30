# Independent review of `encoding/json/internal/jsonflags.Flags.Join`

**Verdict: FAITHFUL**

Evidence SHA-256: `4c9002a184fac00de39f43ea2811fa7a3d9a9a2e0db105a26245d6e6aaea42be`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b80ba68f87f38bad648ed05b0f8a86e081572fe83d0721567712cc3833ef4d8d`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `64f6f909fdd930b39a3cb98741193359e3f7b69e504947ab9065e6d8c8224992`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `64234037a9f64c20c8b06e2616180700b31278e544777860e822ff3fd661a629`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5f9db2f5eeddc9e9135329cbb46f2202e3eababfa625fa1803bc8d9d39b0f402`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3d2f0850a32acb3c062334d19db1dd7e6883e610193507a19820846cbdcc1739`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6e517b928daafd0697da55aba43758b332a711cd5bb316cdae4ca3c777f7e142`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `94b0772644d986658650b3c8ef8f84af245e2b2b94619bc4bb05b7f76a679a43`.

The source ORs the two presence words, clears covered destination values, then ORs the source values. The control rejects omitting the destination clear on one fixture and masking source values by source presence on two. One mismatch uses the raw low bit of the source value even though the source presence does not include it.

Pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 32,768 fixed and 60,000 sampled rows, using seeds 17, 2718 and 65537.

Run the registered control with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/encoding/json/internal/jsonflags/flags/review/main.go`.
