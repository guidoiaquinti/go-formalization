# Independent review of `math/big.Float.MinPrec`

**Verdict: FAITHFUL**

Reviewed author commit `1c2e687` against pinned Go 1.27.0. Independent one- and two-chunk controls distinguish stored allocation width from exact bits. They exercise a zero low chunk and a low chunk with three trailing zeros. The scoped Lean theorem passed the axiom audit.

Pinned Go and Lean agree on 2,236 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Six independent literal fixtures reject thirteen incorrect observations across the batch. Native review ran on darwin/arm64. The model uses initialized floating-point metadata and normalized finite mantissas.

Run the [reviewer control](../../../../difftest/math/big/float-observers/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/float-observers/review`.
Evidence SHA-256: `749338ed03d2ade070d0911e31d7e2316ba2c1b65f3ba81d1d98706f64aa74cf`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c8767a59b7f12d10433f10d1ba692e7862a03c8dc99d5b209877571ac223e41f`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3969a218b2ba1c9be3f8f26c07bae0148788f31096b84f23980d18d8b7ab0045`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a43cd10aee45a1f34844685030b14d4bb7ff378e7baa8169cd996dca3f570cd6`.

I independently replayed 2,236 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The independent control passed its fixed fixtures. The scoped model, Go check and control match the reviewed files. Previous digest `0b722b892308a6d03fe0ea677d2a6502033f59260df5aeb326c40d41f11c3d36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c23be01006c125a1828be575fd315678570a23d6aff7f9a55697398aed23652`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9f311374db64e2e7a6e2772f35323cc2ac78241998ea67dcd0ea505bdfa9809`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4315c5e65a2f60fa0a9d1bad77cc1f75f2b87b5e1b048e052e99bce3781d835b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8daac42665e7c1c8dd02b1bfce928db3e9e1f4ad88ed85e2fde90e999521dd64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1839bb6a037a1cabaebe3d6d1a317bf64e60a21087d75ea62883ece4c15411c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0aca169c743491f29fdad4cff2e2abf5fddaeb8fdfddeb76290114e61e88cce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c869fab9abc84954f5bb03ebe0aeaa5eb7212f89abcbe57d5c53928a55c9342`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23019f1d41780d6c72023097c56dc8340ff9777c8a510e6fd8d57dde3f602278`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bd26fe94ec7fd5985d2b4cbebeb2bda0685b6c086123458600682bd9a34c187`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8610fa60b64bf4096c68d3aa9969081e89cb8b647998b1b520b5afa3576d2ec2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85827bf28dfb4cf937853e8687ce8c0f279e33ca016d6aa50ec9c55afd6b8fb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b1e0ed17b60846176440076809bf22e82f9e8e0b3499fa0d1b475edb1c12494`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76bbcd201e98b2a5e8110a6c94c5a76050c72152d255b54ff31212fdcb945c6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49526b3e1039b957e4ae2373b93bdee1e5d2b4c8c992071b292fd40bd3cccd53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52a11024eccd12426f00eadefe3b50bdb71be1f9ad556edc1c61f3a798943490`.
