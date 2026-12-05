# Independent review of `path/filepath.Abs`

**Verdict: FAITHFUL**

## Current revalidation

The public entry preserves the applicable platform's absolute-path result and the supplied delegate error. The native fixtures test already-absolute inputs and paths relative to an ordinary working directory. The pinned Go 1.27.0 darwin/arm64 target comparison and reviewer controls passed within the registered scope.

Evidence SHA-256: `8f7a04c08a879e42c1643a5fb63436b62ceb6ec7031aaeaf03f4aec194a85194`

Previous evidence digest `38a2a95256a6d2a53c1cf17611b80f56f7844ab0849fdcca29a5408307aecb73`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `5114cf6bfba979470583d23024f2310779f5af2019dcddd2101522dba17340bf`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `44c71764936022650938aa2ae37cb4e9cb4c9b084987f9cd337af6c3b6f2aff8`.

## Independent review, 2026-11-28

The public Go wrapper delegates to the platform absolute-path function. Lean keeps the Unix/Plan 9 delegation and the Windows FullPath query, its empty-input substitution and success-only cleaning. The comparison covers 522 native boundaries and 60,000 samples plus fixed profile observations. The control's deleted-cwd fixture distinguishes unnecessary cwd lookup on absolute paths, and fixed supplied Windows outcomes distinguish cleaning or changing an error.

The differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. Alternate platform observations used the recorded model profiles.

The preceding evidence digest was `d9c52e57a1c594db92a37d63524e638b99e1c6562166d41e249fb95615dd7cbd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8b03c6f4924988aa775397fa3b36bcb1d28d6a8b8bb60e1e002e1eea2203852`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11f78361db844221ac95047fe5e8898f532af3fdaecb13a25b5d7cb960f87310`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbc187a0427906a42c4de84229144e2719784c3a521a6635acab6faab562aa4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59fc534370aae56154922689946f6bb91e3fda8574ea62218de101196d18d5ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7a54af9d4262aa2f1ce1b2bfeb10547740e10bc2d44d3186514e3c9e03e2cec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7ed5c0e7988fb43dd4a06b4d7d6f960e3e29dcfb5ca22e888616a6910d24eb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5a846e6d6a249cdf1a43e33de3383ac80291d2e9579c235ec749bad8ae1c8e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e7cc09b353a80edb9b1eb2ac750efc0e1035a9a6ab47c0cb28ef98729282dc6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4dc8815072b98ccc61a3e15e0e20b0dd4f2565f7cfdfe6ceb89fdba88d18d8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `866f081a48515e8d9db2ea0e9f8414c19c8be755742c01c6c9f35d43a0fdeb43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `846393580becbbf2a2127963ec80f85aea80d582dad5f0cc29780545630ebb69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `361a729b660a27cb5e2e713eddf74ee0b9828829f134538a5ce14876de2c5d77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65606ad373c88d382629246afb4f115aab3a20ad9ce2072389e8ce69f01c405c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eceae3f1c433856902dc23594e0a2bb6952e2767517cd54ef85793721dc466ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dffae58f1c90758f7e054259d5e240d7c06d5ed6e5193e83d07a6f3c921d2a4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cbd0ea1a084103d46b80b56cf8012ce3380410e620fe9e13d8455143c6578ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea26d4fa434335b92d6110a3f8c33119c9fe4b93a428ef96d1aba281990eee5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e64bf5a7f38bd095516279822f4064926ade10428f18fed3ebc39d5d56b68192`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70f0ca6151822a0b298dced2af2d95fb83c166b549fcffd82e19a8d9f7adf8bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f979eaf33df9240df009d4f8e106828d8e58e3f0acd8e3dfecf3bbfc4a087570`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4e8954b2da57f05b621995b3cca5669dfee35607d7fbf0b53d3ded84def1e47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f494207c89c38b789db4a7082e9cf1653ad28bf951eedc6500dc979f4ad41a38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `044b90a8e2d6a5987dd04f645d487170d4d5173a6d8a53bad0bd46306d1887fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `150af8e51d8eb1019ac2c26a50729a1b96c3f97e4404757a26026f215e108dc1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63a7485a2c192b8b48b714b9fe8e50bacc47190e05ae67a7a290e8141d40e7ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03b18da5b6c26d0a66fa5529f7caa37ca5fe622b7a3c1e5608026cf3b45b017e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `310431eafda8ecf9d6c056534f56acce8f5a25e28aced9f3485af48c699992b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2eb55d247f06713feae433e90380f661e59a48ca850ecb32fcc03e09e3b7d30d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a424b7971f96d0900f2bc17846332a7f65efde03fcb12a3f3cb96941cf3ce73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5633911faba26d883610ebc52be3fa7e62080e7ee87e3743708a47d8ebf8818`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad52cfdf89149a608919842e0ade72aa2db79b2547fd84bbae9d13b0510a68df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e942fcb470a89a8d4bc615bcf4389afd1cf6b63f8d825d91de3b6b095ab1cd3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5f3730ef5a165dc11ded612a9d774ed37d0a7167029fbe41ee0ca4512fe2570`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93d869ee12e169f8f775c6c404fa697887d3050f0c790f002498c6813c8d5340`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5aa16f7ad263c433832be384e313c1a3adfca05f8e66d3b188828aa93b34f8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d01bbdb278258dfde139642f21fe5d259cb8c7f25484093f420c3a0f3db59c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5c41390a4f70f039ccc7e5bbb09b5fcaed43cba1b849cc3b9f727f11d2b7437`.

The public Go 1.27.0 declaration directly delegates to the selected platform routine. Unix and Plan 9 clean already absolute input without consulting Getwd. Relative input propagates a failed Getwd or joins its successful path with the original raw input. Plan 9 recognizes a leading device marker as absolute. Windows passes the uncleaned input to FullPath, substituting a dot for empty input, and cleans only the successful returned path. The model preserves operating-system failure values parametrically. [Model](../../../../lean/GoLean/Path/Filepath/Abs.lean) · [Comparison](../../../../difftest/path/filepath/abs/check.go)

Pinned darwin/arm64 matched 522 boundaries and 60,000 samples at seeds 17, 2718 and 65537. The author also ran 10 fixed profile observations. The independent control passed 15 Lean observations, including two native calls in a subprocess with a deleted working directory. The local Getwd succeeded in that probe, and the native relative and absolute results matched. Synthetic failures distinguish an unnecessary Getwd on absolute Unix input, bypassing FullPath for absolute Windows input, returning uncleaned Windows output, and sharing Unix absolute classification with Plan 9. Native Windows and Plan 9 and a native Getwd failure remain outside the observed evidence. [Reviewer control](../../../../difftest/path/filepath/abs/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
