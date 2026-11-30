# Independent review of `math/big.writeMultiple`

**Verdict: FAITHFUL**

Evidence SHA-256: `257e74475c13f0294f78fe225a6cf407f31cf9e2af8afd1e8dbac71001e7916b`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d86fe0b6192a965c83105609f520b368dbc942fff491f1fdcaa3f7c5f51ccabe`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `eae941e6bc3fd9116ef11cc99dd79cc470e1c45ec27861db6b1174573a8f020e`.

I independently replayed 5,120 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed, and the previously recorded native and modeled profile boundaries still apply. Previous digest `9966660e9d4814b64bcc64997cc35cc528f1a1d443b804bfa50741614be40b79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `728f31811a5e46b7e578d5c5b80a8b4c6a9d9a5e2a095ad97a7043ac6080ad34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2d830fc46ce5266eed5bd3fc4f7940294b0cbd75745eaabc7e5b3be659b4666`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36c6741691a67ab9e4814525e12f40324584570cac6c89780275907fed706c16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48b46da425747f221699a9408fd1cd54744de0edad8f9c3c7f0fd79a4d67d1d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `241f217f457bcaabd736e0d8d642311e7ecb9194439610ceec0cef8f7059828d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e12f81d58e96d7389f067d2e888e4d87f12a43334e23e352714d47afb4b2519f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f243ede131bc8d9802bd0dd42faad0b4f47337e7b024d1cc735afb63e07ac64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44106db9e822ddf5b49226852067e9af36d5f6ab0c98a1e3c553b011d769d274`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c216b85e19f259c5e81acce91df920f7f21cd129347fb96cddc3d721afaca30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c882cdb71fb7489ec41590dd18fbc46da743f2a1e19f211fc450b7416dd5990`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c99d5d82d44ec4b71c6b4f5cff665f9cd50ac3d17ba1b094316cf56e484cb18`.

Writes the requested repetitions of the input bytes, or writes nothing for nonpositive counts or empty input. Native controls observe byte, string and generic writer dispatch. I checked precedence of sign, prefix, width and precision, including empty formatting for zero with zero precision. Unsupported verbs precede the nil-receiver branch. Native writer traces check the one-byte ByteWriter path, then StringWriter when available, then Write, and no writes for empty text or nonpositive count.

Pinned Go 1.27.0 and compiled Lean agree on 5,120 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Five independent literal fixtures exercise sign before prefix and zeros, left justification, zero precision, a non-ASCII unsupported verb on nil, and complete native writes using all three dispatch methods. The reviewer checks reject a changed result for each declaration. The claim covers the registered ordinary input and complete writer domain. Writer failures and storage allocation are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/math/big/int-format/review
```

Evidence SHA-256: `Evidence SHA-256: `087f1094a8b6383647465f56e8c88f6efb7e384def7cae823f9cab230fc7fc38``
