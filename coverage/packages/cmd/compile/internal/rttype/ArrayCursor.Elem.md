# Independent review of `cmd/compile/internal/rttype.ArrayCursor.Elem`

**Verdict: FAITHFUL**

Evidence SHA-256: `0fa5c45358f5dc5330ca43d082d7717621122388e27bc3a30fe728b91354a5fe`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4a7c5be0d6c7f6a602e76f1a753bbbfc397553cf5d54f8503c6bcb56377a8850`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8b8019299027cdb2549a1349f9e1dfcfea33144b4ffe85797d8ccb1f6151c10c`.

I independently replayed 1,260 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `0add8f92586d60cb53ad6031daf16b78105a1dfa37b7f2fb94d777ddc4365358`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce50f10b2f8bb5f3efb773b79d0544d11764cd10b408ba6bd97ac1f607b31825`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3964e0233ce31e2dc773ed577ff7181d78d3e2877e088b25aa9fa92732c52f90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `382c7a74591a73a7fabf8969a921ec5ecc633e8cb9fcecb25b841e4789afb095`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85434e1570e04490c73a4fa145775acd730c62837f23053eaf7137e2fd9ea5cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61f0103b532a5eece2250fb0b3b231d5d65fceea71eaac381bbe67b92c8550d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92ddc218a58598aaae05caafb0d0f5e5fb9cf91daed207faf0282c40212700b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a7716f00fffe5fc2739ae18d3eadb9a70dc6b2cb4c13f45c84c6fddf55bef3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `311508723c6056f63f408370c8b69ed05484da2342d90139bbbe6330736263d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4cb1db9ebcc06cdc9fdc743f6a55615108fa10757f328bcb7b48d8580547cad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4cfbaa33b92abef25dfedfd4d9d302504ec1561f3387068826bed501e9773fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bedb4809f4bd1a9bf6b11b19b2c11d7c79422fd07f089e4a05ea7989404e881b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8cf946248e73d6f0b429034a7ecb7a9fbe6bc9aa9f8813b2d96ed42584b6b56a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a235198bb5041382cb2798a4a245dc0f9bb654ef6088e236e7b6b62c23318343`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b29e5928886614639b8c8fe7d16f2a059a3b005c01a8a5c2a0c7f182d4c36a9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f1c9b6a5a97d5f9af6692df03cb6cb23505983f3348c8d4fdeeb48f002cab3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d92365405fd25b8eae66a8a931f004269edd4a00d7cca3583ebac2b78204ddb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `446378ec48c0ade6c174d8b024f71d8f20a2035cfa178101c0fb1ca5d7d4abcb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20fa33c1c1f45a55c931dd8976aa550246b4fe7faab76f4e9fb6de30eff22861`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6a471e3718aa5b0955523d7c00605f3e6241315227060ccc438dba56acfdf21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a3631cdfdc339b30d8487a2fc85d6f3de2de0ac93806f62dbb3176fd82bf1ee`.

The array view retains the element type and uses the full resolved stride. The control includes a padded struct element with a 24-byte stride.

I inspected Go 1.27.0's pinned `src/cmd/compile/internal/rttype/rttype.go` and replayed `go run ./difftest/cmd/compile/runtime-cursor` on darwin/arm64. Pinned native Go and Lean agreed on 1,260 fixed and 60,000 sampled cases using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/cmd/compile/runtime-cursor/review` checks four fixed cases and rejects one output mutant per declaration. The scope is resolved metadata for an eight-byte compiler layout and valid field or element selection. The evidence excludes cursor writes and compiler fatal paths.
