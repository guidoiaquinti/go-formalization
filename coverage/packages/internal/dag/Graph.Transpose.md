# Independent review of `internal/dag.Graph.Transpose`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=internal/dag` passed 15 differential comparisons and the shared reviewer control on Go 1.27.0, darwin/arm64. The source reverses every stored key and writes true into the destination row. A temporary copy of pinned Go preserving original Boolean values failed the false-edge control.

Evidence SHA-256: `164d827177b9583f1e0e651b3dd625347f786400d545a66686b72844c3900120`

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. All 15 comparisons and the shared control passed. This includes 23,402 exact-cover cases under the recorded topological insertion assumption. The unrestricted reduction gap remains tracked.

Previous evidence digest `0dd65f4d78339268dcd949acd72c94a39a8a4092a4fb820557402410d91d5b73`.


## Current independent review

The model creates one row for each node, and the membership theorem fixes each reversed key and sets its value to true. The control starts with a false edge and distinguishes preserving its old value from writing true to the reversed key.

Go 1.27.0 on darwin/arm64 agreed with the compiled Lean evidence on 85 exhaustive small matrices and 60,000 sampled matrices. The sampled cases used seeds 17, 2718, and 65537. The native comparison (`go run ./difftest/internal/dag/graph-transpose`) and the independent control (`go run ./difftest/internal/dag/review`) both passed. [Model](../../../../lean/GoLean/Internal/Dag/Transpose.lean) · [Comparison](../../../../difftest/internal/dag/graph-transpose/check.go) · [Reviewer control](../../../../difftest/internal/dag/review/main.go)


## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed for this declaration. The control checked the empty rows and the reversal of a false-valued key into a true edge.

[Model](../../../../lean/GoLean/Internal/Dag/Transpose.lean) · [Comparison](../../../../difftest/internal/dag/graph-transpose/check.go)

Previous evidence digest `0ae61aecc4888f689c3dc85819fb6f90dbbce78bc14d4e4fd80e0376463f170b`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 15 differential checks and one shared control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `afb2f93013822c1da6766866d5c8d7cc77b74cbc258a6b58d83a661f2ab23cf0`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 15 differential checks and one shared control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `cdd234e75e2bb23cd644598d483876515f858b831a18bbc1d8f4fd66762e9353`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 15 differential checks and one shared control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `448d17207199b1375b519aab5f708b1b4a5bc6dfa491c0080225259a93623886`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 15 differential checks and the shared control with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `1ad1acb7e37b6846d8ace0fa5e927ebf6c48d9ce9f1fe91c17518c49b31d87cf`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 15 differentials and the shared reviewer control.

The preceding evidence digest was `8fa68f3dc81c8e655ab9d725a73e34012b5d0048d31ea5b9a4a976825f2575e7`.

## Independent review, 2026-11-28

Go allocates a new empty row for each node and writes true for every reversed key. Lean groups writes by destination and proves both the allocated row keys and the entry relation. The control catches preserving an old false value as the new value.

The normalized `internal/dag` comparison and reviewer controls passed on Go 1.27.0, darwin/arm64. This comparison covered 85 exhaustive small ternary matrices and 60,000 samples. Samples used seeds 17, 2718 and 65537. The shared evidence changes add archive/zip and index/suffixarray declarations and extend net/url alias evidence. The internal/dag proof, model, driver and control sources are unchanged.

The preceding evidence digest was `0aa2539c0a9efe72106c765a28c53b0cdaa7221e542a6ff2d766f93b7e64f70a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7761c6ce99a97748717b826929c26d91b43d8266d7318d09980756fbe4280de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cfb21584171fef1cdb9f0c9248f9a4170f3c4a792efc8aa5e74595f0eeed7b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10ed33300db5d512b92b73d4a082b0a2988295bc402c43df0c5a04692c7891ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c7326a365c72a2160519553c08137e29197075fa8523ab511f46b0596eb2699`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb35908fd591f11caf67cda16a5ea16c18b2cc4b3ff2d01e3c176e3ff745b21d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6684fb3c8e03d1b88eb5d8c1e08843f92a2a5292b68e9db14a40a64e8b1663fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97c9e0ce829696d197d335d61847598f0236c727f18728662e23bdc627649a81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e46d0f891c23dfa44441fc9001e8da48fcd0815c3977db61874e1f1e85432e1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b77078604079bec69a33f5dd5091d3dab29e762ffae37ce48b6c965de4043f3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae970c9d5c15ad983990e865deb187fbe52f5042c96354b7e77f180c015917cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f7a989c7f3546202876889d3d37e0e8361515d5b33265d73bc4d4d2ceddbde6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20739fdd0d0d2ff71ef71975e4c5531637d05f32b56ff1b221af2523e8433ab1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e3a090fa8ecb3dbe420d62b4cca58257c9dbdd2bd1faa21fe5a67a32c146f51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfd48f7e57d8982d8e8b72135dcb0b45c87139b6597f4a160b8fe493c8e93fcc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d519c90dd2699aa124fde8815871d1ed4a7708e788ae4b065792d711d8dea399`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45f82a069a680c4f2b534eedf281a722afacc6bc14194dd45e739dd5f1fda703`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebd36f7c65db1fd27b2b1e44da7470bcbb166b4e691508e8923c99f2b0f51643`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b5df3e4bb4d4391eeb53c29229eabc25351e718dd3c785026e3eb172cc39dfd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `adc555e411564795ac827014c112d61a4501b0d375e2b3f6af88fcd976243c74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2bff802757c6be9f4a121c415f7c23559067850b86c22f8689af7095d769614`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5778bd3c9ab96a5a7dd8c756d8e344658e27573a31d5fb455f5c4620f4db57bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa54c7fad733c18c0f34b2861cc5a8beac5e351e226eff6847ab6d381704c5dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f72b1696d4bd754ccd06566180f9b6c5b0319a1360ffef081ca759b10e43b133`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6331b78c743be88970230ca0f3d627b969513e50b1fba7ac3173181b5bd34820`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30666132e9413b9f21c39607027d5a60d3133256c1dc0b5f24f53db3b6427e97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bdfcbdf37272676ebade48d1d63dd5ea3f1ba3f956b0a464736c068a9679e52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de76ff47707e40be5f50e476db1b441c91514f3476541c266f52cf6f54f91938`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `010135432b4b1856c7f9cd187f6c5bfcee53984ce4af6a444f07f853533a5c0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa615dcf78420d37cb436834a1ed306b7c147647ad8031a711ba26ee1fdac4a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dec452f73b9b5ea036acc92e7a90c836bbcf4b304c0d5b864aa9bc3ec520bffa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35770e56f676bc2c01e0e426909f7d929af56c0ea743ed54f741dfef25f10a67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `768898cc83ed8e2f8b7650f08cc2128016a4af86ffdd68ae1d92625f0b9478af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78e214ba20345001d2c1d133c7f39b91cb8f84da5efbd93c48b88bf39536225b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60010e8949dfc0d1448bab53510609e6499bea434bbb325991904263614934d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee713311687cee7c43a8b0d624f499eec6978d4dbf66bbf579b8ce57a3ddcc41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ae82c661a2cac81ec0d229904a5dc053868e5f18d2658d3c96df9f285f7d1f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5d87156dac662b816e4d8abead035c6f733c7811db0f691c4ad752256616121`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3ddd86582f20c08bf5315b3d8b79c64a1bf9d73cc20fbeafeae957f614f6994`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7143ceaeb5b612387dac12eccb92a413e2515afe1dd89869f2c8f4458910262`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `491a530b5bc55a9e981743f164763d25df750c7e97dbd0608f7049fd28d88e66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd10a9a713491bd5ba81c8bbd13ca43968f084045637c00bf979ddc752563bf6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ad543585a08ce6fb33330f24b233e644f98bca9b38ee6001d0d69515ee1dfa6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9236080bd70cfcb1b1c8441b112711f780710983d566a0428f6c7e319b9931b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `740322a9213c900fdccb3d39d5eb0369b940796db76752e0bee5c5700e350b2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a124f9034cd73cfc6fd03c48b4a6d37b8e98d3f75904a928d08e395f81ac7c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27522fb596d8f5e6686c300cc766480c766d9b40eded831cefbe6fd4c719ff78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22a0bda993cc5b32da7d9099a3fe9f63c006231ca102e01e2b879de0f9c24d4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33c4243758dbf8e1d964af5bc23fd6c1542e7b09e7ba10273480e131c93f39ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b7b690eba60ca568fc96d635eb93f7691d650f1af6e610752d02de60530b2df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4230a93f5d20c1e018ab80ddc10af3242a9cfaa7d4e577860139d5b39e89af04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06a2c96daf8b1bf04d249655e3a67a056dab39f0c85b9c93a25abaa0d473db95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ab57a9fd0b65dc54c1cd6093526524df840248da39727957ab15f99530d9ff9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53dcbce2cd8c0a0a5c97af1734c01d4d006a94d967db7c438a14612e0d5e6a8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f58622316814c4625e8d5cef945b471762c9bfc97510746e5eacd9343ee29c0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da6d68d6fa45e14f4d0e1e407cae935774fbdd0c9fdc1accd2d31da2d5606042`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e9302743e9b4674bfb20f4e598bd1a8947e13b05373ef9894cb5e7230e2a0bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8798b381c8a9371ec4fd7c44a3a6c660be692df738d8b8b0232ac67a5096bd38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dab98116191ac6b13ffa5051bbfee2fd7dea13d0781413bdf4f1942f5315083f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5006ec8641952a943d6d9f1e8a75211c1113a580c3e2e98f34b613adf5e45f9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `478b8f9c584f95ca7be495c78003faa61e2ef08913792570477e450dcd44dda7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ba8f00586c9611860a715fa5a9ff279fa855ebe919696dbe60fe6d6f775bb51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c669cb7efa0dbf4a0fb8a56f972d4db1bfb82e856e7daa96d2899f6200109a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `697cf6b36235be88c7e43f550605ba1f6a1f0db0a05e407826509e5318a181ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d12a4e1fef2df21144ab282af0c8ce719e8540e7a7e78b5dad862c88a61e28b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d72a6c9cc18caaba34d2074797d72758080e010e1cd8819a361af410017af141`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `edc944a02980ca12daeedbc4f1b5918f674927925c80a0efe8d119b824acfa20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94ee616de1f3ee0ffd928ae8d57cc6166ebaaaef837496bf0f7526ac5f1f381d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d16e7bec3667e39b7fc072f36eb62b28ec4f4d4fa77e3bd41dcd3055a0c00fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `941c10f42aa8396271f952106c45d4ba5491ef742fd35827732bcd380ec4acec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0dcabf27100af882a10a118f9e567f528829610485da16e5127dc21f24cbfe2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ff76907c53f303a8f9750d3662286eec6d505df7a9e3b6434ecbf48ede98967`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51d13cd1a3866c7a0163ccabc5c29ca1a976145df445cb28be9154c8d0c4ad36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f8c789481845470e64b5db0888a710a647684ae9fbf6e340f48cd0565d9704f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7c4d34ea64f5fe7a914df4e768f6c0ac2f9f72c1ec79b8c52c562ab9034399d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71c15a89c5ce7ad935d2691108158e264ea8e836fda9e64ebf0b6ef62490e84d`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5d12067424390f54099f12a17e476b9e56c173709911541d7e9103934b9eff89`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4beb84ce59d685b13d57e941f3839adda0fb1aac29d1c2b53fbf7d0cbeb5199b`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9231987456634effd00772a742db5e97ec2b9c9ea9ae15cce5345b4d342fb305`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7669f20ce5568789cd76748c3b173afbd0692f96d134f3086d41e12a0e92a11f`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7f998b3c647b44f28b31e8839ac12fb7403b033cf34302f0b2df24ec73b3f1b0`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `613f08604bbd6f621eae173d50de53b3def7368f81595ca73aa81cda96e15f6e`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ca39ec28b4c9bf05db813694d3deff25893893e17440ee55f5c07e79e125822b`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ac47979a0afee4e4ca4305d8f44468a2d05b4f712fef0496b4cee2020c8a6fac`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5acc960fc3e75a6348dd262a77198f872dfb6f580ded20aff55a9ee40cd40475`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `77a9e3057c0da2ad968bbe42b7a14dc300bd77dc0f49af45ba7cfa7197ea4dfb`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `28d0ecb7889ac52c15834bcb15216011a48d2b9d2642aaa9689d437a6dc1f22d`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `01312ae95623b5b31712c5e618b4066e44dd474d8a6f4b3cae13fe5d620d73ec`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fdc784be2f87bd2d6122fd75272dc03e9c22411c1b9695843e2ef4e0bbf7e7e5`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6cf6495631e5617f0dc2fe53758252f5bb9cca895777525d42efa881b87a3334`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a24b2a0a47239f2adf6096596d2488a8a61809bbb577fc183a1bd9c05d395106`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `54565615f305b645f92289219bd487e5eb4a0a2c2dd09dd14255bbfc247c9ecd`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `23614c2ca8b88b9c3f75139de3783e0d1c15e782fcd8f092d2b4b61b3220333f`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `815125b9d88bfffde5a230c9b78ddbff45c48c9d9a57f17c227f8c29a0c4808f`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9fb752db9267c34c127f1a02e2d51e4f587a6b21b7d76f8d698ec6521513d3fc`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cd57d0693d80af77d852774d4f34ff5682a5778dc215fa1167c271e3a8dff9a2`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c398210daad4f31e827bd6326871188e5fd35297683bde541ae335ca255ebccf`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2d301fc95112fa5e1ba3711919da9abf6a70a9837eba87cff55102c9efb13465`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `55d007555fb11bc5e969d18652ee33f45c1db20403eead8298b14b58098bce05`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `07bd9a85ff75a4cb5894d40176b2bf7c228a7a7bdf4d2511ecb97e6259d325f9`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `12765d8ad05a6b5ddf8f632920de6d6e3e8c196c415f88f5754b7dde102bf633`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c146da58163004f5c801fe1a1e7ecd1d5d3216bcd42387fed6ac8961ff82bebc`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0c1fa30879bace04d62a5b4258c021ad9c411d53940c2c5a1d6fd38e7fc28e44`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fb2bbc8f995ad8cf6bdf5b8019b68cec50036d192aa5f7dae8a0e42c4f2b4745`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a76169ebaa6b670f2d0713f3215e298653f700429ab85ae0e6084971b03156c8`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3d4094172bdabe172e1d8fde387314863f33ef2428beb852ea98fadcaed6c505`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4df1de2e5b7cdc38673dcdffbb35650d0b0f88d6c9c447f64718d1dd721cffe0`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3515d47a44781353e4124856b0f1b49e40bad997fb49bbb0c56c177ec03e4433`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `035099282642b74cef6384f09a5cf569a02c1e10657cf16d19e05814e5742a29`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `698b36164ed6bf569fe50c35da0369bbdcaabd3cae01deabf7ae7ed09da60fd1`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `0a6418d9463fcbacbf678495d09912d0e0bbca4e583f85ea884539d35579a336`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `191203f6c8e033a723f0a5c99e7af58e137b5ff4b1d6a727ac356ebf4edeaa36`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `523b4512ad162f28a1ada43f5c17acfc66a6d168c4251486fc91288ae6e3d028`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `07badf8d643b236f8be52fba099e510f9332a1baad5ed2c7fd0a7e73a15c1d67`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `48e106883ff61003b2f26a040ac3bbc98c5e3cef1a97c9a2cbd1e06c7b135376`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a2bcc2f6e1d14b0e977910bae8058d68e15003e05ee30bd32978194e82d67e5c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e99b478cebc257da202a0176e4303e063d657b9f3bdf9e4411d5f062fda8c4fa`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `7f3682bcf9f74bee9a04479bc0de658107418b1bafb7d6bdc1187b6d6b251989`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b10d93c1d93b9587c21bc219b9b2cccaeab2a23a196a8ea7a74233f25596218a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `8820751ad54abe1eff446a89f5fa3ba2967cb7030ddc9d223ab14c2ca6a4de13`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f2508d71fbeddaaa235a0c048af35a6ca35951dd98542232b58a709c583bbf2f`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d3513fac3a5d20db59b292d061bf0f246274e2c26c82acb02585941fd1d43e1e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f00ef402a5cbd356d7427973145adfc642148ac334dad727897533c41d4ed297`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `580e29c3978509f71d7102be8b584e5d6dd1df85ce11a6c466529ddf6ab5b53a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `66b42dfccf8e5c751629887ca07a8410716a58f04b814aef404edbfada4f60f0`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b7cbcde226515c0d28ad8ee6770c6a2228d07fdb44c6510ba1dfd9ddde55bb14`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `eb89ca43142e4c9e16f55739d10494cebfd81ef8e4b95564e867ebf899fa3aee`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a18eb0e87e0d1ebda220ab61e9ff8d42d6a28c6e81b1ab235c7327b38b44f685`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `7fa627ba94321df2b2895b06b661aef6a37b1536db4a73db732e37841252b2d1`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `aa34fd7340e19afd5b039ba5c143a79cdab9b8ff2c148bc4c7f107e788344128`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `3dfb130dd7742ea203c085076c75f8a9c15a68499397dc3636042e785f7e1395`.

The independent reviewer confirmed unchanged reviewed evidence and passing integrated comparisons and controls before computing this digest. The preceding digest was `4874a13139f1adf4ba9ebd66f420bcf5a1fea8654c9b87ae26bbe591b15987a4`.

The independent reviewer checked the added multi-fixture overlay support and confirmed the integrated replay before computing this digest. The preceding digest was `c9527c50a5d97e369138efb3553076a5ebed2cc948e637cfce78fc63da2985d2`.

The independent reviewer confirmed matching evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `cdb1513b8f96bc6eb6c56c1329fb69c7be238fef82f2db33280d6c11c6b66fe7`.

On 2026-11-26, a Codex reviewer who did not author the model checked the source correspondence and differential oracle. The model constructs a fresh row for each node and marks a reversed edge for every old key. The theorem fixes row presence and membership under the recorded graph assumptions. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/internal/dag/alg.go#L7-L21)

Pinned Go and Lean agreed on 85 boundary cases and 60,000 sampled cases on Go 1.27.0, darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. A false-valued old a to b entry becomes a true b to a entry. A mutant that copies the old Boolean value fails. [Reviewer program](../../../../difftest/internal/dag/review/main.go) · [Mutation fixtures](../../../../difftest/internal/dag/review/testdata/review_test.go)

```sh
make verify TARGET=internal/dag
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/internal/dag/review
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `050f2bfad66464c31256075ca92e8a6b67710a3240d3287073b16dbe1c9d0a61`.
