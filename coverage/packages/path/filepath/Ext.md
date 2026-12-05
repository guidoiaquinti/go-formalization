# Independent review of `path/filepath.Ext`

**Verdict: FAITHFUL**

## Current revalidation

The model's backward search stops at the last recognized separator and returns the suffix beginning at the final dot within the component. The fixtures include trailing separators and bare dots. The pinned Go 1.27.0 darwin/arm64 target comparison and reviewer controls passed within the registered scope.

Evidence SHA-256: `81ab512ce36eaa75691a96c800606bfe76e49e01fb24b0138a6d25d6eeca23dc`

Previous evidence digest `b91d02a855a357389470aff074f3516bb5774caeaaf8a2c79a5a3234714b1009`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `1fbd7fc84acde8c8e659734c2927c625dbd5fd37ddbb58c83ef6d64cdcdeef0e`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `f6d0eb498b197ea51c0bf4245446479b05f6a34b1fe9827a92d64aa8d8a5d481`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `fe197ce19e9ca6c8464d53e20cd6cf4f3bdfc34398712ed51390bf8078c815da`.

## Independent review, 2026-11-28

The Go scan stops at the first separator from the end or returns the suffix at the first dot. Lean mirrors this raw reverse scan and proves the empty, dot and separator boundaries. The comparison checked 524 boundaries and 60,000 seeded inputs. Eleven native and modeled-profile controls reject a Unix-only separator rule and accepting a dot across a separator, with three failures each.

The registered differential and reviewer control passed on Go 1.27.0, darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The alternate platform cases use the recorded model or portable oracle profiles.

The preceding evidence digest was `d3236bf4c44ab772d2fc17cd89a25671db8391abbf64c3f42b03d2172547aa4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9a835527bd9a9e7aa65982956ddb78352e46174c64163a61bb78f712fbf8a1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2571687d49f1e056794a63d6f6539de9abff84c3c29e171456b2f1dfcafc45a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00c0374ddfd1f208f8ed3910e17edf516826b7bcd21afe9b9652ba0c99361d70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50ddcd8b007c293093a220932c8a3d50f2f48ca22037e6697c866c7256fdc7af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `845c0d72768702fe29c2fe2ad0473f1b2cee33625f5f61f64ac7d33317bf3098`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c99cd760fbe15510d0a686f113c250a832821ee4d8dcc163d53a497781e115b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2690c9645edf1b47d6ad48139b1343553a0cade145722018cb71c230c5ac3333`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58b8428163945b3d76f957c24bd41e4a686c3fe3e06041a60cb07ab8febaa630`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc35a7cb36534b67793277e281f8e68195b152148eb41c4eed92e92c40736e6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e146f9f535f1dfc7cfc39ca2c98e1b26dd8dce649a0bf60ffa79f6ff401a9ea1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee3633863618e08c8fc25ed10b642a42b2fc70bf345dc038305c62285d8f8b78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d64f3d77c2521aae2d9f15bfb921da6211994f630d3133bcda6cbb4b8893ca8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `351c47aa46516aac3d537f26013963b91c0c3d5a5a7b8d7c86765c892aea23fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb29944f8f3dc2bd3a8affe7ac242f273895e18af25318b418cd5ce89e636921`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `643ff4613e7aa9036755db5fbe3db20b081c3477929302fe280529c52a7512a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9175c1c2a1b47b34af959ca63c5a4fff80256e91d8f5d085cb432cf9ea6b7b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdacd3a4e0b48945275cdcd57888b498edc2eb296afb17758f413b91d6d789fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `950bc65c5fa6f3f588bd8c7387ad06160e07b2c1ed47bb6b00fcb1336f1a45dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `827538efd7b682e1f83a3c509e9f33d4e452b9f527d2c377345a1898923ec752`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `adb4aeb2c7266c008ca245542961e3cb7c62a4698cfe7ac0f4473fde8b44043a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41255ca4b177f16955d1405f2c511efe3fa30ed2db8b4d8869c481217ef2d2f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e3d60d4cbd958f6a51e1035f3c2b08e223d666639fb4b39d8e752c7fe1825ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc4aa30f52dc162354fb3c09536eb2f7ae46def45d35c0f40eced7ada811c890`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd8cff2a7c741bd2dd13c876ce1590c1f07784db9edeb34289c5131a23320a54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dafc8415ce2266c6238a700228b386f2047e4f5262ee8399c582853dc129e7f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fefda81af0287fcec09d1e106ee7500c34c42bb90e49ec629d5a49f144ed607`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f0e385bff08670dc471c009bb03792aa4ed59ebadc2f1be04c7c673d1d96c73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b0525e198b57aaa96d1bdd8b9068496eab5a237e9c8f21da46e0915d79a6a5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6dae25771e3d5b03aa524054ba3135542a608cdb5ebe8cd15943671d26ce7e72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ea1614758b4225482d8c89cbdec9291e81257de159f8332f9c1b9214c7fccc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cf3878bc2b7fb5e553410d03f62881e2e9a581885b5b14f0804735dbfacfee2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b278f1fc525d7732201ac74fbdd45a9021f1e76cd5f4969ae1dc93c392d726ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4bf5b32d5fcc9ac432d6efdb1ec38bd64414d697301546d48259edcd44926cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95b77d5a79fcd3f2ebf3cefbc9f4f68ef6945e8bcb0b191cd400c1370f803b93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5e975ffd676dafc60d5adbfc237fcad6e31b746291c9435867360c1814962e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fca3ced46f86622799c4a228b5761e5b2b5b5527b864a11e2ea888c9eec6fe7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a0e9b4ebd94739024310d49af0b340432323c6ffea618c29cddf66eb55e4ddf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c4360461a30deb85ac869149b45d7b27643edf9fd779f16e419b775c7e6d908`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9f2bcf6c96af28c7e144f866704d45debb6d81d40f8a889b3c55059a74e23f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f00b8e111905d716b78c2ce6987f59227b8bc1349d859535063e649c8f8ffb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b693ea70f329d45e7c18d058df1b10783d08d76eca78557a544f992c34d56a81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3271199c074fe5d4c3e1ff7c49c4bcc59cf1439721d8b4e6679b5db6f82eb304`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98b33b9521b10e91e042a9cca97dd682072d8246f3859bea22f32d9918509830`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `427e5420f514a2214defe92df7606d92b25405d8a381be817be74a4fa6b7059b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3900d72c4ee109d97a8ba5f4cab31018641d6d678ee9ad424faaabce149fe047`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `611025c825ad0b7c2f20dd7f2d976da5aea6b019c403d3435e2430a96a3ea7a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ab1882baaa2812f11c1edcb20d3cf4b3cd5a18962534ece81858e14a262a205`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebb11abbbc161e1830ce287b236cd5ef0043326bbe03b0433270405712069703`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `543c9928fef59ec9e40587f77d3fcace9b03f115d1722ac479ac4e38dad62614`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51747306a7992325792dac6d1ddca2205a080a31148dcb4441745f3b6ee6d95b`.

The pinned wrapper delegates to the backward byte scan in `filepathlite.Ext`. The scan stops at the first recognized separator encountered from the end and returns the original suffix if it first encounters a dot. A leading dot in the final component is an extension. Slash stops the scan in both profiles, and a backslash stops it in the Windows profile. Lean proves the empty and trailing-separator cases and the trailing-dot case. [Pinned wrapper](https://github.com/golang/go/blob/go1.27.0/src/path/filepath/path.go#L138-L140) · [Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/internal/filepathlite/path.go#L215-L222) · [Lean model](../../../../lean/GoLean/Path/Filepath/Ext.lean)

Pinned Go and Lean passed 524 boundaries and 60,000 samples using seeds 17, 2718, and 65537. The public Go entry point ran on darwin/arm64. The Windows profile was checked by the compiled Lean model and a separate last-byte-index oracle. Native Windows execution is unverified locally. [Differential comparison](../../../../difftest/path/filepath/ext/check.go)

All eleven fixed native and Lean profile fixtures passed. Counting only slash as a separator in the Windows profile failed three. Searching for a dot across directory boundaries in the Unix profile failed three. Other fixtures cover leading dots, the final dot of a multi-dot component, malformed bytes, and NUL. [Reviewer control](../../../../difftest/path/filepath/ext/review/main.go)

```sh
make verify TARGET=path/filepath
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run difftest/path/filepath/ext/review/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
