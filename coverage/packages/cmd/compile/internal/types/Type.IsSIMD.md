# Independent review of `cmd/compile/internal/types.Type.IsSIMD`

**Verdict: FAITHFUL**

Evidence SHA-256: `384cf672fc922e999b8999da9170efd76c6c951caa1e40822f15b0a862052a18`

The current Go 1.27.0 darwin/arm64 replay passed 16,576 exhaustive finite Go and Lean rows. Twenty fixed controls passed with mutation counts [3, 1, 1, 3, 1, 1, 1, 2]. The memory predicate distinguishes direct singleton identity and the designated tuple or results position, and the other predicates use their stored identity, flag or kind.

Previous fingerprint `7026e689f55a0d0f3d8df5fd1176c70b186ed216b68e04208b396604ee9f88bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `394b55ffa7d0ed7e2c564429cf5792d9d752101bef719c99ef763fadc009cfb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad8ddb987ec69df226608c448b9e5e803f6035826c2a43726931b6a0d4ab1922`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34e7d224838201139a6f04a0a16c5d43ee515b4fd0404919f8a2e71a85d3f1c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f42b5bcff334345548d57b88e48a2ced800af5a3a5579d2f9b7d4883f3096bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c90b0ea462de4c134af6ee9b9d5ad076d9ac75f11047760fa9973bedc53dc65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d5a175d9560a67f6d034bfdbc53647746aed227e2c2362c91a1b656180cf250`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33674813dd842462891a4c01b8ae6d4412a23b5a4a3c139362f443d8e0573887`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bdbe9fac5de2df46181137fe820a5a47085d0204c0575deeae61e57b0d161d88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `edb312785bda09dfd5fbb996f8f3ee18922bdb6f2d6a51aff4ca682c30d657f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76e38f39824c06127fe3ec01c41cea430ce17831e1895945c1cab8e2caa85d06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31fbe13b813bde2cd659656b63f1a1e5e66359df4e5dad8f97958341d0bc0b88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50b92089a28cd078bc2ccf6361a6918bda57d277bf5a53d6e9f251bb30c59309`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95f38e471419426bb6cc0403203749e6317f485176a12ec18ee7de272c312a32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0ff36aa1bbfbbd900e1bca901507d978a886f14759394cd21c3dd09beb9ee96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2106e42858b70cb871bcfbd5deea22da38e57743a8ec136dc3eec3612b08bd57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6772a20cfaf2a290e9a0e64f8c2b769868889e0bb34917d8095a7d299d062ae2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c31f3e22ed0acb86284eba3a827363218347268e4d0dd7d8a9cee9097cf5eec5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ff92f8184b74dac889648f142fd7734a19c45ba4dd8715fab7207e426bea818`.

Returns the stored SIMD marker bit. I checked the distinction between singleton identity, stored kind and explicit SIMD metadata in the pinned methods. A tuple uses only its second element for IsMemory, and the result list uses only its last element. IsUntyped alone accepts nil in this fixture matrix.

Pinned Go 1.27.0, the independent category oracle and compiled Lean agree on all 16,576 rows of the declared finite fixture matrix on darwin/arm64. Twenty independent literal fixtures exercise same-spelling singleton stand-ins, empty results, first versus last result memory, pointer-shaped functions, and typed versus untyped strings. The reviewer checks reject a changed result for each declaration. The claims cover metadata observations on the declared specimen categories. Compiler lowering and generated code are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/types/properties/review
```

Evidence SHA-256: `Evidence SHA-256: `d0e2f6160c0a32f0b0e344db637744251b3c141decfbd8bd62782481865a2bcf``
