# Independent review of `math/bits.Reverse64`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The theorem maps each bit to the opposite position. The native control checks one-hot inputs and distinguishes byte-only reversal.

Evidence SHA-256: `d96732261444501a3cdd7b1888f9e479ef006340ecb2e8492a8e0773b8e67d3e`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/Reversal.lean) · [Comparison](../../../../difftest/math/bits/reverse64/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `5c140d9b6c94156e1daa2dbf48b983e3b31d6ab91cd9a9f36957c505ca72a4ab`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `45cc4cff9ebdb679aab6fa740a31a4318eb1467750383bd6a874fc795308ac82`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `bd977c42e987a036e2567168ebd518d3c6d97c31969c7e4baefb5428cbb7b85b`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `d839251ae58e371293de7417157ea241b725c95d8df13c07ed16f43a6f4a8df8`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `c4a63ef37421b19c10ec352f39c7128a9edbed5b9fb58a448e9f9d5d66f7c581`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `bb33dbd94beee6dac0bdebb48e421f18eef841c4872ca1710ea39cfaae909720`.

## Independent review, 2026-11-28

Go and Lean exchange adjacent 1-, 2- and 4-bit groups with matching 64-bit masks and shifts, then invoke the corresponding 64-bit byte reversal. The theorem fixes each output bit to the opposite input bit. The independent Go oracle sets each output bit from that exact source position.

`make diff TARGET=math/bits` passed with Go 1.27.0 on darwin/arm64. Default lowering and source fallback agreed with the oracle on 258 boundary inputs and 60,000 seeded inputs, with 20,000 each from seeds 17, 2718 and 65537 per mode. Go passed the control's 64 single-bit words. Byte reversal failed all those cases.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `e435496cf362e697e0ef6ba6e26bf57801c3f6ca0065b5e3ca4a155c31e6657f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b31443288cdc15a5f91f24ec3ba6292e136276a8ae4981a2a338485078d3ddde`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d3c8f98151cdbc7f534ee6b660efeac3d9924aaf1dceb1d1f39f26a37d46396`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `304b3ea2109af3e42e204f4d8d0f8b3141c1616b6fb498a76277ef9f40213cf4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6979e64a95600264bb3f14e559037631faf1153bd08d4a8e6bbe992bb273629`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0acf5a4644bc120839de6b84c0463116525bf012c37977f0d257ce68c98ada9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38f0a0abfcead0cb0af2db7b646fed8164292231a10dd6f904c1adb032293b7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e83a958e7201c04712bfb567cd2ed0fcad13bab7005530c766f4a8512a5dae46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2254b65e89f97467adf4f3fee4e776ae91e1a00da8335c9b091a9eba5f9f0a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8129bb557a50905d00c328c12c11c192b0c5aa2c0906f5efebb46470e5fc55a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7e595791cf8018226e923b4d3fa3fdd43fe5d96fab0c3fa0b6b3f28bb17c3c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e115ba6c128d91fbbfc8157da7f4e608b95af24f1c3036da2ce17c3204fd921`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60077a36eba14262a13206741f1d4a1f8d0ecde8c17e4c25582440ebee1b5d07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e8f8a1271560ad1edd8ee81e5d4ad208a7e1475631f44c96c667328b4299ebf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42725eb0281c423045ec3c6c3edefd7d3843b834dfd6a3dfd0b42c8b1aeb9804`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbdf03bb0714c2ec457a0bf93d73987d4363eda4b530ded85942b6bb3b59a86a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb3d335e2adfca3b41f9200d7bfe31987ff7cd2768e83bad7763a014a92249df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ac5c71e19f0a3d22add5842b6a77ee5b41ac0fe09d418701a735a4f3968c200`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fc7d378a67bdc89751a8b8fc09333b7fa1d115453fc27c49f4951d50184448c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fb20ce913ebbe408317d598c286b7846e7b4a4e6764744de0351c8c0c70369f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7312707482879778e092c2ebfeb938356d73e6058b3dbd354eadaf101043c08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b995ec31e96d88e436550866b4b9115ac15e945ddd2ffdca4527c046659d97f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbebcdc6de1c76da3a05e7a18c0f8383656984d0c160ebbdd6ada8277e324c8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5edd84b7d13e05facabc57081cce5d7785fa2bc59e84ccb8fc853c18af52e001`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45af0943926fb0f89753c8c26dc899ed1be6c7aecc5101600ced9edc3723b05d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9629228133a28ffcaf288bec1163e73e18a0e60e44a374b03cc9faebcb949391`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a039df3ce1a6dbfca2912c9fa55687d824cc9b6192b23ae3a685f6a2e7ec91d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a730a9c514a280ec5bd807791af2f8a9edc89cce89a0f8cf8787d7bf9f5c761`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61ba2ae875f1e35ba4f5e091f55a295e856ab31173e503938013b0b03c5d753d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94e4aa30c10d399e4d0ddde4bd21ba61e9ea6d15eaa371f2ffa6784dc5a2cac2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `109e619c8104a6166270cfbb9a21e329ce6e3f815f542bc34954e22727d60ac9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c443dbbc6590dce4cb49e1615e03ea030eb9b24fa78dd6e2d41460ec271e39d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89ff97c1e239100a8ff3073f45e344073d4130c81786d8bac85cfeeb406fe4f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29eccbc75c8d63105e0871a0b052120951d7a24e37b5ff671a16c96dc67302a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1396cf5a65a65848708d60aae62242b977123f90de417c51155147fbf455170`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8962a6eb2e4bc64230ae0bb7efa11e3027588511f6488941691370fee370eb53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93b798e782aa9858b3de5a8c6178751904cb40b8cd332eda3f379e3cb6a5fd9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c47c9df4810311fe330e56ac63d4c473d240d7083da68ea60689d45e7cf07cd9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8685ec1d844d7dd27468956107d144040c104c39c02e9136400be1c6a26f699`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f641b4ec2cd1562fb001a6e30e06b78f90fbc04973ee91f446fc32dfbd7865fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8cc66c1ba5b00510ece44570b5721402b705974d57e32d532271fff3ffe494aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `baddb3cbb736284929d15c5fc1fdddcac28917262c57caa45bc53adbfd524719`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b53fc7be4243e424cb96161d9b12829395e93f147541ab6830c6eb6152dba56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3a302fb79aaafa4de71d89b9dfa4d192ae3760d8c254aaf49039ec093ec461f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e275c23fec8e20bebf0b5f6b9b67c0a66285c7e956473eca06dc243f6f7727ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18383a131b0a12ed974e39b941542763833719c03b61bc7635e887c9f0de4d53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb1ab0f5cb141d975414af5fb050574e0f7e4651f5bc8eb6e1c170893d058939`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3958130b4a925311f3a9ef13a47415f57194c709ea3db6941c4af9327ffce75e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd6e2f484bd9de40a57abbf7cffe12032d7e4a60b136e8df13215451592beb06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cd98525ff0b96af346a699b1fa437cc3d9857e44789b3f2abc4c8bd4e8e10a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb8c1ae5413c4e726eab3d7fbc961590be6125f940b8ea377de82ae3403e6aaf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85b5b81b6187cf2a0e31c61c752b4f1628ff5ba5fd18d4b6641646e0c319feab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a159fc859021128314f9a87e7764406516980b0f89ae3f41c8561f9355a75873`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ef6045233bca77d8e852ad34843f2f6f984e9544b9038baf7dab7a0764c6c74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7693c92d57828e421498f16e651c0d93f8e4f22d204c31c4d7d711049352202`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e77f12ba4ce9d0e259efe7760f73741f301c2e652c140b3a67510788ffd5404`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc928f29d88b720c4e6c4488d671276235776a054adced4f1199e16502f416a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2d0d5888f456e639b97aa54153d82dd3a5ec57512d4a5d6b51d0b7daa9998ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d05ee5829bfe5b4750fa2e5628b475c04bfb34a7a2a643d775afaa067cabddf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a7be9e6f5aeee0f52a80e77e020c31c056fdba824c1bd4062f80d8c1c57190f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bef31dea504979f6a94aa81e523f5982ad678e3394148dcc90492b1e87a0262d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2d5784dde99f7e72fbe7600089b887f85bef75b84403516df76f1cfa3f06412`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `682597d7d7d3628356697eb1892069b2faf484b8e0299e89778f344815638e21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f6c7ac793852af243524ad271ab15f514864911b698f977238ab4344accf40d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c050cd444bae913aa367cdd1999931d53ef8a5e12c96c6a73ff1aaa775900684`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d23656b0826cb8088aafb3571c67b5233241dd9421196bda47c21accb1e14f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f728d0a501dd30eeaae4c266f1839b6f875614990ffee4d4ec868ede46154406`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b06ef37b6e2fff2817da7a6b11217eacb67e518252c882d7387637d1670897b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df725a77a8f5e285539ba87dd768c93a2f4314903e05122695ca7bb16e97aa27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a5fe2a5c412011c5fea39e6ae22a144d5f5bc04a61dd7acf749e01d779412ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec9462c9fcd9bb035f5ed16cee47d092a23c40f72a24bcdcdd722c677a919c30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cae51fa65a26944e301574a3d5b531ee845bd02ea1639013e456ec75128aeca6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7207da41e9d083d1a6d938c85b50280d9d9a740f005f551eb2d4e3164c11060`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `242950e08ab586fcb147ff45739a0e1535abb5d12e6447c328f26973c7d7de92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fe84fa7a7ffd0f256cb74b41f390dd8bb5b65853f7d02a8a135e4e42c814e5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `810c214623c6d0a7a92fbabbdd4b0678354fef39507c5af1b8ba8986def520c8`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `84e6148d17981ef6a27eaf767aa327223b25267e6b158ba9f18b0106c89b9c0c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cdc73a800f53df2b3fb46848d263de4a0616002c4361895d85d742a10361df03`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `42621e5473defee828f5323d3c9020c07733024921783060399a45e11b953f61`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `54d16bdac3dd94f84a2e9f9d2acff39988f3792d820b8ef6af8dc76df63890d8`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `10fda83a055baffbd2175ff95982a72569f2a88e45dbacb8d6e30b30b92058b5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a2ac23f12b1d830470e4a419aa7f2a3446948221818bc060771c1e81a26bd0d6`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7c0249d9b0a7723419c080daf87286bc3a007473d88ded026f90a0dd12d33f68`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6d98262ef9b3dbcd50a9bc9109eeada2c9c34a16eba94faa4da2ee574365f895`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `af46e702a25bee99dd5cec84ef19975b10f89de6c41ba608cd939f5dd8121826`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c8b584fac97cb1dfa5c6da7b0a35b6640b0652291f1ff42c5bad71a5a98ae953`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `238d3a429c368d09782c8db79fb2cfb01e34483c0d78b15606bcf7b611acba94`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `61903ca222d01875bfc785f554e3e1b62ae508d7a375fcf06e0c717945b57949`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `479d99cca4aa68a15234366e6c007f58b1282fcbbc4a3f10f3f1466855b06ac3`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `638f54152f8eed3aa39591f5c2180c65c661cd92ed2be6dad2156b266eacbb25`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6d58bc443ea7785961c8337a5adecd725a48dc731ed4e5ab9f47fa76d79fce5d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8a39fa79a431efc7ce028a9191905fb8b024460f5f975b6b08f0b963580ae5ad`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8e57ec83ed31b87fbab3d3b29e0901292e82d79e6dc775f2f15c74b7424d5be1`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `378d0edb16d8d4b1f339b8d60dee2318ab31dc059afaa2eeeae4ac3b5653ed79`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d1a03001c494df447e1865517406a9198d674c037e641a15b64de59488733448`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6cee1cc5aa455da9c852274544571b2211e99ca482134867920db17ec089e7b3`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `79b6e03dd113e3a535613fe13231cd7c212102d6a857908c39e5ca3a0fa97a5c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `07b422b7207ef61466c0d7bba3b9f5c95a85eb90839ad692cc210207002f2f18`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `93948df900e2d6b45aec7ab1775babee3891b673f88619735646a38a7999ee52`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `74d55ef9151bdee921b96115fa599328ece2d70f84223a7d20af61ed39549410`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d85627c6adf39764e37d91e78f7c0f9c2db51c2b0f5d8b421f995ad39e57539d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `84140a9b65793c373ee1126155910fccf82d31482412fe46c45c5be5f6743322`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3f9afef38ec761987caedfb888b152dcdbc98928aa76507edba6ce044392d1a6`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `781702fcf9bb7ada5001234c107317ac80540068940e0e0752adcaacdd3f8ef2`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2b4f81d1445dac3f33ec4c1073758c04ff9568fdcb00f0158b668296291b5c45`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `914257ef92ec3db3ef274d70473786fef8a7679b3fde5dd33950708313c57223`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1029ea1d9f424241253aea782794205b8d9c1beec2612f9202734369d5da2074`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `24eaabe6f7f33225f7581a4f9b07048d706b72525bc80db0a2103c6c31c3979c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0807b05e2cfb3e14fa340c633a6f4464567bfc8f74b7e58e4f0e3ff44a291e66`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `78491b8bf13997c47b99c5c36758e2568021249c9e2bd332bbed201c4253082c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `2923d28f034470707407be7338c93ba55d00d61d8ea5d31d5b7bedf075527f4c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `7334089d0e42f6e90e424a25857612e4723eca456e7cbb5c138754d73b3d1b73`.

I checked Go 1.27.0's fallback in `src/math/bits/bits.go` against the Lean model and symbolic bit-position theorem. The source exchanges 1-, 2-, and 4-bit groups before reversing the bytes. The arm64 compiler listing shows RBIT under default compilation and inlined mask and shift steps with intrinsics disabled. Each input bit moves to the mirrored position in the full word. This evidence covers returned words.

I ran `go run difftest/math/bits/reverse64/check.go` on Go 1.27.0, darwin/arm64, and repeated it with `-gcflags=command-line-arguments=-d=ssa/intrinsics/off -gcflags=math/bits=-d=ssa/intrinsics/off`. Both profiles agreed with the reference on 258 boundaries and 20,000 sampled words per seed 17, 2718, and 65537. The compiler flags disable intrinsic lowering in both the driver and the library package.

I ran the shared `go run coverage/packages/math/bits/controls/Reversal/main.go` control in both profiles. This entry point passed every one-bit input. A mutant reversing byte order alone disagreed in all 64 fixtures.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
