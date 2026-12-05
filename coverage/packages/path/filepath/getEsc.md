# Independent review of `path/filepath.getEsc`

**Verdict: FAITHFUL**

## Current revalidation

The model consumes an optional escape under the platform profile and preserves the decoded value and remainder on UTF-8 or exhausted-tail errors. The control checks the ordinary syntax outcomes. The pinned Go 1.27.0 darwin/arm64 target comparison and reviewer controls passed within the registered scope.

Evidence SHA-256: `1f94ec687e6d2b9f86a881e22141845c27d62efc217ec7ee87bba84a0bba0827`

Previous evidence digest `c81751a59fb332cbee2dfcd9c533030a2622458c6628860c31c0402f72e8bdf0`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `ccc7149f21f25327d2f8f58ffbec5550380169c7653d70e07a0d3abce929bd57`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `8d8e5cf1803ea8f60c28b1d6be34c620ebf225679cec7c520b2bb56d41daf003`.

## Independent review, 2026-11-28

Go rejects an empty, hyphen-leading or bracket-leading class endpoint and treats non-Windows backslash as an escape before a UTF-8 decode. A malformed UTF-8 error or empty suffix retains the computed return rune and remainder. Lean follows those distinctions, and the native overlay checks the exact error sentinel. The comparison uses 780 boundaries and 60,000 samples. The control rejects erasing the result on error, rejecting literal RuneError and substituting a new error with the same text.

The differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. Alternate platform observations used the recorded model profiles.

The preceding evidence digest was `2181bb4806852f79b6aed3da9613ff4493c89049065422cd55a6b342a43d497b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6ccbbe2996307f98c50723e43ff9161ccd1de733c1dba3f2cd516617f53fbaa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee0217d1f86e8b435ce3c17e915eeb87cc93f1c0904488281b9df5561107f6e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5157e8ba65815b224a5a221bb3250598649706d835b9f2d2d3cc49dc32c8e98a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4db9d92f78260d24f3d53a340b0262f3542649eaf93f2710469a3d7829bbf2b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a6974ff1be08db9a0633a6aabae64e3ac174f5ed060b31daa00c630fa2ab543`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aca5689b89ee0f0c31cd0bf1ba1a4b23ec9535d04615f7571ae9d5ffdc818183`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `080948e459897cf6054ef38c4a0d76f577a0df19ecf6653e05daa5c84375677f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f894e44f3252f5e37823fac143bfe99d4b9a262339f02fda36392334a97b5569`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f787fdcf45ddd30c7f253d9b5be8ba0fbfc246c6818a54b0de9bc5d8cee06d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ea6ffbdee4aa3814e7b58264b8019ec170ebd36e909c3b3d4bae8c6197fc110`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f1368c6a7801d7c1d027f7914e6c408ac2fbff73ca1d3802bdceef1dc369a27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f2184b31f7c060eda61a84049e49cdf7e1df8d3c676204760615f91c8e64ed7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed14eefa9afdcd31e3338544fc742dae7b6fd26295f30f81d6079afd57031624`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `141c24ac01653668a0f912f700c28d89a3f7549c44bc974742f135234e5f225a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3074e4b2071a6f0df84e55d71b23d178514ae54813f9084bead69e0f62f991b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f66dfe8ebe8390fea41b853c887ed25d3417d792f752de034bd7f173b08671e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32b2f1aaf3e623e9ccad926e8deab8cbcff8f976140c2f712c20add6af5b706d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79ffd2a17007e4b4cfdb4c4a579d7290f4d3e89d7337e9ea83e9c39363152f44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b88063ec2dd19b760f03c3ce749a42be1e0f966ffff1e0c9fe5b1654232b69e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cabf173623d18fe32a8e40db3af060655005ea118ed53ac410246ee5e817639`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f04814e8b50b3729b675b5b166c071f6705a2f17eb7d831c224e165d16116ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9ec594d0ba3748d9e10b5c02f3116fc3057f58de6f0325add70e353d6ceadb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d21d004bba428c734a342960778cedd054e8f4336c209708c6955b1334eb3e93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e35a5553968fead24ae1609afb52462ad7e458c10f6b67501cc8c559f8ecc23f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61fa898af3dc59cce7449faf0f1353adaaeb427dc126a00081493ac31f557350`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9acab719ae5a9c21cfa59e67362f8517a5b70c318e4163fda4a0b7b711cc0602`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a74f0bf4fd352d29e0b6a2e037cf340a6160f3b76edbf73f7fe50ddf1dc6556`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff55e8e08b9b7e6bc57ebe83463afecdbe033a2c4b52b93c0427ac4624e52053`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2963b6c2c7e805f017323ae641a9997d6d54212d1eb8ae25f239b9c7fc9be1e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e53a9db61393fe18225f2b0e301f24a28d14e7508d625a19e1f8edb5521d104`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `700e271ef7f209e24e0f76e69e157289fe30a2ddc7704cfc43f3175517ffd9eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5853d0b3900da3f202292e65a4b065c5a5065c32173f73a55e61c9fbfd4914e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63e6e20cca0a0700d7ba37fe56432c037bccd8dde211ae2584415d38e98c7b01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6139bfe0bbf87581855c61aa70f9aa9046c45bbe6808f2e21189db52f413652`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d7ee20411931a9bfa293f12a9206cf95e9fc811a30af2621bb62148b272f758`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de9c644f0e1d191b20f5c3ae90f23a32cfd16f45330c9eb9133687f2a00105e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f36981ddda42e625e57b1910a70f3f44d074d7a058964e33743e385da4d998e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f463c46990aadf9ce4c6ebe1c0c72b76726506f74766911d9cd431af19f013b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ee2f97f664dc4c33c83a5dead85f7948d5fee8898b539bbc74c587255d007fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7bce33952e89b1b5c997b7f49e0ab76afd079b3d706fb13b57814fc051d5dc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a504a95ca723325c21279975f1b023543a7ac4bb40ad0114031f1f97c970a84e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93f2d9d2f71c59598ffd68d40852f43a57c5077610b9bda5a17e1c2e5df1afb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82cbae9af58a2190e621dc3b3023e1457fc074309427197b198badf663ffa1b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98c780dc310d92bf4ffcc6169d9ea335efbcb0be0dad94316f78f1856895dd87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `095f4173b6b3bffaae2a81e98d5db3c37a142173e092b18dc67e3b93a65b245e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df4c758664a4c112963cdd934d687befbd19d660039360a56bd7159b3c0efd55`.

The pinned helper rejects empty chunks and leading unescaped hyphen or right bracket. It consumes a leading backslash as an escape outside Windows, then decodes one rune. Malformed UTF-8 and a missing remainder return the singleton `ErrBadPattern` while preserving the decoded rune and remainder. A literal encoded RuneError can succeed when bytes follow it. Lean proves the early exits, escape distinction, and error remainder behavior. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/path/filepath/match.go#L200-L221) · [Lean model](../../../../lean/GoLean/Path/Filepath/GetEsc.lean)

The pinned private overlay on darwin/arm64, separate profile oracle, and compiled Lean model agreed on 780 boundaries and 60,000 samples with seeds 17, 2718, and 65537. The Windows escape profile was simulated. Native Windows execution is unverified locally. [Differential comparison](../../../../difftest/path/filepath/get-esc/check.go)

Pinned Go passed eleven fixed fixtures, including truncated escapes, valid and malformed RuneError, and a valid rune followed by a raw invalid byte. Discarding rune and remainder on error failed three fixtures on darwin. Rejecting a literal RuneError failed one. Replacing an error with the same text and a different identity failed seven. [Reviewer control](../../../../difftest/path/filepath/get-esc/review/main.go)

```sh
make verify TARGET=path/filepath
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run difftest/path/filepath/get-esc/review/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
