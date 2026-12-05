# Independent review of `image/color.CMYKToRGB`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=image/color` passed all 29 comparisons and 17 reviewer controls on Go 1.27.0, darwin/arm64. The controls distinguish source integer truncation from rounding and direct byte scaling.

Evidence SHA-256: `0565d3821999d57d0287d2f13e33683a8d4b621af43a5b9638cc84b8d0592095`

## Current revalidation

Go 1.27.0 darwin/arm64. All 29 pinned comparisons and 17 controls replayed successfully. Review confirmed the prior numeric, representation, and callback scopes.

Previous evidence digest `30b34245b8709411cfae8379d3883c606b50803ed1450f7638a6fd213a1c814b`.


## Current independent review

The theorem uses the same widened multiplication as the pinned source and accounts for division and the final eight-bit shift. Direct byte scaling gives 233 on the red channel for CMYK (9, 0, 255, 13). The native fixture requires 234.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean agreed on 65,536 boundary rows and 20,000 each from seeds 17, 2718, and 65537. The registered comparison and reviewer control both passed. [Model](../../../../lean/GoLean/Image/Color/CMYKToRGB.lean) · [Comparison](../../../../difftest/image/color/cmyk-to-rgb/check.go) · [Reviewer control](controls/InkConversions/main.go)


## Pinned replay

The exact selector and registered reviewer control passed on Go 1.27.0 darwin/arm64. The kernel rejected shifting the red conversion by seven bits.

[Model](../../../../lean/GoLean/Image/Color/CMYKToRGB.lean) · [Comparison](../../../../difftest/image/color/cmyk-to-rgb/check.go)

Previous evidence digest `28046cc830c2817ec8c6b44f92d3bb1f35842458c152f65b740671fac6d2f737`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `68dba3e0f15d21e103a82e6ca0748dc8f2a178d8dce9394d24a0226b72146b39`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `a081cc0e98eecd9027698d88ee4e2634b24677e6b9af4341fbba1568625dea2d`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `a4ab815cd3c54ca24fbaa14b5ee364fe5ecf1fd9c5f92af488deea15f999f7ba`.

## Independent review, 2026-11-28

Go repeats the same widened complementary ink and black arithmetic as CMYK.RGBA, then right-shifts by eight before narrowing. Lean proves the composed quotient has denominator 65280 and fits the output byte. The comparison checks 65,536 paired boundaries and 60,000 samples. The shared ink control rejects direct byte scaling.

The normalized replay on Go 1.27.0, darwin/arm64 passed 29 registered differential checks and 17 reviewer controls covering the package's 31 declarations. Sample cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `ed148a2f05db86ee0ce92937f915f2e57900478e2530b5f582fddf9c03524b50`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28410d896244c5ace77c3254f548741c6f979f7dbe8fc8e9d77ad63b549056be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e364aa1c424b03b373e9dedbb47c77b1ce8ebc2a392d9199d1c42d781c410cfd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `250fc66623e85f0763878ffe0021573092c630b8047ebd3952157557d3247bad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2134dcb0d72d874cf72c5bb61fdb2649417e0708fb673d0af1992c3f20a26346`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b594f7e25b66dce6321d292d335107a42518d31428ae3e34d70ba91337c6590`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `380ae3b08b768a45b2c8f9c3352326c9da53ecd77239974e67fe64d39bb92cbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7baea7346df530ddaf51282e619efacf90cba2eb9c76d07570219b65dfdbd8f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `888b432c937192676b3c4336e325910099816bd17a25534478b42238011cf753`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `002260646f85eb80f832c89d034295f5a997210071e8615a41f4f1eb8727b506`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ffba74ed5f2aca9be4d485af5632d9d0dd35900dbf650542127686040220490`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0caa9af2959ee9f0a643d5577e1a8ff1f9b2802ea3d383486f34cdaf36b5506`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5957c23f442b988518c5ba67a685ae034abd054dc5af218e4041613c9e77d5ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56fd893a98530b18fd83d710ca1b23660db42f7e5fbc90e5d0e20d763b4658a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4000658266d432a7d7b52b03c063ce2314d73e1303800cfbc9fde525298e45a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `720f642bc2cc8b9e310e081e383e94f6e5b3d62bf5a69505053cba73c62e617b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20b4418f3716e1e67e14c392dd11319d255a8a210ef8a8808b176c4d91ff1fe7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fab27d65307db18946abeaa64ece3ab6f9e426d218890188e3bcdf1a142cff39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bfef016eb55035d19bc0aa9cea00d18f4b98e8033e574fcbda4227381c74700`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fc470693a4916c5d7fc1877ef1814ed5f7d078e9d118e92e0c703205e06f9f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae752bfaa76bc5aa0e529e9604d538f35434120dd1528950af73be6cbbae1396`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f49d380d5e874109de6d805b49d9c41ea5b0aa703568e7b03608e5801a43145c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce02374704371f5cc1fa4c4b0e0accfe51a626cc6bbaa25e24bd549516d62fd1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8dc981ed30c02aebfac5e4be66d321b28a339aa18ff11532d84bfdf92a6fa329`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc5b05f0ee9752a88f17888d5c269f3a13bcb6eaba21c4b950e775bc262cb27f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b006411d03c9852272f8e1358908a82c8314a18b23b450610c7657a63771497`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `567db448d59c4a78a0dbf6d052c56d99c590259b036cb437c6332c083e033b3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `963165594213d202971959de3edb0b671ef02174d98f1934fb70340c685c8e16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb65df593d572abfd19c7ee699c5aa4993f3265653a9f1738b0a76f21f5801d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `822e12ff87f9950408a283b3468ca8504aac48d24926facc7ac73c5bfa01bb4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7824de9ddb0df8e3f3c56deb0c3d665edc8da90c8b3e54969cddf624ba6f7526`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `005f14791fa6316b30d338a1d42e5628a47d07d3a4cae2c58dcae329e2f1915d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6172067b9a94674ef2f248427775540e6a2b74073854b83d4cc405741c21a7be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7abfcc8609b182a7e07dc04ac40b8ebba727aa6638a64a52080880668893b84b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf27775aac9f2b7e589b877a396b7a439952e3531ff8f8509d536215b372afab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09d50d4c685dd258a839c40410a69da38f00e396f5749955e7ebec13235d827e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e939453299da4d7cb3284a250a90edb3223d67e1971b31b99bcb48828005a06e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7eca107095dc6f43f39c6ea35fdf0ffceef0a9461e2583a298ab5e866c09c8a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b09671cb4d97f4dd745ca4802f241840bc847f7e35adca4d1c9060b529a548a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e0838276f0fc72b0c9e0e9eebb4e616023a15100c5e5d3b668940f91815087c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1653f9f841dfb4dfc1a49b511d882a96d8ab9f1b84c25b737699ca15a138eaa2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f81c0ed679447c47fe494c02796468d9207892cd89dbbdc804301f2d6638b3de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17733a98393177533833e0cb20ad74904ea0f31f974324cc89c5b2f126001856`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `264c7067f50032a3089afef9109d2c6600d7e1ba3780af8e828a1c22c2be3a38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b2e3d560a557b68449f8f0c4b872eb56efed12635278eacd0c0a1c829c70ffd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `973453c2511fbc5bb9f6c9bcf611868a8cc7f48c93506c1bf2e5c44fafd3d420`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f3079cbd916b93a1828467c10a5ca1aaa5daead5d8dcd2fee2a679dc39bbf68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a545aca7b03db5ee57f84aa9493609e53d56d296cbfd7e7a64c2d5133bda3c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d63579f32bec1f3c79402c22e48ef44354f2c64407e6b56cf309897d56f30ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24c35aa11e7224045ce1f237ba1643c8165754e8f4965fe76367594c57db2053`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec8693a0efb9d2d04cdddb7e0f7781458b850cc40883387b551e410d7ea32467`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a695397c3980ccf189e7223a28fcab326bd9094ae7b63dd7beb0f7aa2ffe4d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9573064e0281e6776b5a872ac72ba2ec74090041d7e2f4fda576eea33dca63c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d50e0f49005d1148e0d02f3ee9b6cd7bec10fa34968b3ec4172b7e11802b018`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9aff24fec353184a22c5b817934c06af221df01c9b053f775fc5ca7e3b3bdb7e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d07c904ba4ccd51b5d1a0b0435aa770883889234a00a521b7199f19b42e1f6b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0c30fe76146d27679544c5998ee406ebb20b0b12cc201e39530bce9c495f3e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e210ef29d654da8991dc47f0ca2ec5e3196cc0b0a434f6e6e096410dc88b2a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f8348be7ccc58b67ed9b76ddddbae5497cacadb05b61fb7e5927d29d7cb762b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a9ee056160bd7e26c018ad93bdca0a37985f453438249a49a2ac863cbe96ff3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bdad5ad9fbcd122c77e7a5931fdd48bf9a5c5e9f4251391a77b28e7e415710a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c51c5176828c3743a1603971e8d2f322678c3b407b7ea4c7a0f0a1c96705638a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d8ec1884fb9f2ef483cc42e2dfc3dd61626d3979b3ab28c53ba8493360c3dcf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7a24866e250cece095984c21ee3b7a83388300e1c9a9957e176b11c2fe2ae85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb45ea4b2e08f1a0b792e7ba255275d8a586b6779813cd3294489b767bdb0b2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03a0e3b6a365381fba5a896dcd15721bef278f3600b90bae2b68f24dbc096cea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff0cde5de6849930c3632680102fd603696a7188493d510a397c351a34cc6217`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a83eb6dfd4358b85e717c0268e2659c0a711141022affbb6987e3cba00d0e9e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b7d140d4f1a8e01dac5bd1882ccc9bde37339bcbc59d1712eb37c2c3e3b5679`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1874bbbc5054c1e0262c8cdde7f6dd6e632820ca123c103d620937be82bee53f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84fa22c48a9b07ba34b85d8543dad71b6dd884e1d4203f7703fdfc86b434fff6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3bc862149017f8ac010f301ffe9315354d452aa7e428573fec6a636724350b9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba8dc3b47b6932e008c250df2da3a01b94d4bae43c2a5b1892fccd0460032b62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89492273856867db1cac22f3e56c48ec94c3227e8d9fee6999c9cee12608d152`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d98111a6eed406c82c89b3dde591c20b9babff13f322a8d1f116871f67e734e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0938434a4ef4b2ef8d1d0d8438db3f98731d6ba413f1d64e31b1eb3cc0c7f656`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7e19221bb2acb7ca981f34f82799cf74dae71e5d2db574f8683d376310d8bdcd`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7e5664de0f4e1a03bec9ca1c0f04fd35bcfd503e2e2af48d16d8288ad88d42f8`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6fba87f09c7cf204c2490b8f6a7ad0c8098637941d396855ba38f1cb8f0a045a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a7f9b8629baa502ff56480eeabf3c19ad978aaa9f42278747f57df2719b3b04a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eaacfbe0003bbbaa65012ecabc34759b96fb06bcc31b138ffa3c21e556ca02cb`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fff3a274596e3bf21f989be2c73b6de1a1ba86ecf3bff8ad8606a3d5a6d71e4f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d7e906041fe63929c5db9db5b708f2cfc6aed9c5f5f8d6bb950f9bdb5f4fe14f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b3b5332750afe8844fa6f55868fc722eeea1951a733131cb4067019a3d1e1468`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `12e53da611b2718e2e126f8ec2fa91314b745866ba898efeb359df728c954c47`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cd3e9e17061ba965af7c49b12f18cf0e8241014a641c5600e68febeb28f236c1`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aa04bd1b40dfa56913a2653aedbfe11bd70ae7d63a2a32664bd2330879f933cb`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f1a024d02f2bc47eb4e4dd6eefcbe8ed8e1aa6714cfefc5da808a7370e3c7aa1`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6bb7ffbbbc218963d0600174b1f2a03bba681a8711a26872a9f05114b79f94f6`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dcece2624e131fb7bd39becd966a30efadfade35eb035bd6b5159ebc4d6fd01b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `187fd6f08d6387c3efec94c5fb3728ae8a2d4a494297e5bd57a4c71ef80a6c05`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b2f5f90db2fc653efb74af1ffc77a1ca0b428eed19d5e1269615ea23c4d96eb1`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8e5db02c132b0f8bb19fdca3d58b9966d10961c44aa56d603707e308e6c87193`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cf5ca9bbd90481aa804c2d6d2f7cc8134eec97c49579d023c0ecdd676590e136`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `083522adc9cbb1b338061af12c8067f1789cc5c6fdd885c231d4e880d020f174`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `112a613c497d60d285b02d3a626b804c19793fe0dc78452118ee736fbda61a86`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4ab47884b6a37f8ea043b42c65866fc316287845a0292fe700c717d8346b6da1`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d00e78b89b32b38e56f5deb12095c8ec5442c1365dac79995dd1d1d64da61631`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `41a72168950301d5319e6c88447d320290858298a121484eb8889340f762cd88`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e69718bede87e23d427b2fcc6d36913d596ab6366faebfb5e59c1d5d7a14a75d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dd7dba77b60e9347fdac70af78ba63eaf5e91f4748e8310dd29fb684a49c054a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `63e54ce7f6733f15dc2a2d51917a929445fae133bd25a51ba8063cb29f0f2d0f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `729619c7cc79977b923f2d1858e2474abdde42f89d78636495950e50975129a6`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2f5729d65bc2d6e56c6afb4f4d4347e953831ae6cde193b0b70cc3ea3aa057fe`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2c2d83c6cfbef046117309b3cb508bd5637036eb8ac6edf348259b833ab5bc68`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ade65abecb964256f7d364f64946190ba426c373767d5c0c9e19a5339dc0ea19`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c674006a627c894dcb441f72f81246007136c3bb989aebfe752472fc59900624`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4caf2d948648dec29dbc876ae96eeff63cb924f691fe3a0a0f4f53fca54eca2a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7f955d8faf454a088845b4696b4a74a0b304fe048e33865cf4a08b2378d6fe71`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6bcd37b82bc0ccc310d44cda7068f147bd44718323bcc4c2034d7db00d4f38e6`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5a0fc31549aa1674c4e0eb7de471ae1e9ce6db7e670c8488927d26f014e0e4fd`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6361dee0dc8e50d794a96244e8ab6a0f268e7b6e05f34c15f025f26f1df2bb20`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a2cfad2a8214fe1037d4a93ec345e37de5a8ec7923a4e53a9ed8e83642d4d03c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c5f0d8468f1aa5612a75ddb6ef3192584a6cfe95674a5a4c3df052c6e69348ac`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6d3ad08baff12200a104c30535ff7998c3005186719597bc3d8fb4d05d97e1b7`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c066f0a8a816454b17bfd02676c47dd43c5e5e61bb379547b0a026c923ae4513`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0607eb2100a9f709ee6b98e7fceceddd430b84e5427f3caf753bd203f572a588`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `544c59a7e648a182f03265fc27f607fc50dc6bc8ca7e9463ab770e50df3261d3`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `02b4912712e25af09ab149670dfb9dbe72489cb4685f197c0fde642d6625f054`.

The pinned function expands each ink and the black component to a sixteen-bit complement. It multiplies each ink complement by the black complement, divides by 65,535, and takes the second byte. The Lean model reuses the equivalent widened channel arithmetic and proves the resulting floor formula for all four input bytes. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/image/color/ycbcr.go#L335-L343) · [Lean model](../../../../lean/GoLean/Image/Color/CMYKToRGB.lean)

Go 1.27.0 and Lean agreed on 65,536 tuples spanning all ink–black byte pairs in every color position and 60,000 sampled tuples on darwin/arm64. Samples used seeds 17, 2718, and 65537. [Go comparison](../../../../difftest/image/color/cmyk-to-rgb/check.go)

The independent control checks full black and a tuple that distinguishes widened scaling from byte-level multiplication. Go returned red 234 for cyan 9 and black 13. Direct byte scaling yields 233. Run `go run coverage/packages/image/color/controls/InkConversions/main.go`. [Reviewer control](controls/InkConversions/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `c57c5e2e7914b895c66b979672d150b97cb9c67a8468b3f64a258be5bb0407a4`.
