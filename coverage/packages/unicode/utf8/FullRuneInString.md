# Independent review of `unicode/utf8.FullRuneInString`

**Verdict: FAITHFUL**

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. All 19 comparisons and 17 controls passed. RuneStart exhausted all byte inputs. The word check compares both Lean widths and executes the eight-byte Go path on this host.

Evidence SHA-256: `6ffbc5c132d49f80ca9254c3c06cf2910a482066a9ad29242722cecaf3788d8a`


## Current independent replay

Go 1.27.0 on darwin/arm64 agreed on 66,296 boundary inputs and 60,000 samples, using 20,000 samples each from seeds 17, 2718, and 65537. Go checks the raw string bytes with the same lead-width and continuation rules as the slice implementation. The model lifts the false-result biconditional to raw bytes. All 17 controls passed. Length-only checking and accepting any range-decoded rune each failed six fixtures. Generic continuation ranges failed four fixtures, and ignoring the third byte failed two.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/unicode/utf8/full-rune-in-string
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./coverage/packages/unicode/utf8/controls/FullRuneInString
```

[Comparison](../../../../difftest/unicode/utf8/full-rune-in-string/check.go) · [Reviewer control](controls/FullRuneInString/main.go)

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed for this declaration. The control rejected its altered behavior. The registered model and evidence continue to support the scoped claim.

[Model](../../../../lean/GoLean/Unicode/Utf8/FullRuneInString.lean) · [Comparison](../../../../difftest/unicode/utf8/full-rune-in-string/check.go)

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `dd7cbd8a462b9c1ea540c366ccb3c8241e565b473fbcf64fbcbe35d06418bfde`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `1fb3b1b99a935a0cefbec388325223c39743d41a651b4e70607961dc45c4895c`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `c291335fd6fe650f97454f5d9b35c92294509887a734c4208491a0395b17eaf2`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 19 differential drivers covering 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `bb47dfe9dbe1f7685e1d0ad5918224d713fc90d48494e2054ef0b0640839169f`.

## Independent review, 2026-11-28

The Go string branch uses raw bytes and the same lead table and early invalid-continuation decisions. Lean proves the empty result and the incomplete-prefix criterion. The controls reject both length-only and treating any range-decoded rune as full (6 of 17 each), generic continuation bounds (4 of 17), and ignoring the third byte (2 of 17).

The normalized replay on Go 1.27.0, darwin/arm64 passed 19 differentials covering 20 entries and 17 reviewer controls. The comparison exercised 66,296 boundary cases and 60,000 sampled cases with seeds 17, 2718 and 65537.

The preceding evidence digest was `c6397334e396df614e73cca54f2bb242617ff5ef3f271e115aebbf7db49c8316`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa9b1a5ab1380e50bb3483bed7dec96945d151f0bf3966d02b854f2c51295b85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8796c06b73b64c339edeed39ae451d5c9996710a27a84b2c65955fc7a942eac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f618ee061de847e1bb86a830810ee8d3a086cbe41ce26712971f0d8421ad99f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c1de9ef3e86217fbec02793c97929dd454ff105be094d90005a0af30f8b1fb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7aa917b86941d920ed43e130ea68615f0cc2a5ced05ce1d172a7aa859514cdc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95740a8d4053719c805ece4151cdcda33b8b32671a70cea1483ab971ade0df96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `831969e694a9a9044b05eb08e15f973c5b42e7d269c69d8cf5f866a7f6f5d2e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2d9b31f95c35a54a1e05516c7093d2d81666ecffbf781838d348c8d6b0ccede`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5526834bbc5b04cdada8d6eb925520684e365a506858202126c8ba3d51b8b63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bec8698eccf13788e2958887d3897d587b51d6062d39ca50b2c277840a8869cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ad28e56de084ddcf69596c8e86589f3ef34c987f6ae96c21b58d673484f179a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `693349f194a3a7aeeaff6976aab0513e8ab340282fe45e64fcdbd9b2f2db5773`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7aff25493a9749c252e2a35ae24d15e58b34008aa6752c2ed020609429c6b28f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `849eedfad844daf9b624b91a0e3d0b49cf4b3f2d0c65f2119515f17bd44a1565`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `683a3852948cb03a28c035d25154d3021b6e4450f1e5aa37123e27fa9184eb81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef911c6cc0280c4ecb2ab00bee85b03fe588575713964f92a358d42f1707a151`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `600774abc4b3d1759451a0af46937c1e0a887b81da5f2dabd9aeb6c1200cc8cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fe38823bc0e85733b3ba87bea7dd389cedc9a5ce21401fce2cff74db7043cd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16691024a90213fc6e0022383f94c868e94b49e9b013b0f78ef91cc5358dc6a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `feee760e52b971a656fde15b4aaf656841000f43dd794d494ac848ddcc12a6fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccaa51da9fa24d5164e002b24a3cf2dcd886485c99697643ba7a4fe21a3dbdeb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c22835d0c2281d663e021e5e98306a3b09df3744cb0523758d98c30712fabd31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7d2740ac93cbbfd4ee8c74e7156beeaf1b8cb52514fc10d6976450840b4c414`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d59c7e5ba908ea090624b9a66619c5a3970f8fd374a286311765ba94f8b7c27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40fb15dcb8ba008e313418b23841db97cd07c01181678c66c3b621c8129215ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ab405acbf170802b12c4315d1db6b86fc728d56182a7d503c8a68cc535c6038`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `288de77dd6c52f152158b65ef672866bd8e7cd00e69ca3d4dd34e4b70706d714`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a91d75b25d71fe03a9a48a2b33c2d25bab5d7716e168411cf9d1b75170cbdec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfb533f549575f23efa111c10bfe02534a3a05ad98ad0e4b352cdcfad8052052`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09fc2599cde172614211a01998cf4ac9210b9d7a3ed037f7c03517accc84d947`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d8f7b643fae7bc2fc14fe82e59c38040133e899e94eb802a04d9e5a2939ae41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3f2c3d325335871c8c6ea15db2749f5eff6a0e50bc8674ae726cfbf580fbf10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b0c461568f30af97df7b6c02afe10866434f8e63f757ec2eda118f16328e471`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a15d7203ce8d28d2b58c2320d26c731ff2dfc1bc2fc64cd707a663ecfd44ed37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2a8f7979548f858a39ef9d2602c30338213e94b3e383b529e0064bfcd42ad9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b87c80b0b419dde8853729718d60b073532879a186dc0ce2ad1599fcbe104cc3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8265a28f19997355129dec1c02b0bfa1e43d57ffd1f550eaf252d35540523952`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41a79ee0873d075f0d95bd48487f7f674bc2b19bc6c39be2b449c39dfe678798`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f35a1c8a81b2c750dee578a4119d4f7b7e5455a559485041a62a49bb83b92c64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f833d61e15907c1635b053de0e4c826a9ad3ea17b2ea31ceab8f6a7f63d160f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cef1ea60e2be55ff8f0f7814c81dba38849aa00c45f248b45c44161f873a2578`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69142649993e3736c526d3dfe764da14bb75b6216e6cc267ff8c56ccec9c4c89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90902f79adcd07140dae82b5b12fb7a32638b4d2b2626bd2b415591d1da6fc96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `650d912a97b767015e756103bfc79e31f6e7a828de3561c90b57f4a739332208`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `714242ce5748a43630bb3caa5ca70aa99b87befb4f87497764d77f52959d41d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `508a5e7402525ef24d5548f670796080ab6727363cd28c5f97833503dd13a6cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee922e242fce97c4c8ceccede1d4ae7c662b1d76a423e737a6a5b3e17af40bb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e813549ae8c2d8c118f8bebee93dd99e3b590785463b81834ea91dd9b441bed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3af927e996fc01cac768084941f8fefd3cb602940353600a38f61c951f35ca70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26bf018ca5ce1d5b0ac740af976e467f4fdedd23dde55b940f632106eb802ce6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfbac45461136cd47ff2e455685ce939af78fc72a52e1ba4101d6970d9972195`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee49cc0a1e39d0b16c18ae372331d120934ec24ebbaaf1c663d3e25b5c247f8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `626cfae403528c96b2332937bd3c7cc1dad8dea05a837f3ce056c8efb4286092`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29f050bb76b17c29837c9f3f0c209b283f9f7358f2148be3d81cb9b8c14f59f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d41c39ac76e3971a89693a0fe20dd7e8d5a56533b2818c0163e544ce7a394f72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9b9d0f743b7d0ae561c1d8c52dc22767a8dc898727feb49f7120b776e4e039b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e22641e5cbe2f35093b7d8656f0dca516fefe5571ea83267f452b8110c33bf9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2bdeab30aca257850a22714309eea11a67ce1bca3de5b5c4bdef79c39162fc3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1237808e8aad42148bdb34a1fe402e18f8e956e35d9f53b32e20fa3c0c9f3c13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c30ad34b95596b76c08bc45f7810e042c19c8474fba3b39b9d9a949fcdd34bdc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e0c39f6d9dd2aceedbb8958a22214c8839a0249fcb89026a3d0918b9def648a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `583333726bd329f3279cce6582deef0b208c9146c4cb1dc4c18730beed4e5787`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c69d3e9a7e64cb828dd08514d5412f5ba40352b00eda8a2872e670b4035c38ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a9434470bae43df98780c0180eefb08af428d47122f8b240a8e63b6dfacfeef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c5ad926c3a0698af30be8aedd3ecdcbffed8b9789782c00afcc0de3fcea228f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae7e8814fb2b96bc829e371987a0695303b94bde36fa1ad82bebbc8c3494777e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a272b6558203e924c2e3123b65e13492f025dd0149c12938377a091048e29f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93a777d93f2c39d8bd61c792372598d3c357162a758d8e917202fb73e78d8a60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce5af135dfe41a9c3f89b5859563ad019a1a1c7bb345189a80041fa47c23c8aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `adfbd58ed75340c908b10569723416bd622d074ea983fbd9ee15b7c1a3e67955`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cc92c92d258546035ac9dbd20c7dc4d7b2b50646f667515b0726f87e77c1bab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14c9d1f3e1b75b34030d936f51a51c557d923d842c0b3eb4711b1086cadc3182`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `248233621dd89c6215c2a34df7520aa0c27a2863a5627017b2d00b25ad7e453c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `595b8b40ac60201dc6bfcd4e6ae0d728d0f9c2de371d769b7219291933c077f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0d6420cdbf9547f494f885f07a4c8eeda88481fb969779dcb678c2f73d9d81d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `580d65b3709ffa4424a9299e3f5949dde22ab2980cfaf12a0c7502e5520b8a04`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `66e6c155d4e26ee6b37c595363b0629331965abe535283efc602a01ad87cbea7`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a8aacc68265da7c9e021345d51fe5ac39b6fb2bfb2fd9b12ec49f102e7f1dacc`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `712054625fdbab1749ad10a8bebeddfb7cb59716bcc54f5b81bd7a06376c5b9c`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3000dd2c7ec355df044fbeb73fa2d56d63e4838a3cc49999677d49b5a1fdb8e3`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `516cd16db88e7c1c8c570529d3af736372ac4a15a878b8488f7f4007e6ae5e1e`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `40dc93b6029493a5bb308a03a9f8c266174b6dd65cdfba43341c5b23bafa0227`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `44703b6d2956d0433892d315af07a09191da6a9e3ec04eb6fa3c97720be6354a`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `02116dee87b6fbf7a4f271571072eba73f6279a303e3daebe26f6ed9a42ea157`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fc19057944784ea6f543c908eac6fa5a1ed2b8f9cdb66be77c65607ebe8c1ecd`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `406f99aced167c1ecfc5329e9cfaab159a37ededf609db5e437691b0fda80730`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `df913bd45d556b0711a05ab8681dd5eceaa820bb1250dc77733b7d2189da4f80`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e06ff463a59e70985045c2faaa4576e4aa2eeea224c4db2fb491b9c226737347`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `177db26d995706eb4ea54e1bf3158f2459080e93814652dfe0e8835d9a0de050`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `256ce96d82c68d6c00c70e9d498bf5394eb765d6bcab432630442f15a8dfd67e`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e2c2b4b53dd81335be01670c654162ec394caef472180e290a3500dcd164e2c4`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1ced7422fb14b661f01ff65e7a8182d416964fceecc34ddfd52483ea8d95251d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2b8510d0f59dd438a12cc2b78ff312109479f039c8b12b65ef92f309d61398d0`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `84a0f02181a8b4f084c04f8b6779e69d434ab9dc2b2194fdde490df3e38e648b`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b572639c23d5636c55bb98e03426de07c2b58ae8574f9756967ce1c915e1bc68`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1751569fccb1db25a4130e5900f3f0806d79279dc233f2bf90607027613ccdb1`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `28df722db1a61db5c500765efe262ad068f267503df20a2fe0f8c8f4395cc108`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `995b8a4fd8e40f7e85815fef0d75e21387bca6537c56df50de0d081bbe9b556e`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2e9f1ab40d1bb7be15c4d7a582fb55e3d5c6f686ab0227050f82aa706b0155d3`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6487c1279791dfad79c576e68d420f43928d21fe70b5eea3f640e762adb4f678`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a7379237d6bfd2d4845e3d2c381ffc68901636e376db6e21c16e0abc6c6aadb5`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e0e4986707ff5341c547680a9de4c10904eb827be1af0e9f20e14adf4b93f1af`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `55d2c710534519e0f784f4079bdec107ab77d6f0a9200ae7f51427d99e15b932`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e59e6e49bc7882bc8df03deb0941f3ff9b7cc7d5debe691a8e7577e40bcbeb5b`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9106658879b21140b9c09811a60b86a4b50b6b3f1b2c77c83f66505e1105e412`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c679405ce280c247cfa43afa8108808b37196755d039d025b0c16aee1690c744`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ed549227cda634497852de4b03cfaceedd9df3be5922faf1d50d12cba6c88908`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2bd8d80a9bb1e2596c62747577816a2b4710176aa461b932db44a101d20c99f6`.

The pinned string and slice implementations use the same lead table, byte limits and branch order. A prefix of at least the candidate width counts as full. For shorter prefixes, an invalid supplied continuation also counts as full because it already determines a one-byte decoding error. Lean represents Go strings by raw bytes and proves that the result is false exactly when the input is empty or the known prefix is short and potentially valid. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/unicode/utf8/utf8.go#L110-L147) · [Lean model](../../../../lean/GoLean/Unicode/Utf8/FullRuneInString.lean)

On Go 1.27.0 darwin/arm64, the exact string call and Lean agreed with the scalar-completion oracle on 66,296 boundary inputs and 60,000 samples with seeds 17, 2718, and 65537. The boundary set exhausts one- and two-byte strings and contains 502 three- or four-byte inputs. The two empty byte-slice inputs convert to the same empty Go string. [Differential comparison](../../../../difftest/unicode/utf8/full-rune-in-string/check.go) · [Shared oracle](../../../../difftest/internal/fullrune/check.go)

Go passed all 17 independent fixtures. Checking only the candidate length and looking for any range-decoded rune each failed six fixtures. Using generic continuation ranges failed four, and ignoring the third byte failed two. [Reviewer control](controls/FullRuneInString/main.go)

```sh
make verify TARGET=unicode/utf8
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/unicode/utf8/controls/FullRuneInString/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `d39a8d07e5c926a14832039b43dcd366adcf7e3abdb9774e0be3c8fc2af5d8c1`.
