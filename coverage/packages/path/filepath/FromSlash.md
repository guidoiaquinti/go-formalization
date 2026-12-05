# Independent review of `path/filepath.FromSlash`

**Verdict: FAITHFUL**

## Current revalidation

The byte equations preserve length and replace each slash independently under the supplied separator. The backslash profile is modeled locally. The pinned Go 1.27.0 darwin/arm64 target comparison and reviewer controls passed within the registered scope.

Evidence SHA-256: `1d9466e95667e225e5b54ceeca92776bc021999b667332f3ef6d3c57fa026c07`

Previous evidence digest `d7bae4323042cbbcb91a49ecd5e0826545da4b7bd898afe98aa8045f0ff5aebf`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `1bf1e5298c12614cae996b5925ece254343a1a9f6e468e4cfe34845162a02491`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `1fa4afcf05d6b3f97fe6dcf88d2c075fa433e67a7bf950d0ea148178f1cb3449`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `682290387e6084926072b0cec8c50c071229442436aaf4165269ab7c8f40aaa2`.

## Independent review, 2026-11-28

Go returns unchanged bytes in the slash profile and otherwise replaces forward slash one byte at a time. Lean proves identity for the slash profile, the single-byte step and preserved length. The native comparison checked 520 boundaries and 60,000 seeded paths. The seven controls include the backslash model and reject missing replacements and coalescing repeats, with four and two failures.

The registered differential and reviewer control passed on Go 1.27.0, darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The alternate platform cases use the recorded model or portable oracle profiles.

The preceding evidence digest was `e15ae6fa04b9ebc5c52181729c3e61427264fcfd2c904e0e5b5017cf416007e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `def4bbac6da75d054eaa45c6bfbb9f13bf22dbc62a37a0aabbc79c64a114e573`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f768e9131246d35c0c674e889f4526154b14c73e08c03e2e3928d33bbdaae08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0feede5ae8a8c95005e6cdc45ed147787a797f7973f42d5d07cf28399d5eb22d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `104c67ce19e13e8952a7a4b33b94e4380dba7cb7acf770f8b126a4a2e1a240d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d8279b64f8aff0808fb92e39bfb5621ce57db1089b387b82844a767348ef180`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1a575be078bb67704fe4f8b8d80c9df3ca207ab994f07be0d9d14162cb90785`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5083585657e8d94bcb92159f8716763cbd90dab02daf96bbe5f67d8274f80734`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc791c907509a9eb5cc87cea95ae7dd3ed2e2e37e345d445dd4433a635bd3941`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `582cb9384aff70ea8a363360b92954f5e1c90fc023bf47ebe8012bb90e603f54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d754e7251db960cd11d0ab9955ed2e3b6359cccf306e5a4d9777fdd0e983069f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e747355be701959207a3b013deb2b498431b118a13815b91fceda3b70b80e22c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88883daf726029eda4da1784de87fd416cf1b2d82371900bdca0774e0e2051c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d818d0cc05d0ccf6c5faea6f5287ace3da48695eb864c95acd7dc8a9a1cf7e8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed050362a1327ef6af5060312b6497706e950dd0b65e5925b7c4097d17a4e9f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a99ae704f31f1993f2c3b8c0d29a8b9a849655bcf7b64f330a1bbb6c257523cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e9d53ffb3160dde40f06cd732a49870b0d14b850772deff6d6539b42d695b64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30b74df9c069980f50723b1e2a8a212c2bbd92c9271b680fd4df0b6c23dffee9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `247a4368dcdf3376bf4e8784ee7e3d331f7532108990fdd704a2c2de38db4c51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2edd12ee6b7fef03c00be9644bc49e8bf9c2d1826bc7c1c665d00b74fef6a78d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7977433f2fe4a017b794f24578c0d2ec0af198b76323fa7965e5a26c5a555d6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7379fe6805f35fe1bcc119d5430f36f6cc24388bf13f0b908cd8a5045c32f46d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4edf2a05b62056b6f21336b2ad0aa89839ecd7a1b04ffd6a4f6067539dd79c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47de2f6f059d265bb7ccf767208b7cb4bb9e0abe193e6793551cc738cb8cfe03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `069c237ae16c9f72c5c3e1f16638f259de912955028d33a0605e98fc10653503`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3efbbb9cc9dd841eac6eb5b757095e186861fa85dc58042647df14fcc5121efa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c6a7e188e152ecc424d6be6be96d66d829ef326fcb5cf7d2a660fd73b9c1454`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cf13c1883877a5d6d82ebaec784d245a31214c5deffb77849e1441779ebacaf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `409a9947ab9db28733926bcbe46aebcd1932d345f79e788693450730c9f38c70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c5dddfb47b78045d1ddb7c63f2a4a61e45f87727d53d8d7dde9db5bb8905ed5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74cef687d3c8488676f07c7712942686348cd06dc6877f37d033f366a6427ebd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90eba35d7249769cfb021198dfb973739d871af6443f196b724935c952728842`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2577210d5d7d70636446ccac8f0edff528342a72c27955f295c6c4a67d86c1cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4934e00c2424ea7103ebcc0d9e1eb404a0bde21415d57ec84ff49fc83f7fdb83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `487a7971503d3049ede4f0c673b3018afc891b95dcda668bf3fd0a7f990881ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16ea22dd703da72b958d34e12386a910378750e8d0c2896221daa2ca21753c1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25cce4f7681afed8c36cceb1fe9b46c872fc03d3e07da076998a34a996026d8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fdff98d788e41f7399d923fee00d968116314c9fa34ee3647211b17632f80a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `638e1ccc283fd7f50562414d2867550db1f349e5a294a14663ab20ed0c5ae206`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `943ac359ede5fdad12cb0bb9d3e88042dbdc732a87769caa222f290a630c4f8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98f0bd55f53bd418f6f61234d4c7bc4ab7ebb9e508d343398f1bfe5ba865cbec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3e69e380fc8f617a1dcb260469e72ca7ccb279e58d22795e88414f68a48d203`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d0022b02bd68a8579aacaa82ee8b1c7fd32f0c35aea3f343270494771ec9d0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d61f5857942f61553aa3f695a9bf4b1172ee3f93dc662c426a14b2b6d88a7fb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0fb86d0430ad2e5cc5419628a078cabb7b8ef34efa7e56d630d7319533ea23d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76690d11fc8f664834c48cd81c84b69a809769085c1713a8ccfe9c53d82fe663`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cccd6b3cda335ef6a2ec0b268bd59aff0954fe09a3d7074194fc347f30a3b905`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d979ebd8d15af4345b6361cfc3ff456d8584b9d22bcb81a09b0908b0f20aea5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `409c2c5d24c2813efe650447edc1ef1aa1c43fc3b13cdc1ea4e1c905ce539643`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `112bffd6de1bf35a31aa0d1829d5f386faabbffbcc90b0bff93b5f90a8f87f35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c3549aa569296780e01afefb1c9d47ac30f0269289448eeff75efe52e9aa4f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3b5aa9bf7e743feb1f9db402be07e4db6b9635e5c0db5b344b705e4cd341c5b`.

The pinned wrapper delegates to `filepathlite.FromSlash`. The slash profile returns the original byte value. The backslash profile replaces each forward slash byte while preserving every other byte and the original length. Lean proves the identity, per-byte transition, and length preservation. String backing identity and allocation are outside scope. [Pinned wrapper](https://github.com/golang/go/blob/go1.27.0/src/path/filepath/path.go#L102-L104) · [Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/internal/filepathlite/path.go#L184-L204) · [Lean model](../../../../lean/GoLean/Path/Filepath/FromSlash.lean)

The pinned comparison passed 520 boundaries and 60,000 samples with seeds 17, 2718, and 65537. The public entry point ran on darwin/arm64. The Windows separator profile was exercised through the compiled Lean model and a Go replacement oracle. Native Windows execution remains unverified locally. [Differential comparison](../../../../difftest/path/filepath/from-slash/check.go)

Seven fixed fixtures passed through the native Go entry point and both Lean separator profiles. The cases include repeated slashes, existing backslashes, NUL, and malformed UTF-8. Keeping forward slashes unchanged under the backslash profile failed four cases. Coalescing repeated forward slashes failed two. [Reviewer control](../../../../difftest/path/filepath/from-slash/review/main.go)

```sh
make verify TARGET=path/filepath
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run difftest/path/filepath/from-slash/review/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
