# Independent review of `cmd/compile/internal/types.Type.FieldName`

**Verdict: FAITHFUL**

Evidence SHA-256: `ac559710746aa5fa71e0e4b2f08339724577941b7095fd3e0ee32ead5a5f031b`

The current Go 1.27.0 darwin/arm64 replay passed 66,144 Go and Lean rows using seeds 17, 2718 and 65537. Two independent fixed Go and Lean controls passed with mutation counts [2, 2, 1, 1, 2, 2, 2, 2, 1, 2, 2, 2]. The direct comparison checks copied metadata and flags, the sum of width and offset, and distinct field and type pointers across the registered receiver shapes.

Previous fingerprint `612003d5540f9ff34561f6d3ec59ba85393912634e63f4061aa2e6a9ab2fc14c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7360bc94829c6c8c8bf833e61b98834bdfd87c781f34cd44a482bdc58ce6d5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df598016b8cbedd092aa6b882bcc7566f12b8f3d5073c6d74a42d432272fc10b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2945e63c5820bea420b481d2e2f61e074831d107d7897dc35999a5045dc74f7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8387f177091cf274db97900715a7b273a541665af07cec4be0fd00095a18b92c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b39b8bde8efbb8cff7767be5d04afc13f1d860df7ff11c51d7acaeca00fe2a2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b1120f74f1f47321fd1916f2a7ace83ade6890608908ac03e36a51b64bc5a3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49e6e218ee62a4053b5bf7c1c406f6240c415fad0d60053ac2875addf93f22ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4eb74dc9acd06892be2d410b00c8bf4251a6b7d1a8ad773669919b03aaa73863`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b17b38211ef96064acd849963e44c0ee7aed6c053cf92cf7d5fd62d7418283c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbba031960b413826194afb74514944c1af5653794f1e58238187beda52733c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62093b338158fb4ef9f70e8b29e68ab50f4af480e3a5fb799226808434bb675b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d30d7c23176c8be89752747cb023fadaa6e11934ae7a06346eb91210e1c5dd50`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa0a938b8ef87e637ae92ba034ea7c355511b8e37604d0ccd41aae58d3892ed3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2ad3271f2b0faa328a2ba5a321547ec184b52e315c2da30ccb8431f8973e37e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8b3970acfd389b916c27123551361746a92a6d71d0a553c559fa9af8dab5d88`.

Returns the stored symbol spelling of the selected named struct field. I checked field metadata and pointer preservation, the shallow fresh copy, field end from the stored width, and the two flags independently of other bits. Native checks exact retained slice backing and capacity for nonempty fields, nil for an empty list, and aggregate indexing by type, field, name and offset.

Pinned Go 1.27.0 and compiled Lean agree on 6,144 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Two independent literal fixtures exercise different field and type tokens, true and false flag writes, nonzero spare capacity, and empty structure and result lists. The reviewer checks reject a changed result for each declaration. The claim covers ordinary resolved metadata. Layout calculation and invalid accesses are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/types/field-metadata/review
```

Evidence SHA-256: `Evidence SHA-256: `d51cfbb131f7177fb8a61c3c997c42a33e42635d37673e312ed22d61ca63e72a``
