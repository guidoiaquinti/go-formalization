# Independent review of `path/filepath.Join`

**Verdict: FAITHFUL**

## Current revalidation

The model joins nonempty components and cleans the result. The Windows profile distinguishes drive-relative paths from rooted paths and preserves separator handling. The pinned Go 1.27.0 darwin/arm64 target comparison and reviewer controls passed within the registered scope.

Evidence SHA-256: `a9f49dd980f3f9040d53750ef58b03958e79640c146fa9462d99cf8e0f02b38d`

Previous evidence digest `5c6d3d4362f87eb57252f479992fd7312a489b441a701e7f6dc900ee79b23541`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `b85d26d88994967b0a1d06d8117e02a82fd7a70a2f71b68a588fecc94d8846a6`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `489264f4e1057547b7313dd57e9bc181c1390bf35774f246287850a60f312965`.

## Independent review, 2026-11-28

The public wrapper delegates unchanged. Lean follows Go's observable empty-element behavior and Windows branches for adjacent separators, colon-ending drive-relative prefixes and the root-device guard. The comparison covers 528 boundaries and 60,000 samples plus 16 modeled Windows cases. Controls reject unconditional separator insertion and omitting the root-device guard.

The differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. Alternate platform observations used the recorded model profiles.

The preceding evidence digest was `1c16c516b90366c9785048716a1a2377862ce87448b8fe8fdc5dd0a175d5a3cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4584f43d42156aa18994baea7e334df021d64d4d2fc547e2442af08363266d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acadc7f5122fbe6b698433c67bea7eae5ce5fdf4e339008b1bae8d4b9bd8bdcd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `745f03ba1292d31e5bf65b6b2f9b4e65c959dc5153363b954b0ad688c7967530`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4ff43ce9af97da1dc64efa02bed86c7d1ec6519409f37914ed3dceedef7f612`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bc904dbbfe56dfa92a6f99e04b65f7f003d5fab7e8cafbbd3dc4eeeaf70cb0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c3ea0251e6ff94dc23ea1f597e07717f6abb87496cbda06e81cbbf65b0ce69f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea7121669d1fd42858812c4dd7a027bbbb3b0114c79b45a9b84064521bc028dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d77b7d6738988fa1b25b794edf3547d88ec43fce54c285f530a7e46d5316c016`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe8375d95d334f90a3fdba558a1f6d8b3c4d61f60fd912ed9eedd9c31213e8ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6eb28c2ac649b2d5c69d5a8b8de8ec4c5bae6bbd9ef148ce6f4121131d192281`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53b52b943218e18a16261e845ccce758271f6a6b5473da06c1e003ffe9cfb185`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1a8d48d92579f00a9640d47d412aec871a2e793d7f901eec49e653cfcae2596`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9756b6867b50ada75ec8d460a24dd3995ba8fe3c80fd469cc6e8b1a96f71050c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a58a160fe413d10fcd2de16565c41b1e6378a4ed75c845bb6411e7085ffdaacd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72eaec1fb12b7047910e84c67845de6ffc302a2e87a454f80fef02df90deeff1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4f0e9b15906a301d87fbcdcbc9227529b58d1b93f89e630822a17358912d143`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca4de9aea27395a8ed5d5938b3d8d17eefa1d7fc1074eb59eb1d2ed66498ae29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d63344d89fe06ed22438749ff2b44e71ef80c57aae2116c69fb7691bf8dc9b9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `345504956735563aef481b853bbffd9e5ed60b2ba7c290864e7c026712b12f78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29627f7d543372be71936549f8b8afa8aebc657f2b0fafbd42edc7492172ade4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `feecbad1e55d827f424ddcbffa0489b2389cd8d4f64ea9825a98e294c00a9faf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76344c6481eaba7937a8f8e4d15886b0d932c71295a7efa2bea93863afe90450`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9af613e8ac26167c45a809ce671d018aa09a4d920ff050a31ec5b8bc83d13abf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff4cd635a4ac2828d76fb63939dd3d8e236bc81dfdf3f7784f27cad870607162`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7656a24094ddc0ffa1e403e808aefe7d3724902f9729956874ad96428f75315c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `442b3845bac005c0588103fff2efcc66ec1bb2ae0eab14121b867858f1a9dd1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ccd4aceebcc516e9d1395fbdd1dc087348c475b3863150bb48540477a2d085d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3468c67ca4692f680557364b848c9136eb85c983fb23da6ae60a0cb3c990656f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b36fa54ec68b0a0ee17d09c1bd304c7705a7ccd93d8a09ef0431af38d59f5f45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8e83351e55deb3a1ff7035e5aa8c40935b981bc6e80f294bb2d348a426cfa6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9933e1c9964c2d798a3ffa535328889119b828169ffe57a550df99a4df3ecb68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48c4eefdc1c4140ec9dc968777a31a05908497e157ad41ea2e177c3d20bcb327`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7247eab41bc80a555ef0e6a59ad041c7654f7fa1cc55956ccdccab8d12e70e00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `081674eb36451863e25b83ef6234020bf1ec66319e2256c8ee4b1f4372529b43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af2800bb9928eb6f3f4c08e0d7e0c5b41256d53efa9936acdf52077920304abc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56a810992f1d768571035e53cd23817314cd2ad9620fd5c618ac49c8044221ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b0c400ed53d8feb1afcd6a3d34b50ec7f628b67897174f8dfbdfdfcfe448fed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f1bf11cf6443cc89267a26fb85a2d8c7c8c9edc3f2de5a38cbf4290927605b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1528b8032c6e8c1faec004c9bea626ff577af581bf81b4eaabfa6f6407e09869`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ed8d295a8fd08f50117f7dedb133a5dcc7671e1add1ebb623a78095d1ee0dbf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da83ce97b2d54693a79c6f50987b69df7878dede11f7bff7949870117a90a10b`.

Reviewed 1ee46b3 against Go 1.27.0. The non-Windows source discards leading empty elements, joins the remaining strings with slash, and cleans only a nonempty joined path. The Windows source preserves the first nonempty raw element, strips incoming separators when the accumulated path already ends in a separator, leaves drive-relative elements adjacent to a colon, and adds a guard for a root followed by a complete double-question-mark component. The final Clean step retains the pinned guard behavior triggered by allocated backing bytes.

The independent runnable control checked 13 pinned native calls and 26 model rows over the two profiles. It covers empty inputs, colon-relative and colon-rooted paths, UNC construction from an existing UNC prefix, duplicate separator removal, root device boundaries, inherited stale-colon behavior, and malformed raw bytes. An unconditional separator after the drive fails `Join("C:", "leaf")`. Omitting the root device guard fails a root before the literal double-question-mark component.

I also compared the Windows profile with mechanically extracted Go 1.27.0 Windows Join and Clean helpers using portable separator and slash-conversion functions. All 60,012 comparisons passed, including 12 fixed cases and 20,000 generated lists per seed for 17, 2718 and 65537. The author comparison separately passed 528 native boundaries, 60,000 seeded native samples, and 16 Windows model fixtures. Native Windows execution remains outside the verified scope. The claim concerns lexical output bytes and excludes filesystem and allocation behavior.

Run the reviewer control from the repository root after building the Lean executable.

```sh
GOTOOLCHAIN=go1.27.0 go run difftest/path/filepath/join/review/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
