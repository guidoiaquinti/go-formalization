# Independent review of `bytes.Reader.ReadAt`

**Verdict: FAITHFUL**

## Pinned replay

The full `bytes` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Bytes/ReaderRead.lean) · [Comparison](../../../difftest/bytes/reader-read/check.go)

Evidence SHA-256: `1b06f97e4820dd86b3bab1dacadbdc492d516c53bd1a51b8d419d14cfe7aef94`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `16fdc873071708588d9627c058fafc3943292bae9a57de70e3f5d5b473be87a5`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `49234d88c2e8803ba657df774c180d6454ac463624b2385b1c2595fa38415d7a`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f6f532743c36160dede67ac96ec7a329aec447d2cf0b551245091be315244b5e`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `44f6bfcfe6548ccc725a41d3834f8a1f322e7b5fa7a9f00a3a63e08d5dda2cf2`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `51db846113bcc896f3b12ee901a5e8a7fdd62a8ce4dab0a935c632808f3d1f75`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2d37369b4122d6f9856c95f7d93f7e220559bedfb4b371d1a074ae5303bb74dd`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `53640d962c4f9c028bd667462f66ee2478221f1291f037c1407d2b6bfc1819ec`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `ce5683cac4f6ce83bd559159fe2fe9db32124b66654b70bfa7e2f9a7d89758f0`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `6aa6568f65cb33f065cfcf170fa436979653750c77e54925cc010b71b0ed2c74`.

I independently replayed 7,605 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. The source, model and registered control matched the integrated evidence. Pinned Go 1.27.0 darwin/arm64 and Lean agreed, and the reviewer control passed. Previous digest `677203e7b43807c0b9076793585807d6f8214471f0edadd5b5037fec2f4add71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f98e3b19a4c9782a94872139e1cac33842c2bcbfd3565e14d742863a8de05c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97ec3581f624a88dda86cbdc69bcc6cb03daa863c475624c3939b437ba6216ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8103621e2634d250c058d779e69006210ca4e5d6683792143aac94c5ddf299a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e37fa2095ddf6f213e1f13b37abb0a3a9de9b8dee819463fd5e49a1d1ebc6c47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55efe07bf8e8cec3abd5db44a13d9551903082e0a1b0897632a03c0530cc868a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d43c8345598e9829e5e45dc7aa033316fd60ff8bb273de79d5cc7b62f4b9eec4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b87b8357af5da6810bd20b58eb9e295aaa9343c79376f7704cef90bafe669d03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c73cf8fa56faa61f0731d46c033766e4941389dc467ac06f605b79f121c706e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `302d4ab46f9900cd6c48c313e7cdca79f4bd3100706d4ff9303d8a948fdfc69e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ecfde72c996f7c858aeaf310e4b81315bb0f3466d433a4e424b9145cc90b0c28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cbf1a0058a6da78e5573c1d9b69a859e91128f3b4943a376780c4928038febb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f50e020399503e8941c48b8f7e2afef0362bb2022b9c4ca7a42e7ad465b8d659`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a4fd6c86817ac15e3b085ce9f0e26a01b674f8cccfc9133e5e0f1296b223ae4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a1dff8b6a32db871146507b5739d95238959778616ed1def3529c1b54fb51ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `247286ed07c1c1497683fe5dd0494bd2d5935550dffabdd1dc14f5a81a873142`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fbb9d91ec9efae879ad543555a8b54e05e8c5449fe45b1f03b8616ef35a8ee7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33c0b4c9ab6163ab842d4319fc5bc71a3190ae34c062908dc7afb5d6acc3ac48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf43870183c40dea2485c1b9e235abae51cef42a94c4138dedeeaf52ba94614a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `535b1843992b49b6002e92fe51026b61f1856b7646fb1eb51cd561b318b56e8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cee7703c762a1e8d06224191248dc897bc836f615990723ebe6f8c9a2ad529d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9ef1f034964a45428f511b9da55e8c0506bff641b50e3f3d4bcaacf2b056107`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a96094a850ead376b8882b7fa1672f50cd0bba5a0c3d2537665017342b9b177`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6753b24dd6ce2c063e7687fd27d9266daed93b92112fc0859e5e6da57311b0bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2e0b29ed61d8ddaee4cdad7cbefba5a81e342589f761747c17dc60698f40a70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6a8ea3cbaf4167cae192137bdd81310c52af9fd2f10d89b322cf3b8c6511b4f`.

Reviewed author commit `19a3cae` against pinned Go 1.27.0 `src/bytes/reader.go:50–63`. A negative offset returns its fresh error before dereferencing the receiver. At and beyond end of input, even an empty destination receives the exact `io.EOF` error. A live call returns EOF on a short copy and preserves the reader cursor and rune marker. Writes through a shared destination remain visible in the reader storage.

The independent eight-case control passed in the pinned native overlay and Lean executable. It covers overlap in both directions, a short copy with preserved suffix, empty live and EOF read, maximum signed offset, and a nil receiver with either negative offset or nonnegative offset. A Lean mutant updating cursor and marker failed four fixtures. Checking receiver presence before validating the negative offset failed the nil negative-offset fixture.

The claim covers valid sequential slice geometries, nonnegative reader cursors, and signed offsets. Concurrency and invalid slice geometries remain outside the reviewed domain.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
