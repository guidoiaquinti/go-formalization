# Independent review of `bytes.Buffer.WriteByte`

**Verdict: FAITHFUL**

## Pinned replay

The full `bytes` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Bytes/BufferWriteByte.lean) · [Comparison](../../../difftest/bytes/buffer-write-byte/check.go)

Evidence SHA-256: `985275ef21c9a03eb17012c4c0c3d9bd4613ea09fc825427862c9743761d977d`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9f992ed69137fcdf546efb7046569fd1d97f2e4d1e129a8277ac3d280136e841`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `72c3cab52c17e39269a21783770a425e70cf509d70337feca43ff56a2b1e7792`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c0e50ca340526be48f291ec9b4532d04535a576e8fd89e32094b4531b107abbb`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `71b21733a8664350b05ceea42bbb805648cb910393470a07ee88c30b7b55f9dd`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a2b4015beb11ec754272cbbf9041568b99490495ba0d92223831e76138895422`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bd507292936c8a37e12e57684a78dcfbbd82a9c62c88558b8033f261c0aeb50a`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `9f06c262d4de9d42022e8c3dfb4c3104f029b922e68c194d34fee63c2244fd05`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `d177b6cf062ea83adb90f2018e1a9f9127c6428b15a492a2ab6d53fcc7c0f9cd`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `1b17d5e9afad1f58f573603131f1ed74bc71e7bac05a0e149a54d51b75090e2f`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `9b269fabf843c8c1237c64190c35acafe9ff06fc78c44800fd6112b92dd96046`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `1da68bce7f21a2c2a08aa4a4468d5ce6499f9928f038e39d82356e8de978bde7`.

I compared the evaluated model and check to the current scoped files and independently replayed 17,417 boundary rows and 60,000 samples at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. The registered reviewer control passed with the observations recorded below. Previous digest `1258fd207e4b6e31258b8a9e7b719851b26f69becc8072e3763f14ca50d355a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19c356f16f75340ca45af77a48a622a4757893eb8cb70f589712e4ec5c2b3480`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ad6c13d408f1f35a0105ea7d4c0e2a43211dc79c2f12f0b913c758fc4f652a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55421fcd9f56ba61646d6eddb63e574985514e805d2ead73ed2f4f91ce6b87f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b9688c6f5ec9ed9a2079e97fac0693ae902d0fbba22c014fb16a2feb42b0533`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fce7d4a9703b4a7f473e7c46041322badfb251ca34429bc90a1bb4238dea8b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea5a7ddeacd8487c4de1161464ad76a9b2f840f87130d849b6434229f964d202`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d71d07a8d03504a343c48c20438a0ac162615d01ba7ddd56300337afe57d9af0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b65091743ba510efa7431356aa28e2ca4e4fc4cdcf7e63193965261b072607b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a28e634fdbef3e9bb581ee4b572f82a1d316a6be3d9c0b057517e425afb47ad0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8fd78f48803ba7c1d4188278c1d0c6d2e49851b66102aa1159ed20e7b990a1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2f397a7453b3cb57de619716c45c8ec5ba927b15c7670a57d98cc84e56dec9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2fc35577a41b5f832b18b378962b4ba8319c253cd12c633dbe70672822f01d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c82c391afdcd51c00bb972bc7ad048031221062dca213e746f9365fdeb295528`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9610b06fe300b8e607727676844a690383a3af203142e8a454054dab999ed583`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cf1f5b3bb462426ae1694a12bf31ed713102ddefadfba6495b261ad29739dc1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4efc2338f0c74e4f5b414c8f04b09f3784901f00ce45782688eb7af9b38e4c98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f37f7abfd4cb01ff72891e24d287dbac06fa1902c2629c4b7f5717343246c0a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `484ce62d967efa78bad5f8a9bf4f725727595557434c7e0ab4bc559198d90e16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ecf0c996305dd19888cd3fa203f2bf39e1c43749392d470e42c75c4372de86c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `311e5e3838bac949632c58b27362d3279c2a1f4fa4a2a64983a8129382c07160`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1912fb8ad218606413c5f634e0c68223f55ecb407aad610566caa2d1043a6a6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03326e5326ce2cda0eb66d1902237392243609e63530090c895972b29b551670`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ced5924fa28e2dc68e74848538d892102b46e2f4108062639d503f17075032d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6932c4b1b7443c308da389bcef75cf351ecfad34adcd71b8d0b5ad5ac75ddce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1a99a773da57f20701f7b6ef7936e3e5e9520f6eaadcd5bea814cf4fd0da465`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1caa706841800c12d576355cd4ad14ad191d6530d0dfd8f1bb16e1dae3a0995`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fec25e1d38a77c51e9e8864c5e26988eea0d82db38c8f96d2a5616a03a267938`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4013bcf35ab8d8161a1ff0d545847f95606c0121984d3238470cc15d674d1b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d06526b5d7b23f086f4b00503e3cecf610aceee1a8811e54f848edb140e1701`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d447a76e09b2807eb5be7594c67a825fbfe760a9f9b3edf4a2abadee0d40ed22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c308b55d813e9f6023faa1fd84e77bf909208ebe360fc498b3fb4180c38efe4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3768b91ee47d1a5dd93bc8cfcbad974541a3f6355f6d90239497790245482ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82db6d777363dd6fbda7ac578683e8b1b26f4ae8d7dc19b9b1abbe30c7f632f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76dd09c1b113f8a05dc76e728cacdd4f3ad06aa8d405b0fd73d1d33c03f164b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1100a533fed733b93277fdbce8dc0337d15bf292fc6e8f7a13afa3e478ec49a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c9a88aba2b767b96ef221584e1d0e76e075f260669884085d5191e25197ad45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ddf59da1fa8ed31c6c9740716523b64b4d9e5b8052745f5f1763c18cc4cde09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8795fe5bc302abce4a6c64e2e75a6b302e47504cb1705217ecdcfcb94e9eeb7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8931dd3544d1ed46da41a77d25dbc60dd7815e7a6b820457745f4f9c597f660`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13a3080fd7d182c63b5a60b9516c6391514b29506bd7ae0a15dca8a57d071dd1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `223a98e6946ed69573ababfef96973e09b79f90338e153dad785ba2c2e027b86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7253dddca82afc263e2ad984d9548bf61e202a4e8a18f3ecaebbd26b8ee439c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. The existing capacity helper became public without changes to its definition. Previous digest `c6efd33848bca954088f2e1f7bf88f08bcaa74eeb068bc97e80a8c687b99bd79`.

The pinned Go 1.27.0 method clears the last-read flag before its first reslice attempt. The model preserves that priority, the exhausted-buffer reset after a failed reslice, the inclusive half-capacity compaction threshold, and the different first allocations for nil storage and a nonnil empty slice. The reallocation size request simplifies to the greater of original capacity plus one and twice the capacity after dropping the consumed prefix. The model includes the pinned byte allocation size classes through a 512-byte request and preserves untouched spare bytes when it reuses storage. [Model](../../../lean/GoLean/Bytes/BufferWriteByte.lean)

The direct overlay and Lean matched all 17,417 boundary rows and 60,000 sampled rows from seeds 17, 2718 and 65537. Ten independent fixtures matched both paths and covered the 512-byte request, nil receiver, nil and nonnil empty storage, reslice before reset, and even and odd compaction thresholds. Two public checks held live aliases through compaction and reallocation and checked that WriteByte invalidated the previous read. The strict half-capacity threshold, always-compact policy and conflated empty-slice cases each failed a fixture. Allocation failure, requests above 512 bytes and invalid state geometry remain outside scope. [Comparison](../../../difftest/bytes/buffer-write-byte/check.go) · [Reviewer control](../../../difftest/bytes/buffer-write-byte/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
