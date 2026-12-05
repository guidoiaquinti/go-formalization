# Independent review of `path/filepath.Dir`

**Verdict: FAITHFUL**

## Current revalidation

The source locates the last path separator before cleanup and restores the volume. The fixtures cover ordinary paths, drive roots and UNC roots in their respective profiles. The pinned Go 1.27.0 darwin/arm64 target comparison and reviewer controls passed within the registered scope.

Evidence SHA-256: `b4b7d9b6be4a7ef04dac0b16fc57f6ea3df88646e3adb25cbf656724d6b82784`

Previous evidence digest `0dead98775463e6bd383f44691568299408f7663bf99dd7d94de6f57d43d9063`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `bdaf5a9157bb45a3cc05469199a839b540ef75e8358907994e61b10215da286e`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `ecfc60ae3d28534d00576f50a2c4acca7ed2e6cb4b7abd101442e423ab3d1b6c`.

## Independent review, 2026-11-28

Go finds the last separator after the volume before cleaning the sliced directory. Lean uses the split prefix, drops exactly the volume length, and restores the normalized volume except when the cleaned dot is redundant on a volume longer than two bytes. The native comparison uses 529 boundaries and 60,000 samples with 17 modeled Windows cases. The control rejects cleaning before splitting and retaining dot on an exhausted UNC volume.

The differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. Alternate platform observations used the recorded model profiles.

The preceding evidence digest was `c292cbecd4ecfb3c19c52cd59a3e09ad1f21497c6beeb9b88a7435a7cc38cc46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `956032b07f30eb33110ca2e5544ea324a477ef81f159d885cbbf7e3e1a6dfa79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fde5215bf338324fc87bab221e3921019e5db2ee2fc6a86a8877504520c334d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de53dd009941977e0aaba3fb9d4acd569bf63c7db044f319c1191ed0e7b991cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20dc0dccaa870620ff41fe80382510842cc9fcd59b04c8fb9ca8ba56df1d5485`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e2a575e43110395b1b01f0f869ed6a78f0da918edbc7f78a6d5e80620f9ddec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af2836764c9e26bc6156a8592bba51c71c7fa59365450f51ad6a17fd11cea11e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `568d0d19ef788353989bf2ae06a96c570616681405b1933c1e7499a8162344e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b21ff600040f8528669fbb9a6e290a613314591b0a4325ee334cc0283f7217d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b05d6ca0ba5963c5ca569d363aef2d25e19adec0193a6cdb6df2a8221f2de916`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da51c3d80cc301b2c2a0b7c0534cba87889774480721cc02499074ae06ace274`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `487a71fa247c7907b01e423f4c88e23c077207ce5f6af59e5414553d22a45179`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `950aaa592a76a8f87772d6a7dd9f8a5aee3c95bd6c4863648dfd64b45a55e7af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f13bd7150787378462a149c361123fdacc88ac80767a0a8f2d3c2876a68ce881`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35fbd58e8de9ee1fea8a68aa1715a34b0bb9ccc27528162bb1da7b8a0caa27d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2904d283a58f55177b98edbd05354dbaeabbf4ef4296933b1c551b79219d491`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `faed97dff302bdc340954cef8eaef528a5a11e96f965f1f61c10ad2f808d2d87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9ece17174cd6636779be4a1ae36cf8116aca1d3df564cbe451f407ee94b91fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3333804e607f5325a819b2d8f2c2887badf352b0307ae39b11cb2ab1441f2cc1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33bba46299ff066bfdb9afa88e293c670e8b01c0f10d7718274619a549fe8f5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac543439b9efe221b704727fb26c1102a6f89933a780edf533c1fd50d9301908`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a286c06ca7caef26d2341f58e1a64bcb2606da84de266a019ccdec8749b8bf3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fd80df607fb333e65e7bbcee49aa3f9ba6a7f2fb345a76c11e853d2f93c7726`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e516696acd7e6690f2af4a78cf20276e68ebf9ffe85b53f3c0ff8cdf3269e34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5cc9a9c3a55701ea3a746c958afdfb446897391a0fbf023e99308cbcc24b9efd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55f6dd8c97cad04026a6b979f7c81413e9ed7e4ddfbee418f14c21e9289adb84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2695be36340b21ec0df5ea5720463b380e994b90a554c81aa28d9be84a68e4e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fe9f9dce073ff019c5341cb99adad519f113b98f3b7a4c8091898e1dca7be9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `958b7cad8d65f4e8783413783229d6bfb4b9065e06f69b802274ce8e558c1dec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1d98fa3948d7226bb420da28439e9b333a05652c2ff8de5ef6f5841478a4e7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90cb873904f24c0288ee60109a0b580684345a28ca4c82765877e7479eddf7ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3cca2aba39d2aa00fe1c2ad2f4a6af8dff01ba8e94e0ac7a941e832568589f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a61e7f943ec705496be719ab235f7f9eba329b166d2593de1d3519a915bd4188`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `353907619645ba5fc3775abf309f301db129cfd7c4b9b8c3ccb52db6c36a096a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `474b203277b4325cee55d435afe56bc5fb151cce300af6bd80c508df2ba7a537`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0fe8638b594c52dd02eecd1b523410fc2c568c90c761a8551cb0179932991d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba51502695585610540484c455dfc7477f3d8a31b0d2276a291979e4fac893fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c4b4b8f944092ac439b59fc0f6c2ff2aedd7c4e8ff31e359d9bb4aac263d4dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d4975cbca069004097108e274c7feda11773013fb498fade95bb515454aec76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fd56656b01ed429d92cb78541e89cb626029a741c3c45418836bd7857dee469`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7aca9d9ab32e5327d1e01226f4c97dd0295286d43956c2bd90319b19ef3a8889`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83e2d4c466923447bf223caff6d5dde132d9ff1c31702813022941a44e7948d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c02669204d27cba6effa0e3cd254ab879e0813cd6b12ea463cd3aaf842dd306`.

Reviewed df1f776 against Go 1.27.0. The pinned implementation obtains the volume, scans backward over original name bytes to find the directory boundary, and runs lexical Clean on the directory bytes after the volume. The normalized volume prefix is combined with the cleaned result, except that a dot-only remainder following a volume longer than two bytes is omitted. Splitting before normalization preserves the distinction between `a/../leaf` and `a/../leaf/`. The Windows profile inherits the pinned materialized-backing behavior of Clean, including stale colon or question-mark guards after parent traversal.

The runnable control checks 14 pinned native results and 28 model rows across Windows and non-Windows. It includes drive roots, UNC volumes without a directory suffix, exact malformed bytes, and `./foo:bar/../leaf`, which yields `.\.` in the Windows profile. The control distinguishes normalizing the full input before selecting its directory and retaining an extra dot on a UNC volume.

I also compared the Windows-profile model to mechanically extracted Go 1.27.0 Dir, VolumeName, Clean, lazybuf and Windows volume and guard helpers using portable separator and slash functions. Nine fixed Windows-profile paths and 60,000 generated paths agreed under seeds 17, 2718 and 65537. The author differential separately checks 529 native boundary cases and 60,000 samples plus 17 fixed Windows model cases. Native Windows execution remains outside the verified scope.

Run the reviewer control from the repository root after building the Lean executable.

```sh
GOTOOLCHAIN=go1.27.0 go run difftest/path/filepath/dir/review/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
