# Independent review of `internal/dag.rulesParser.syntaxError`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=internal/dag` passed 15 differential comparisons and the shared reviewer control on Go 1.27.0, darwin/arm64. The model specifies the typed panic and the full formatted bytes. The native control distinguishes a plain string panic, with a negative line number and arbitrary bytes in the message and last word.

Evidence SHA-256: `453b8d34294e97ded31f5438d886f5708d23d0499ffa8618d37264fd09916be0`

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. All 15 comparisons and the shared control passed. This includes 23,402 exact-cover cases under the recorded topological insertion assumption. The unrestricted reduction gap remains tracked.

Previous evidence digest `37d1bb14f360fdf0e7f68f44de70eda4dd294adcb784245818a309e8f4b40485`.


## Current independent review

The kernel covers the diagnostic byte concatenation for arbitrary modeled values and classifies a nil receiver. Go decimal formatting is checked against the Lean representation, including negative values and native extrema. The control distinguishes preserving an embedded NUL and malformed UTF-8 from replacement or truncation.

Go 1.27.0 darwin/arm64 and compiled Lean agreed on 366 boundary cases and 20,000 each from seeds 17, 2718, and 65537. The registered reviewer control passed. Both ran via `make diff TARGET=internal/dag PACKAGE=internal/dag SYMBOL=rulesParser.syntaxError`. [Reviewer control](../../../../difftest/internal/dag/review/main.go)

Previous evidence digest `b682909b1f9b497e107281a7bfa612ff0c67aa299c2c9bda6b38417d2b2ec263`.


## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed for this declaration. The control checked the typed panic and the exact diagnostic bytes.

[Model](../../../../lean/GoLean/Internal/Dag/SyntaxError.lean) · [Comparison](../../../../difftest/internal/dag/rulesparser-syntaxerror/check.go)

Previous evidence digest `eb0307ff63ea8580ec1e63f910ae5c3390e472129f7daf22a9f8a753ab8f59cf`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 15 differential checks and one shared control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `e19fc7ae5c003071a1b9b235fe8a13c8bc98c525bbafec05533c0de5726ee4b6`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 15 differential checks and one shared control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `f05e8754d907427de2dea3ba430ff7258fbd0c1adb378822cc5b99a229659ac8`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 15 differential checks and one shared control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `2d21d61a0eb1ad9ce017b1dff2d763ef82ece6d3942830618e1228d49e52c91e`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 15 differential checks and the shared control with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `dfc3d12ba91548352c6f82e44b2db138d801349eb917aa09d0ce588153ff8739`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 15 differentials and the shared reviewer control.

The preceding evidence digest was `cc82cc855a36adfc459378bdd07bf35b1efc9631f293e6a033593af0ff11d59c`.

## Independent review, 2026-11-28

The source evaluates receiver fields, formats the signed line and raw string operands, converts the diagnostic to syntaxError and panics. Lean separates nil-receiver and typed payload outcomes. The control checks negative line and NUL/malformed bytes and rejects an untyped string panic.

The normalized `internal/dag` comparison and reviewer controls passed on Go 1.27.0, darwin/arm64. This comparison covered 366 boundary states and 60,000 samples. Samples used seeds 17, 2718 and 65537. The shared evidence changes add archive/zip and index/suffixarray declarations and extend net/url alias evidence. The internal/dag proof, model, driver and control sources are unchanged.

The preceding evidence digest was `01475b13d75d55caa2857dd3fdd9db4660ae67493b9713a802d60451849dab5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3ca44716ba30e0392c8d3108a7a6fb8ea840417187039c046334b79ccb6a305`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a287c5c87eb0f2fe3d0da391980d2b6345e777e0b0ac11a02d9bf8ac172562f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c41559cdeab5859e4a150795262f86941cfce6485e7ae1c77f0758cffe17192`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d69d05681cc77fd28216ecb2afbdc8df664bf1d386a346e764093fc65fafa62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfaca3b932f3a506d575051a1082da1da1504646839f993d88023452892a2633`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67842ec06544bfae2a830824d6a9a40633389a15f70b889a9ca2dfc9bdbb6e5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3e0c56b984663f3cabc3a3e4f5e8ad742b04e9b25cb577115fec675fdf4559a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6bcda27574f725fb97dae4148b65f1264a531a69a65df0c34ee355eec650731`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `319ddf8baadc1c9788f5671c81599179ccfa28ad359466d0890638dcd979e177`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cc3d4cd5238f69d526cbeb20128e41133571c0f7e995047fbad8eab206e1323`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `396f89f6c834f25bd7ae04647877c58263f7de7c4b394d6fed993cb8b23ab6cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `288bd3ad6890d2711803574ca07003e41d11d5f6717706147ee377d10269c308`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `721d95573bd7681f239dc215de44b4c020a30656648274bd9b4362a7b5c78c64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88658ce888ea4fa95366fdd22f90a4e9395f1da0aa2b85fba61e79970f6cde69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28fa15071a19ea89793fcd3d1cdcf97b8acfa614d4723d58940904d228025f76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4142bb6994aa0114ed180049b28c2dbe8a3ef676d85e2b7d88e8ffad374ece4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76daecb561767865cec4972d450e8b6aece7f09d5777c0925ec06e286ff57114`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93fd4b7df283483620997807560a6364ac47bbfcfacef9c7799613ee2bf8e809`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c07b48626d91f08ece8e00075cb756cf705438ee4dc5d2f796eb4152b49d1504`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aef62c20cbea8df3d7277f2a7e3cdce42faa32b589df9c9701dfee0384f9bc74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a736dadb53aa868ea2d40c319bd0b8b01a5249ed5cb70fa7749c9716d1f7c902`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5aa113ac0794bb01b0d1c3e42afce1370a5d2f33729bba6a02e96149fd215a32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da6b4d7f8a0d6949bc56bbcb95f67d1d00f853506823af45f5407f64916c2041`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6eae9b27fe54a1af91d4c5e3e4b89e3c52bcd7fdf5f9de69b2ec271631081af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fa76345ff35f14327576ff536d0acd73a8d74ec8e1b7d37a722a1636481857c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65f43923fdb9403deb56953e7430f686cb8aed8520c698f83e205bd66a507561`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `287c06d82e568b98d6c7146d53ea0987a2ae385cfbbad1160608cb24a9c9b6ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8b825bd79d2a98a7660ca0693fa34f08fb505f98a811687ec8f9869ef05a0ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f888d80b8984203315fe3fe3acf5fcffae1a6c10dd8210a5624c5c051888c267`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a662823caee875e294da52c982ff0f69d7c0fc120bfe1d7c94e8a1f13ed2099`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b606e651e2d252b31a034d4fb6d5857468a1d8f482bbf23bb27e3f3c38f6c86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6389a566c31064c68b5cc2a47c382454af5968320be88861447b17ac51d9a81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9598cea986c294c379535f41f7e52a6bdd7c202e3b44f3ce692aa522312054d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da960419ed9f35df92b7baedaf3a414cfd4361323822214e4660a87445543e08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98cd0f1dce93dc2d0f2674ae9e7904be78f22bf96e28a7a20bcc79ad37b058c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d42515debcd9955e58ac3ab1e59f55654df16a84da03d8242786c1af124301f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9195ca948904683eed2f16724c7fb487e43cce2348d5f27b30797d5acd785bba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `230537788d5175aa194fbf576cd9df1aee2cd2ec159c720aa952bd597ecaa927`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed87eb4f14b01aa4497f471024ec8f9ddebabccd74f2fc3771b3cccaba9886db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `168e165c5d2749721607afa3eb3574baeaa39e4a773f5985d6b5d9005c6bcada`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ceba578683dacc5e1b61f2d9cbd138bb6d2c53fd5e22bfd82961de3ba3549193`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `568f7b58ceaab23efd6a3a9a9c19e9c85f923cd20623d94b6c945c5bb5fcda8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec1d48cd4c234872f49278e8423ba5b77d1459ec7349fdeaaa1d78f5fa3686dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01f8ac27974127d4bfe5583ae1cb2cbfe04cfcf7d98a79475b2a259d2d3a94ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `190e66b82e63c12f0697fc8c473b31f34dfb7359016266cbf7b48799e8307f75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b53becaed40defda28aee5894914ec5f1b26f5677e7a42ead907f3deb994027`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `059b348040ec6f88e7e0b912cb6351548d1dac551c292e90495a46720060fa54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1dd5f25f7d69527bc39c715d19513a0f15d6c5e19f8b4ad776ca95f88585084d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a993b3a0edfc70af835d947402928ffe16672c1c5d8d72fe9f3e20d5ba4a095a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f25b7a693107c11081f2a2e75626bc3c852b57dedf84e0189451144667d8f47d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `614c09af12e45cdeb07b1bc82c562920fed6ff592cf8aa6cd73c19d173901674`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc338423856eccf8dd4706867e46f30cc07a765535df2cc0ed791c49da5fdd80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f875910d62b8e356812f5aac0da39d3522e947f011502f7dc134c10e141f0ede`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2a117443f7407bd9474707174f683e520d8675ebc5571126315ac0562b4c0ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cbb2d4d0e03de96a08bfed197139a0e0a22619804b3cf385e6e2604830b9ad7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0883099135aa5e0a58ede2bb113241cd74951c4ff61d6a199e02a0f4be9945f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f711ade71dad5305fd0be80638ac7d77b6c01a9fdb0e527f181c9c179d5444b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2234cefedc42bb29b8428ea6e1d71b19e4bace7cb3f63914d7da06200506226a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8306da6bb4f274c635e3f22ab06d1e08c3e741831676e2cf01145fa0ef74f531`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cec6cc7729b8c1d35aee579808fecf76cbd1717506c9ec1c741167d02ec2d95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a506ce8382526b4240e242eb26e11d3f01565ca68a8b5363902d39c78fb49fde`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e43abbeb08ab87ea67daa9368e37d7b25c78de5a98de309019d86784fcc7b900`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13a00e2a4638149f2435cc675bfba376b910e32ac06ef224d105fdbb016e9007`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c910c2f396cff400ac634372a8be8ad50cba5344fb8cceb3588f451a5c73f6e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `104f849755fee6ca9e14ce1993d666dbc5e29c98bc6bc8be0951ff280fe33195`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acdd3d4ff8f580ec26a1fd1ea896242be2c54988007846c0f4b1e1eddb6ae2ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b80ee381aa55a8a47469276bc1a473cab0f536a2a8eaf482b2035d35ecb9eb02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7948533266e0dfaa3da30c8c2fb31fe1a06c76d7a03aeed845b90b62de273c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55ff9e0e629e8d6da71451e0548be9a058b0e273f730c7cf5f963e8c6c50fd76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48a3d5ad5e87991d6a3c9b26905ac2eaa66eba606cba1c92dba7d1239fd4e6d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d089a72afd9d67bc51c63555c7825c2757a06fd3f9d27f0ec0f44c9e21f6a63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18f09ca8fc300b5352c41599eb25ac6567e335a8cfcf6bae37301c895bcb01c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `908fd8a44d832143be86da034ccea2e3794fcdb40deb0f51b056bc071fcba0b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30e0b7284881881071d98ba10d30edd4d210ae51dd106f44a64e05f32baab498`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c98b35f1c88da807fdae8b257df20ac4a2d7fb3e0a4ebf2111d08e1e8d2a325`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a6fc90a7980ca205ff3bfb16bb101ede203c4e0957b15b95e434981640d03133`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d15b7f14cf94949beef590291a5fbf8b1a523989074dcac150a54d812ce77b8d`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a0adf7bfec1e85fb5fb3af326682cecdb8cdce0f9d28b8ba5caea55cf4da1248`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c6ac7de5827560b52dc51b794a42176b053537bb4f6005312775e5a4412885ed`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f620e451a63cbb68e7190e26478109269d3141c698920dd5200c0be8f816fc90`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `904f27b7bfd1d3334940a8446c9d3f86dfcae930258200b7068868ffa49f2312`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d7d879ce5a4e0e871d4671f5d8576e4e825bcbc12f360ede556b7ad97c26767f`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `078f68e1f8142deca8e10bfbd8e6ba5a9b991fcd7c17c52209ae2d80defa2b49`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d5f597d32bfa104e53d73a0d1670da74153504653561532b32ecbfc2c210dc35`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7986615ac88c671c91d5580d03db6db3bef883eb7047bd2fb61d6e4ea42f25d6`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `795ae9b9dd2c6ee4307463be5701d35d4d537fcd2ccdaabaddb4a17ba464114f`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `96e75c6411c595f2571e89233bc04137446e6cd32d127104f90228ef59434d37`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `62ac0b9b8e4b319642929006db73fbd4c6eb7365a22aee7333700f71460f2802`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f4f9a5c7ed0a19cbe1da679ff153872c3cb170681d56f16c2badbc8525bf7d7b`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `54d06dedb7a5e4fbae5ec4be921548a00da06c230e9248c5907656b4353f12c5`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4733b919da4f88414c7cb6fb067987c8357799c89e4c8123c2fc1f7ed5fc911d`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `be82fa72224d2802cd8f38b50b8af0916fea88f88afc51092fdeb757c1f3b59c`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6f830fb53297879d44fbae2730ab7ec1a9dd092dc89ec6335b16f62945dd24c2`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8b2d9f5ce3e29590e86a656372af2640a30d13b1160a411aafe39b3d0caccc57`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fce98bdddcc1a09ec8e8a6ed00386c83aa0641021150fdec29bae51184254c12`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9c225d83992805680f47d5d58f78c56f1dfeaf909227b79b6001fd4405423c09`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0e7462dbf0f49e9614854a6d1457181411d29c3ad58e326c6dc3e48f3cdc3186`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dda45bcfc596cd18c7ea144b4763f033136264472cc475ce9605f2eb91333f2a`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2bee233a1f16eb2d1d9974e8ed4fd4b7d0aeac14cc3d3168e365d999ee3ce96e`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `38fa377aab05264ad1aa32184a4119967bba6a5498f0ce589ad1298403ee400a`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1831b21b039bfcfe7f342a0f1800292685081e67e9346310e58b357cd504c5ff`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `838b42912a6dce948515ac313a6381f3bef3ca79d3fd68e43e76a79b45922cf6`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9a175b360a2ab03f79dc24d4e7d1c18fd6159740b94724bab66800783e61e43b`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c195028685126bf68f370a8b53ab4a1553bae0f93412c51dd9f08f6144d6e349`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `62924a0fa854ff4d21fc52981f93e68c6fc4f581781f725377ec27eaa3460018`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5c6c861506ef1d5f466a785e8b98d9ccc1ba7e32264eb0cb6596d8f15f603252`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e162c23b7e636850812d7d5781e110283d009eabf3fb5e4aa2e59644c75b2ebf`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a73582755f6325badb88ab0d6d10ab000c8f8180e5ac6b78eaa83b53970b3ac4`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `62aa68faf41354858d7f59254a85a0e2bbde535b8ce572cbb190d0a77c8c18ab`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `592ac0648ff47494e99c40f525c500c7e1ece1e2b26ec4fef71f9eefd8bfc49d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `078c774e22a71ea1994c49cf1a8c32630f4228954bf92db9932476c60bbfff05`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `bf2261aa244b1f1d8bb068c731fd85301df22cb074026b71e39691158611744b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ba105779ccf52f2afd5fae3e640ce8494bdef84319f5a46c7994d74e831a20b4`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `87fc6378c89a61a26847dfffdc9cbfe1a581e47e3207c790ad6707245e55ec34`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `1888e710a4193c94f5b3d51a7fe6b9f627538bcc26e70057cd204be9df460406`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a029d097ac690182eae739fad712878161d7d78590c9861563bfbf5e2049faf4`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `37d6d598343bc9dd92519bbb5930694101bca0e10c27dee69a20657561a42b62`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `de23db5a584087882313a90b81785cfdc294a2c02c1e9b1379437770f8155fb9`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `8e104899721cc2f016bab504781e42165194bc4476cb0085c0ccd101dabc26dc`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `085111ea8c1746c3e67aad582377ec5c595d841875c6f02dac006c8a0bc0e7f9`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `878c2e92dbb8d439b18bfeea23a4fb2826dc3cb48b9b970c3e30063aa948f0b1`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `5386a4149238ae5a6f0dc786eb8c88b8a33ca547c3b8a10cffbcdc2c79faaf44`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `dadc91d9b6bcf4eadfdcf62294cd56a17aea47f02234ae8a60081794338d88cc`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ad95a2de3882e46c2eecca1d22d3ef73b33b0c6cf4c2e03005098b7ee0c581be`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `52fe02d54b914c8af4cbbbc6082009280e8a5a161ffac0f78f16556c7ae7c480`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a3c87c85f224ed46f885d785411d48bc8df245c0798cc473e4618366907cc078`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d923382a342db78e3b2589614e251960ffcfaab8231dec6a0d3188cb9b59f3df`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `4b11e13dfa905d17c37ab3969a8e380321db6537a20bffbccb11e0f399d08ef0`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f5bfc920ca9bee1d55ce2ddf52af9687b4bc714fd4c509395150448f76b3fbdf`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `72b14e124da5818ba98da4d94f39dd98839d36a75d403785e4cab9f7a9c9ba71`.

The independent reviewer confirmed unchanged reviewed evidence and passing integrated comparisons and controls before computing this digest. The preceding digest was `10d640cc9799468f40c553f41ddc1ebcb816f91360992ffe0ab11fadc881a676`.

The independent reviewer checked the added multi-fixture overlay support and confirmed the integrated replay before computing this digest. The preceding digest was `fd6c72336e19f024dc2964abd846e5b7647d735eb19e39435dc7d58135d910b3`.

The independent reviewer confirmed matching evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `589839d063ef56c9187dff7a703abd51a41166bdefb93bfacc2c03933f105c86`.

On 2026-11-26, a Codex reviewer who did not author the model checked the source correspondence and differential oracle. The model concatenates decimal line text, message bytes and the last word into the typed diagnostic. The proof distinguishes this outcome from a nil receiver panic. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/internal/dag/parse.go#L237-L247)

Pinned Go and Lean agreed on 366 boundary cases and 60,000 sampled cases on Go 1.27.0, darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. At negative line five the panic is a syntaxError containing NUL and malformed UTF-8 bytes. A mutant panicking with a plain string fails. [Reviewer program](../../../../difftest/internal/dag/review/main.go) · [Mutation fixtures](../../../../difftest/internal/dag/review/testdata/review_test.go)

```sh
make verify TARGET=internal/dag
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/internal/dag/review
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
