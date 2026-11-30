# Independent review of `cmd/compile/internal/ir.Op.String`

**Verdict: FAITHFUL**

Evidence SHA-256: `c30642be5dd094d885130fa0467d14ad3d40deaab688b840a18b415df899c2a7`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c4566286926db85ffecc2802d1c6a25c835b3ab1b4c32c6ff51b173f06349cfb`.

I independently replayed 4,096 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537 in an isolated worktree on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The scoped evidence matches the isolated files. Previous digest `497bfb8f32f8e79043e45e55df824f302b4a169380badef7b5ce78a056859590`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58bb6b01d7fc65061321f08a00c4e4f674fc4206c2c720fd4e76de967d26c715`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1aed0962a29e0b0c228532ac93f28cdfec5ab7f45571ece1edf2fecb9cc4aa21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04f250e7029812200eee5b0b05e4dd14cda4f6399ab40ad5712109112acf2edd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1057d779648f80a0b9e9b4f0eb1c9f289df479464e5b784e6750d6f8aff80d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0723b341fbe8442d8b34242194f4a3996f7e4536ff92e4b25b92faf054cfa98b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `676e9de0e7f8c561c57c2f4a43faa5312ffc5f058a360b543acabe83f960fc6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6eea476124bb5b1657ffa52433326314efefee4a8c4e396901b6c376b28c19f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35a13bb503cb292cd6e1bf63bf570d9d152730f29fc93dd9f87e65bca0677c00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb2f3a2cdb1363c8ad8c140813fa45577f972bd92c9801b88225fa36823a3815`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a50129e30c06b08ed9b3bfac1424246edcae7597624c1a5c56766663ec3dd2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dec1b641f4ac919f69b37dccfb6c3eae43e13fcb1b6fbaa038747b7b0243a210`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32da2d3f0fa0b5adccb2575292efc58e3f805031578c0284a2763baccf55fa38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24b4983a2de948555a5c4539d6ec72afe852d0bf835a62a39e65a3a6b6519abc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7db329750dbbec5dd20ef538e1eb359eb69abfd6825a768ba741362e3708c161`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e93000f93cc805595e66da99e4ea128074c891b403e01a7c90150a9d72c35663`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf396f969d0af9c07f1e4add0b66b456b9909a42b30f305e23553076c7be4687`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8c73611cf9a8f4abf247a4b0605d55b44815cfc92e995e5a48945b215bb4d69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c015a7a8f591cc1e44972b299fd6d6139031f607e782e15952779ac20b55458d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a238b2a59cfa835d02ab179fa310263dce53f07a1fc8d8c2946646cba48fd9c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97752b220a23eb79fe7e5918860c00a69acd10afc82a71a4e9f3c24e1daea8b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4eeb12032c25714978de11db5d0354c53aa7f45784efb249ba7d0533102420e`.

The pinned generated names and decimal fallback are distinguished with a named ADD and the unnamed byte 255.

I inspected Go 1.27.0's pinned compiler enum tables and functions and replayed `go run ./difftest/cmd/compile/ir-enums` on darwin/arm64. Pinned Go and Lean agreed on all 4,096 fixed rows and 60,000 sampled rows using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/cmd/compile/ir-enums/review` checks 11 fixed cases and rejects seven output mutants across the batch. The scope is ordinary operation and class metadata, valid Unicode scalar verbs, and valid slicing-operation codes for IsSlice3.
