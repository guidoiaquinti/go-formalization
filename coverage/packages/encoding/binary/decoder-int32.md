# Independent review of `encoding/binary.decoder.int32`

**Verdict: FAITHFUL**

Evidence SHA-256: `025ac7c2ca9f998a7cfcc414cb60a883b10e0dcd2861d426e68f55b61f3c8fc5`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5018584ff51f09adac162fdc2d7a29a3da3e8b0ed5dd45aa7690d31b700cc35c`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8e9a37cc2375e318fab335da31669114e6937877800737b462c7baf49be12b09`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `62030e86937c87f76f8289d710198907d2a24e4892f97e5a40eaefe8dcd67fb7`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `35bd195b21fb94bde777ba2571174c0d4a39af746b54d1f5f8ba8b7ec53c796e`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d3393ea096a5d84cdfbebf38b2cb94691b24186f164d7fbcfe0554907b4ed9f3`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `34e773b90981117a92948f7e77ee3b3fa9c4f2ab8e48f9af0af3a705578b866c`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `b2eeddf83ec4d003b8b1c5e083c061263861eaf2fe8a19131a50ced6556e7c66`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `827cefbe9fd4428290058ad9cfceeb7d712ec83523ed8fc16a3f0170ade144a8`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `01c3a57aeb4b33be48599b0ba2fa0f733cead194eb08b81dca06b686ded0b8c3`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `ffbd18ded364b971f2e78e03fe891fa48191df77ccd0b012268ebeea41bdea78`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `985ce3f50a1921cb52e824edb0cd29eaa79abd7ef30495321f91438a3116e994`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `b06cb1b22516a7fd6e2f9b4d80881ce9570e2986248ed609dc77d909b1c5e84c`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `454e2583d648a0e6facd1253bc2b08d0c92c2ba338931d5688625eada6282d1a`.

Pinned Go delegates to the configured byte order using a 4-byte two-index slice. The backing capacity beyond that slice remains visible to the callback. The offset changes only after the callback returns. The Lean model represents the same slice checks, byte order invocation and offset transition. The signed return is a fixed-width reinterpretation.

Pinned Go 1.27.0 and Lean matched the independent oracle on 1,995 fixed and 60,000 sampled cases per declaration on darwin/arm64, using seeds 17, 2718 and 65537. The shared control passed 15 fixed rows and rejected six mutation families with counts 12, 12, 12, 12, 3 and 12.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a15aa0eead518f091bc0d86ad9996dfceb878b0c171baf7763e664a8818ebdc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae614f43e887d3cc15ba726d3f4f60dce4ccbdc637856f0728635e94ff774771`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b45b87419662832ca49517073c51ddd2a2a67160e7ac031240883d8015dad1ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `238eb4f15af8957b84a6cbd457bf6c658b14143b08ce2525e4659470d3ab928f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fef08d9c39e0d9e62edd14ea380aa8151188801f23a6acc042454506986f5ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f78bc8f12e36e3e1986a91e2073163fb5f424416e9b33e879367690bf177e41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `007874906f82c4648908e874e52d21d119846b0fa2b8925df211598b117d6aec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80f0ff9331d02cd2049fb201281c833b5f10b05a155de62aef0dbd0d4aa211a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01321e6e22ba171fe4eabb0c809881440f248ecf350fe78d4d8bef39a1ec7f06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4382cda616a373278fcb179c4f80f19e50302b71728c2d420811555dd85764ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c99523bcf98c295f48a34d01fdc664e3e69c3e545bcebee6b931b3b270cce86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12a095b56be3e38025b0c2a5d209ef3c908fc052009320d77965543ec9f6fb65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f596c1664b75e4d9fd0cc5db476918ef881b95fc38855d38a6ceca7d5f4bab7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ab116ef1299e770e1f07a5804f8aa0ec71f1db3de4f2972be321325e0a1fa19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93512fd5a49dd080787810a00dbd64127c9a8d884e8c39048ab075f7343d2285`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43b1e717a6b2bfdbcf2fafd158da1c7c93cdf4c288ec17b18c9f46cf65d1995e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c80ad89b106793623ec50172fd3276d63397aaec5f5e86ab7ee60f5134c24e3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a739e4dc1ecd8fda302a21c2700d0b33c6b2dc519128ff59d512642fa8d9026f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `329c38602f5728180700bb69cd984ecc5758c6a2909a348dd4cca99c0e5474bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7a6182989fb7a53595e0dd0665e20e1eba63dda02fe747d0fbc815985fc1781`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `575b47f0d193295cccd5f5e5b9b1348e721389c7822ce477c7a61b61f2c373fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0038d9dd705132f9b60a23688bce6894462fc770f829e23636fc359655a26ea2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1549cef3745e83dfc3a00d8082c21e7c7a29799d6d96e62aa130fe03c7004a32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95b8b2176e0342540eced1f57b6e07e659acb3bc7c24f4a651e73ac14d43ee18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff9f6d99d491d237306e31ae19bd5c836a6eb07e63b2c4db057aa08d84ebe32c`.

Go 1.27.0 calls the selected ByteOrder method with a 4-byte, two-index view at the current offset. The view is allowed to extend beyond the logical slice length up to its capacity and aliases the original storage. Offset advancement follows a successful callback. A delegated panic preserves writes already made through the view and leaves the offset unchanged. A bounds failure takes precedence over invoking a nil ByteOrder. The signed wrapper reinterprets the returned word at the original width. A high-bit-only word became the exact signed minimum. The pinned Go, Lean, and oracle replay passed 61,995 inputs for this declaration, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../lean/GoLean/Encoding/Binary/CoderWord.lean) · [Comparison](../../../difftest/encoding/binary/coder-word/check.go)

Five independent rows for this declaration passed. The shared control rejected checking logical length instead of capacity, committing offset before delegation, rolling back delegate writes, looking up the nil-interface panic before constructing the slice, and capping the view at its width. The signed decoder controls also rejected zero extension. The scope uses nonnil constructed coder receivers, the built-in byte orders, a nil interface, and the registered deterministic delegates. Other delegate behavior is outside this model. [Reviewer control](../../../difftest/encoding/binary/coder-word/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
