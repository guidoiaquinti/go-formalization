# Independent review of `encoding/binary.littleEndian.Uint16`

**Verdict: FAITHFUL**

Evidence SHA-256: `177f880a9762981c14130bb838f15619375f0bd01850cf70cb9d97213b4ce2f8`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4080858b6d5677b244cc1dcac22afe72872c18be7e68ac35f372e3c0d2f4bc3b`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f82a513310aef855b6e1edfacd7b9bf74a37bf69719e74212d476c62155f8017`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `335d2b8ae8196a6b001abc1525481486f09b1df16a124c6ec994af189cdea9ab`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `93eea72712b268d301ba9245828eca6e01bb3a656e697466cb97aefb0838938e`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4dd92fce95022122084977cf50b50bd894144cf0d9b529615d8162a389a34406`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `377e81ffcbc67a6bbd2e34fcd96d24a819ed91bf4c0fc5452b3f84e3aa50c283`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `d7f03f52c4d1b38f43d12ef6cced71654e068cac4077496f58f972c83cf56cc7`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `415e30c5e64143a12d33aa9f1c7459e61e76395fbad5a3b8affcf860a9262117`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `34582656b5c9d4077e6864e5da8f8dc8a8d25e04ac4200e75e57e4fc11933bad`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `46c78ac3eab60c90ffcdac67fac777dfa7e7f0e61b9981650222852b6a76fd1f`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `96e9f96c5874bb5bd0da7b0a05da6c46075c43f4b408b4792c73fa8645f4d890`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `c4f66616ec360004704c89e7f03ad18eb9e8cf6e6f1d8269c80c783103b4711c`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `29fbd873d26f5fdc1aa45548693c03a9fbfb2aa730b4d0911dfbb287a8683f21`.

The pinned source checks the final required index before reconstructing the 16-bit result. Its disjoint shifted byte fields agree with the Lean base-256 fold in the corresponding byte order. The two Lean properties check short-input failure and prefix invariance. The differential compares complete results with the independent bit-position oracle. It passed 68,100 boundary inputs and 60,000 sampled inputs across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All nine reviewer fixtures passed, and the opposite-byte-order mutant failed 6 of them for this declaration.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4b11984fead780177af1e6fb743f4b8146afee472770dab0a5e76a1e79cf87e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54bc70bf72580971f8c20911b1f74f4e7bd495f201ce2fa31a927ce7a678d6d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd5609c7ca42a2c1a7ae1e5e46b2514e162f3b1d5e449767cdeb1e353dfbeab8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `233df1c7c14de0c2bfb5cd26c7e7749d14624f89b093057ad99d49a4e806dce8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40500b2e8b07413c33969111646fff489ad23634c12ec3d710fb1d5519ac2e5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e9f5914fbe6563a49828072d6595fc17d523a3db5bfa5b116b4a8d3999c78e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c5e7a42f478c9d2ef62c2a2a4e16cb4cad7a4300e8c17d907cef6f17ee80a4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ee3424687f93ef9b9301e987d3d98d7de73f7b498537e5eea3a6963773c49d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad88a22cd0513faa46942edce6e8df2de02562fc6afe9e83493e66de5192b831`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01250f51b7ae1f5e096cd46618c82a48b72a6b1b8f92edc800ad15625c062b0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `558d582349247bd28a97d6ade92ae2e0c8aa7f4f9e6c98a656969d80b77f4ebe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3723b69622d1fe774056e7c4c987221629331e6008be2420c10d4dabfff7baa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f4cce5f2f9be6dfc4edac3815eb93d8020fc519cb0b74a6da1aae8863805ef6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7d7973de9a4422ce62b0d796d50b8d249821f70d2c876f93739ce2838fd118c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1ec83f530e0922175915bb68b44ca74ba7717d190bb767d020bc041a9325391`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2477959fa4f65d744da76147cd5040d7889d3da0ddabc2096426e81f461f28bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1099bd872414468ab1b4003873a55c3515e4421c1e9c13c1105dcdbe30ad5937`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6667481daa159be221cf7954a2ebaa7701ed9bc9c0a90130a3b35622be03f273`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7727c386f6f635cf83108632345cd3b69d871f7f1017dcfd0337ba24f412b472`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5712e0922c09b0787d23c24ddb652262b2c86e7e0739213333798e155c476b96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f91f0147b452bfc43ffb0847a6d8b871567c794e87b9a158c38817415689ae8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78ef0a18ccabd6c4858ab99bc17f067e16366ab7fcb2d7b63164fbf8602e6bd3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8423489b936f4b72017c1b7b370f00c57002352ae0611ea8d0bd3d1ba18f3671`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `edbea2f999418134be63def9e80c326827c70f8996c203de2c23fe82575e598c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f753350d1b8145af8e64c87227e2dbe4f0c823f5e6afcf0fd4dcfb9e70705aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72f1a6aaf47818ba456e34bb55a79946abdd8a8c3ea60eea5b80f9925de8454b`.

Reviewed 2fb84a1 and proof registration fix 989358f against Go 1.27.0. The pinned littleEndian.Uint16 checks input length before shifting and combining the first 2 raw bytes. The model matches the endian direction, ignores later bytes, and returns a bounds outcome for short inputs.

Nine independent fixed cases passed for both Go and Lean. The fixture covers nil, allocated empty, one-short inputs, unaligned views, asymmetric byte patterns and poisoned following bytes. It preserves caller backing unchanged. Byte-order reversal and using backing capacity to accept short input each disagree with a fixed witness.

The full independent replay passed 68,100 boundaries, including every 16-bit prefix, and 60,000 samples with seeds 17, 2718, and 65537. The scope concerns the exact scalar result and the bounds-panic class.

Run the shared reviewer control from the repository root after building the Lean executable.

```sh
GOTOOLCHAIN=go1.27.0 go run difftest/encoding/binary/endian-read/review/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
