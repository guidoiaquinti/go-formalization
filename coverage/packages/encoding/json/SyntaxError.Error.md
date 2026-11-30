# Independent review of `encoding/json.SyntaxError.Error`

**Verdict: FAITHFUL**

Evidence SHA-256: `30b40aa97bccef68a32d2311936b3305857647df142cfb015cde515dcfeb17a4`

The method returns its stored diagnostic bytes directly. A replacement rune for the malformed source byte fails the control.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 61,009 rows using seeds 17, 2718 and 65537. Six fixed controls passed and rejected eleven altered outcomes.

Previous fingerprint `7c2786fa002f1272c373381c39504b642fa6aca96d2ec9e4d86c3fb5376539a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6e7df2b9ab07656c65630d08df9713f463ec21682366884b25c16f42b2022a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbe1899f3433f331addcc05f0d624e19dadfddeedf2f566cab2c3763cbeb28d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2070f8ff963143efdbb2ba8ac2522496582f335317103ba133f8f998b2dd584`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b80e844fe48aaab78fab384deada6060bc010d7024602b9d1545e439946651a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5d87a5987ba09437368a7563e72b0b5b6d75a7e8ae03bb13ee77c44e9ecd64f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dff8edd1954900b358ca21b6d9e6ce18f0d88f6d349de6bd70daef4bce0fa412`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c17138902fb77f0aaa3f4a70a923420b9a395e6b1f684d9a0db47166c2cb370`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5ab8c287874aa47d45e4779a7fa2805f5adbd0780df50154fb50b433cc35cd4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09617ca811e6a3966e05cb92357f3d01b105d7cb1384be58834d3a95ae7f2b83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acecf9a25392119049fc50ddefcc41ca3caadad7b0a7fa496f9ce6a4b2ab2750`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9be86b7a08fa277a222023c42fe017ab37f713200a9663e8da5c675daa35afd3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `104519c2dbe0707089908c40623034c334afd085070d4053b493572e23a0fa7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `adafb9d53f48d3b8aabada5d541761dfa23792834dd620e1c4953a865a7e8e6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `768bd6874a1b608e80aa673f4ebfb787eb4ce698361f8aee19ea24c605e5a39a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb39d3436a31739fc198ad1c87b2e75beddcfbed5e05c0b979c8ac7fc1865cb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `420d72baa6e9b567bad92b58e395113199307eb1c63bc0a134fcbcc4ef3658e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b88272fc0e9d6f1be6e14488d04b13287d5b4a0c43f9a47db839536e80d8473`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ee2e7ca507cce8cab1da6b35f05b285190a485e57e9edb2004f06549a3f450a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cef98b11decbe6850c97b3db4ffe57064d467fbdea1f0a22138ba7f62ac17e33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6681f3603d07fe86254ba4922130b5eac55c8dad883cc26fb18c4359cbf273c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74029e3eb5a0ad482ccab5eedf4d57d218f710aeff5ede2d028f0ea248851e13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32cd334d7609e1d495488edbf6edcf186a9a4602b46e5092278dcb8165b39970`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e8695ffb74a8006a4482d12f6c380726ee9986aa4f7fc9632ccf7b96f26bfda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3075070a1e1d30a11a0dd075f547328c7d604e8543df87585f29969573358abe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6d89bcf445d6fe3bbed656ac11b56d574ebe844164d18b8304b5e057b56b4a8`.

I reviewed evidence commit `9c215c3` against the default Go 1.27.0 compatibility sources in `src/encoding/json/v2_scanner.go`, `v2_encode.go` and `v2_decode.go`. The method returns the stored message directly. The fixed control preserves a malformed byte, and native fixtures populate an unrelated offset.

Pinned Go and Lean agreed on 1,009 fixed rows and 20,000 sampled rows per seed for 17, 2718 and 65537 on darwin/arm64 via `go run ./difftest/encoding/json/compat-errors`. Six independent literal fixtures passed with `go run ./difftest/encoding/json/compat-errors/review` and detected eleven incorrect outcomes across the group. The scoped kernel audit passed. Scope covers direct error methods and their default compatibility implementation. Reflection formatting internals and callback bodies are supplied inputs. [Independent control](../../../../difftest/encoding/json/compat-errors/review/main.go)
