# Independent review of `strconv.unhex`

**Verdict: FAITHFUL**

## Pinned replay

The registered comparison and independent control passed on the current tree with Go 1.27.0 darwin/arm64. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Strconv/Unhex.lean) · [Comparison](../../../difftest/strconv/unhex/check.go)

Evidence SHA-256: `e40578edc0a9821a8e9f6f3b917232b609fd1601f9de16996aa39e6675e3a252`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `58db6c137bfe47cbac671256912a1b605696487d04aeaf3b1872a67d577cee45`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f33a1750ff73c67fce430ba93f1f1de5893dde9e59b8cbfc52824eff1520f54a`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f605f1cd82348efb59913c9e29c09a61423642c4fd9bee840e96ac576a0ecc2c`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c42b0c8427e5bf3842aa3db75b9f9b2ce16b8162b04736665883630d06a7f92f`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `12e449c77a897190ecd98a53650b830ad3f592f43f0c82effaae23a43f2ed388`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `beb4967c6bff79a79546225ab701e0aca10d1c0e353dcd6138f81dcb670340f3`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `0a0d6576a75cfecf6924f9859d1f32ce3ce2a1cb9dabc8f9df0c27853230a17b`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `690c7a4c819f2fa5904c91770e359f37c468d067b07a49123f5c4591a30b4308`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `c1c83a367999d4850115ed4a84fcd202c2e973942ea9f4621196ca87e1175013`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `3a903b494effbc333abdde7a48dd8140044f53d02553b514a70bcbd900810664`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `858f402bdf56a9119ca0cb63b94cc4cc8f1c5284e743c395375573a6257627df`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `52503b3ec7c17cdf8e57097317972cc3a668b38823b16578f7bf9811d6a02be5`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `1b2e67905d5854ee8f9ff109055b1dc9197b2afa636504819fccab0477e6315f`.

Pinned Go first widens the byte, then accepts ASCII digits, lowercase hex letters and uppercase hex letters in separate branches. The Lean definitions reproduce the same offsets and default zero and false result. The two theorems characterize exact acceptance and value for every byte.

The direct Go overlay and compiled Lean agreed with the independent lookup for all 256 inputs on Go 1.27.0 darwin/arm64. No seeds apply. The control passed eight literal fixtures. Across the entire byte domain, dropping uppercase digits failed six inputs, accepting G failed one, and omitting the letter offset failed twelve.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/strconv/unhex/review
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
