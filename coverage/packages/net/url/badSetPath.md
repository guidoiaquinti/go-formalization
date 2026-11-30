# Independent review of `net/url.badSetPath`

**Verdict: FAITHFUL**

Evidence SHA-256: `d6de65c563b1a34ba88013aeed3b54eb65ae14cae8c5986a0d891d4035239f9c`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b75770407cea139fc161b1c6a83d0be2379d8e27f4d8ef88e5bfd948caf826b8`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `38978d82a861b226f1b8a41c198b768f1d9c9432ba88041d455bf18e58fff7f4`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e0cba1f1fbf0ccc79b28bf21d5173ce52f8b7ce0e5db8ca42b89e529769d2f88`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c7724b770d0a24e0ac163c6d75298c2e48a3188f0c071f935bf7b23d82eb5b81`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `fb5228c3eae2ca7eb5d81736b190b1f302488e699981ce52de96a28b2fa39cc4`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3c36e15ada009a050bc04019f8abb1070be20157bce8abaeffda1abbf31c42b2`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `c854b2b96f7395dee4ca09770e275cc6f614104eebfd42b54bf60d0e6738d889`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `ac6cc3bb554d10f37e00f99245755627e81823a693549e95a74f6756503c6e3e`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `3900a7ea7c4c465574d25151ddce77e486e8699722c7f3b2c7f9464bae6bc862`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `90a041ad15b9cab50d1b8dcd01e468bf019127e5afd568c5edf64e6ef911aae0`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `2298fa306fd8ac1917ae1ab09cd7db089dd266d359aa4f73e04d84840687cb63`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `626ddf4e7dcca5070705472314d0b80f54d415e36a872f3717a57619e5b1d4c5`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `b1c279fe86d88176bb174dd9f35972a8de2fc831a300c076313a844f8b5c7cbf`.

The shared inputs changed with the ZIP offset and URL path resolver contributions. The alias model, direct overlay and control stayed the same. I rechecked their source correspondence and replayed the alias check and control as part of the combined URL target on Go 1.27.0 darwin/arm64.

The pinned declaration is a linker alias for `(*URL).setPath`. The Lean model follows the early escape error, the path assignment after decoding and the comparison with canonical encoding that controls `RawPath`. The theorems cover canonical success under successful decoding and canonical spelling, a concrete noncanonical success and a concrete malformed escape for either receiver. The differential check exercises the broader claim. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/net/url/url.go#L660-L676)

The overlay calls the alias and method on separate receivers and compares their results, including error payloads and the nil-receiver fault class. The method result is compared with both the byte oracle and compiled Lean. The focused check passed 66,336 boundary cases and 60,000 sampled cases using seeds 17, 2718 and 65537, on Go 1.27.0 darwin/arm64.

The reviewer control checks three inputs spanning both successful spellings and a malformed escape. Pinned Go had zero mismatches. A mutant that always clears `RawPath` after success failed on `/x%2Fy`.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/net/url/path-fragment/alias-review
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
