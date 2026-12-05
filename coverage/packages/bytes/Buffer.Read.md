# Independent review of `bytes.Buffer.Read`

**Verdict: FAITHFUL**

## Pinned replay

The full `bytes` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Bytes/BufferRead.lean) · [Comparison](../../../difftest/bytes/buffer-read/check.go)

Evidence SHA-256: `64aec147a962efa59c05f1de3764a10a096d94c54134986f73eb02c9c06f92da`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c8b4cda948317ca0bf554a0def6f0c8e6be602d9add6c45c2c804d7fa617cd2e`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c58969f389c4015420f8ef1e5ec0ef431aac00d005b9f5fd29c69ca24737662e`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3197a08378974e352d24a8376765260035c63a27257dcbe5e3249214527ad9fd`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c7dc63b2681b190e9d95e736c64e9bdbb973f9c454984b7f8db9e378af01c604`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `de8a27d7f3d3dc9f68830a37ae79c628a8c9b4d762b3a8889732bd3b6a6812ff`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `87ac3e8a81613d1e299ffe13f8b2a5bf4422a32324a5a8c467b938cf7a7b3db4`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `4d9f6e212acc74e37e94df6176503a90660b3064b32e1b85a595ae09b8c1495d`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `b2981571267629fc1358571a20ef1053a9ce72fd4ce67ed35c77654a19d24b32`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `0be6d9efc6eb1454d31056445720f910bd1c401c1e9ed64696a18c74b40ca295`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `31c945373a804484fcc251cef817a8e946dad78a5b2323fb389fb4dbdbb7030e`.

I independently replayed 16,834 fixed rows and 60,000 samples at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64. The registered control passed. The reviewed model, driver and control match the integrated scoped files. The fixture observations and mutation results below still apply. Previous digest `b0d7102b6ae9e1bd8f3ba3e7ced8aa82dac6902fb8b3d04754e4acc8b2dc7725`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `daf3783f17d44e34b28c0e0e0d18225d9fa419524c982940c0c03a3dc2e189d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68c7164d021dc315fefffeeba97c06a356ee61d6c0c3cdd0cc5cf99ad29f34a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce1cce63bc755be653313ccf4627653aff24f075d4094b079688fcf8e369e65a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83b836f31b2298ec20aa2e40c19c69437d26ee6142306d03d8cd7a5fb17c7c8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `736fc9b6d56b9da14e9a4ce53fd77b5dc1ba4f0f36b007e45392824fda107a89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52bf0152a2dbf91bd2208425756c4b1703e4533556d157f05b682711e18cfa64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88b0f54baa91ef318a6cf17eb53fa340be37e2fe62603673fa2fe407717ae414`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8cce91fcbb59bf9a75486eb051a8914abab1fe3da0d929eca78aa5037988a8c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b108661905075d6248841461a02a24e4e89a29580bc8f243daa3a2672f3eb92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cef8730aa808f27b6ae2e2524a30def11232dea06d7c1030a44afa515b9ae9c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `961d2b760123cd207d9d5bd5c61d8a58aee4cff0dc1973da686158715724df1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb37003d96c104fc0d62ea2fc606d5825bfd26683a84a240512c1c9da97c07da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b844bd27aa39a019a691f893d53b4be9f6f0643e667dfa396a0927a0af9e183`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `668c062aeae2b9ad678cf5c799c9d55efe414c20a0000c3fd35a77147294d029`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f53955557782d86190b6bdf85c24cd850b2bc69e2ed2dc3bd4b7cfdddc13f3b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d17b3808a6dd6c766267f2b19c34411bad2c70f274780aca3d48ade0cabb2381`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0aad3b305b0c2eae9450f6dd5ab9e82c5a9a93a013eefa6bdc3fb308aae4e27e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90efc1e31e2c60d096aba3304f8551a1ac67d721a172bb39744b779fe0f62923`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e4063712fe88cd8a62c43652c0bc31754724b93b1927397b5c8e8a916e6b8f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b43a1a775a7128bef3fee025f5e77784a94b26361bcda2a5ff98616751604ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a38f3908abb2b5c2e52fc65c9c70a732f28a7bc6a7e8d39ebffc25999e7c80b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6577733673b879545f1b1d422f426098667cc5e30d809adbf9ff758e0b728cae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `726df23937da72884a20e59b9ad0a0b0b358953550b25a5e6f97f643c008d24d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f40d019314c4a504e72180b48c90bb92e233ad5e67956193607d8fd18f799855`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2a96570c46b3436793ad8346905998e19e32b70c105c3dcaa1a6c77a4ab53b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a5e1a38e486d694d0ecb65eaee2a336ef123d62e91d1b3054a60c2681f56c3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e53a598c1244c3153475613e7cf3774ef83d53ff5b84dc805df81b86ab9e0de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5746286e0759114c5ea88718683b35f6533db6615a0a3996f658c8ff89fc352b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82364bad6930277244937784054ea76ed4628d5c1562f794dee3a06ac00a04fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `168521edac55b8c4100684c8b4af418cab47693c23b26bd8b410af57ef46f24c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55911c3f148d883005366e3bef4c8980030c83bb04d859e5a32bc38f8aa8a26d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `069bdf753beb939fee1b403e7295237d78b86022654f20c349d127885f8c1988`.

The Go 1.27.0 method invalidates the previous read before inspecting storage. An already exhausted buffer resets even for a zero-length destination and returns io.EOF only when that destination is nonempty. A nonexhausted buffer copies the unread prefix, advances by exactly the count, and reports no EOF on a short final copy. Only a positive copy installs the ordinary read flag. The model matches these transitions and preserves the destination suffix for a disjoint output slice. [Model](../../../lean/GoLean/Bytes/BufferRead.lean)

Pinned-Go overlay and Lean matched all 16,834 boundaries and 60,000 samples using seeds 17, 2718 and 65537. Nine independent fixtures and the public sequence of a short final read, a zero-length read, and a subsequent EOF agreed. The fixtures distinguish skipping the drained reset, preserving a flag across an empty read and returning EOF with a short copy. Overlapping destination storage remains outside this evidence. [Comparison](../../../difftest/bytes/buffer-read/check.go) · [Reviewer control](../../../difftest/bytes/buffer-read/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
