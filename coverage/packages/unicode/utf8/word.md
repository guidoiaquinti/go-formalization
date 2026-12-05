# Independent review of `unicode/utf8.word`

**Verdict: FAITHFUL**

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. All 19 comparisons and 17 controls passed. RuneStart exhausted all byte inputs. The word check compares both Lean widths and executes the eight-byte Go path on this host.

Evidence SHA-256: `3c95d8ca4c27a32124a7dcb92cd63337f5fac3ce0808ccb5112a4d1752676d96`


## Current independent replay

Go 1.27.0 on darwin/arm64 agreed on 2,113 boundary inputs and 60,000 samples per Lean width, using 20,000 samples each from seeds 17, 2718, and 65537. The Go code assembles disjoint byte lanes, which permits the model’s arithmetic packing. The theorems cover a short input, suffix independence, and the low byte. The comparison tests every possible byte in each lane at both Lean widths against the little-endian oracle. The overlay executes both native eight-byte Go instantiations and classifies a short input as a bounds panic. All six controls passed. Big-endian assembly failed four and zero padding failed two. Native four-byte Go execution remains unverified in this run.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/unicode/utf8/word
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/unicode/utf8/word/review
```

[Comparison](../../../../difftest/unicode/utf8/word/check.go) · [Reviewer control](../../../../difftest/unicode/utf8/word/review/main.go)

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed for this declaration. The control rejected its altered behavior. The registered model and evidence continue to support the scoped claim.

[Model](../../../../lean/GoLean/Unicode/Utf8/Word.lean) · [Comparison](../../../../difftest/unicode/utf8/word/check.go)

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `5ce95d168f93e5e3cb3c64d15457598b31ecad8f054d7d1375cdbed5d7666008`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `6ce0ffb141336f134ab9834f0cff91fd15839fab6168fd6aede0e18897bbe2c7`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `c18dec7c141e00a40f0ef43714764a8e6818d8faa511726cc13a018b7ea4096d`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 19 differential drivers covering 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `96fcd315f3fe13e11f0ec7a76eece51a6b7516656975c0dd0b0d58f25301ee85`.

## Independent review, 2026-11-28

Go's uintptr assembly ORs disjoint byte lanes, so Lean's sum of shifted bytes is equal. The theorems cover short input, suffix independence and the first lane. The little-endian binary oracle checks both Lean widths, and the Go overlay runs both native eight-byte instantiations on darwin/arm64. Big-endian assembly and padding short input failed four and two of six controls. Native four-byte Go execution remains unverified by this run.

The normalized replay on Go 1.27.0, darwin/arm64 passed 19 differentials covering 20 entries and 17 reviewer controls. The comparison exercised 2,113 boundary cases and 60,000 sampled cases with seeds 17, 2718 and 65537.

The preceding evidence digest was `0a5283a0edd946c1c3615015636fe576f337865824d0b4b4e3fcd41302542c04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fce33cc402cc6f411440757f3cee704ff51abae703e54bff57b4a335dbdac92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36d0806f30ac8813a718b0874e645a30630417eb42e2715e311b501ec73485f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `726b731330df11688b194fe0c92a6a3179df9431ee9b853463c71300a8bd0d32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8def5f1ce7c84a5034ae3220a09544731b986336e7786646fcc312f16eda260c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7675cf16eebd46e31f228f644d4b31efd4f8b957c95e611e2288583b33ec2159`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ca649535baa2bb0723e3d5fd09354ab6727f5a6374b32b2ce03effe0917c366`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea8dac9233a5149d40e9c56f6025c40547e56334eb31870186fbb286b38bb5e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8733cacedc4185f8ebe9d1807f88e5c88078ea5956d9e3deef3fd73ab0d23d05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56a8da0d5aa6b872b50e48d54cd6fc02913bda28e02c9cf26d3951e76752e73a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7d24b454231952b55f20ba55f988857d6951f05f5d2dec4bd01f88d68bd4f0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `062dad41f9a191d08e347e6bd50178533d7a4e4c2f88de4c7151e1fb8097d056`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb2e8344ee8cf2a7162a1475955fd3bd3abd77bd0a108802dafbde08fef04def`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1c69f50ac7beb715809a3fd33f1c344ce2fa341717d9735011bd291a562269e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2326af9941bab2bf44b92fe83551258c610fd7ac40ad78093db655212d168e7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e38042d1fea41c6ae3f82d723aedc7e33b12d0ce14f2ea09ec8f32b15ce2bbc7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a5202ba3280c1ee6c57e1bb91642daa147ed5db82bb7bd8755924312b857b39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ec84999c888412a9fdca423cb70310ffc345107141c91232549e37ba8577d4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a18a96754fe424b915334335db669b174f5fa717d4a241c25a7a15ea067aa33d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5f9b24d73c90bee47c445f869d5659220168a628ec802ffc1b71c1552f7ab8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9da0004dbbfcb235870c638289093921306113f1280fb1c61ab9dbfd75c93ee0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c7571dc82278dd01aa909a6f58306c8271c8c5fc5e2e46762f04fecb9980905`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb3a35388b22c20f535f0a10e3c520cef8311be90678cee112ce2860a55e25e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e347551d88ee0cf1f5d2865cfd4f3f092bde61025e1f289062992ce838d3c86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8654b8c233254ebb5de82bc8b4bdcf35e5deb33cbcc4c7e2a4fda9f3ca9d079`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4edbb350e9c46e9cade60cf0ccf9b1ae216d4e3399c700cd2deb5740da0ec8e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4cb4a9cedaa7cebe5263405fcce2c679fc1af1beb597332055d2e0951de2f06e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1ff0b69dcefc3010ff14274139cada83c7031313076c64c35fe56e4a2f30277`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2818b16cb400c59a111ef22a3c7b68612858820b50ef8b961114bc29a72bd22f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5a7b21466efb50ede52df3055c5f3b14d4e4525fe9c7470149ec62b9074ff98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f8304a1f3966357a7fc682eccef3adc4c31970ca774952e371c0667ea8930d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5cb977726cf6a22c174c08911143744815de3d1a85437da915f4022fe80cdb9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa7db32267656e8cfe6ece25e6bfc9028c6c9d8db044189830080860422c6e29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `375bd4b9e15ba87a983c51e7cd0a603279f169d5e9a74c382a3e763b989ddf3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3200a2d33997cbd0092cb281f38cadd6d449a2443f9612f26e1b4b2930648629`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbca2e9cf213c96d00198211ab62d1565eb27d5a0d5a23637340e15cd51f9af4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1515bdaa7b371620f1f36c8e058317d708c9e42ecb4fbc915bf572074e967bc6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fedc32882e9d67315f0d92c55612c6e7b40753b74cc990a48c66e61b44174c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03facb1caf647d47caf39f01e601ed71073c85291d36ce7e228cbe224e9fea00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cf7bf8356b76567906715a5b7f69c2f1b0feb35b24c0e61e72f5a6eebeabac1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0f444c058390a497efe796e6ec0d880166977f2ef0c3aff5c209be2a74cd707`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cf7c6b148f0c2f025b6b49e59eb510b9776acffdbca37b42abcde9c074be8e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c50fb16446d6c299430a57cf3928a90c41e4dddc8fcb25e7ca89a402b84cd355`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e7108aa38ed3d2ba014e8b03635c74c2056fef7575e8b0e720c171e96c188f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0bb20ae0043b13d98cb6eef333d150704f3625abe12b860a43dbe697562bd35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `908c9fbe8e9b31a79c2006f8c83361d35dcfa4c1e3e4ed1ebfb91835f935f023`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22cbc5b409044e61be852f0f55133256b8a27a55451fc7682e39ad72e9ecf7a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `746a3adcb4348dfcdfb6194fc276f02f39ba44be549fc59702de53c99b92a0d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffc48639ec7309aca8a61533a50844c7628fc6092004c805712c5d8e4327716b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9a69fbbd31095426740257b5855f220fb28b55ac51fb298857f12a44fdf8671`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be7ad39284202b4edf2dcf8f3ea32e5200f7070cd243536ec44ea3c54a141e48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `abb1d1656532dba4df5b40c8251c44dc65d358bfc32104c832a0fdf667d370f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08b840664dbffb965d07f4b6585df03b0315013817890d662944fc0da4a343f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35bc97e9f7cd239142f83f6c97a16f43b4c70130288220af59770855bce3743a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d725430875bc4d8a6d5de63e040a61b25729af0662452c848d71a2aebb51afba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1286320706cea8c086f8cf32c4c055b6ec9fd8004ad2d7143023409cd319f77c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `298ef99960255cd594fe77b19f236642d4b9e71247369cbfaa9df67b814ed25e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5ee4f1d1bf93e99f6e6cc0d545b1157f236d10cd4337dc5ed802216e64c5269`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ace7d30d85ac6947aa068231480a64a14d3c87a3def22e6b3ae00e5be1f21ffb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `430f51432f414e7b356e59ca43f17573067605f489583ff883ba616932d86088`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d4b9538bc79f77c696245c88799f19580b4c64f57d3b78200b4e19da3d71ca2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f32b150e07afdb683300b41f810c75af4c0787ffbb35cf9fa39f9fe87d3f663`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d395939fd4d1de54fa2b6171e9d9867f4bc5b080bca533264ee7dbb1d9b7f7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `511e8d5a29f739c9d4387297b7d7682ceea841962aae92410a149970fbfa7049`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2f3c018810e60c8ebec02d5915c24eb6e30e11289836afea2e065b73746e07d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff30213f1daa782ca0a8ab600f6c40674aebd22340b8177e765c9101f829b1ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29e17bea34e4190c5cf9a508407624fbb89738d6625d8af00a8f6fdbe52b05cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a31e9a8132c4f719bd0a43e2233714f4c98b44d74754e9640247d66b1fe6c3c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45ac35dfdb3dc5190e39d1ff408c2b3d92a42c5bf239347cd2952a285ea13a8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a09a260ba424a89ed099cee038406f163ee6589b479d6afd95a4d4cdc5c672ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `766e4b3ce712f00f903286b8031019db5a16a684253269f585c7665ec71e150f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2f8b1f4b44f6b809cd5ae855dd370e4272533a9de5009427a59a03e2a69b654`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e592d3aed4029a42b582733a6e13df46d6f84d3347a8ddd9ccdb379cc10b5719`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b0b2362d62702463a1c3d252c4a3658093c53a89e1667cb0d39a547fa9be14e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c52ee2a93e19e22d83279f023308de2007695fd2bd64a6f3343694831acef9af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10c6bac934aea97a2d3a3c246b97c3253e685df62bd9b7d4ff2e57a56719a11a`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dc0093978a675a687eb9bba6a7f9eab61bc2daa93cb6b7a68abf1baece236d0b`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3fb8eeedb22741fdc52fad88a8176069ae9bc87a5e5a153854c53d8ecf23280d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `53c6fde3e2d1e1e8588b20709bc89909a1e62bf2fe53e626b59a42e612ac35a5`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6201e526dded089b2f5ce1779d9c93d07edf5d4665de735741bbbecbcab1db1a`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `051fb3194d274ebc941c53a0bef044d29a9d7236db3dbfa4749a539c9cce514e`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `03c5b46bb0492a68d61ed4ab52858ef9daf3426f2816c85c4729bc9d303d9e11`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ff7abde4ee1b455e1a4de72153e67bef158cfcd3ea59648b3d0025c4fb095cf2`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ae62ac26d33179775de3c2f06a435bbfcdcc13dc78b9e9bd50823ade7c700d45`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8de844bee8d71d2d66a9d28ec05992b42e1515af9801314fc3d0d83c3c7838d5`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3df9af65795a9a831dac4244d6abf7a016ef41d9d4680f603c8b3ceec48ce5f6`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `258196e3578592295d514477a6c3be2f094c7ab817b0e974f21fa1800f820c9f`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5a88dc4cf1b8103905c68b4c6a430bb9aa7d9c3e2b420adc0371b1d5d0d7f26d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `de7004f2e0e4c6c5d11d36b32e3a638c7144e48fccc0835869e8a929388cdedd`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6b2ef80d3584d0f2a5ff4ecf19419358862db7d7f5f25b7fc7becfed913c5b02`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `98e3d2b6d5c5d2e18c117e7fab33709f366d46c9f43e1d53a357d4bca903c235`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ebc7ef59fcf871a3fb55d24d686735a3fd90b4de99d3f953e3ec4e6d929c6bc1`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1a0fb191f29e1ee0ffbd1f3cfc64be049a00d22dfb77dac6165c58199090e6c1`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `085e5f3ea6768cbee368dcc95c8989ef3872cc4016ba7b5103b18eb46c7695e4`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d13cac2dad06bcc8c2e38f951da9512daf9651d75c733f48e0340badc8207098`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1e8b737a68827aa2d9de3e4e4fd0611b210978aba6e25c20807156f1290ed499`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3141e77669e3287e1559a614b8a77b3dc85e8a8f28657d92e4f1c7da3ca95acf`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b948ec867f061c1941867fb412cb0265a8a0927e5015291e6401915680788714`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2c3d48e54f0719493f047fcc2363829fe469d3c230dd04c48f834fa4d4c5b240`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1af08b572779b4caef1ecd9e3ac6cf32a7907eb7d92dddefe13d677540c2e87e`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6677eab77f9ada9f87d9b7ac54b9c53b4300089d08865d4f920f5b8eb38d6af8`.

The pinned generic helper reads the first four or eight bytes and packs them in little-endian order. Its indexed reads panic on a short input for either generic instantiation. The Lean model uses disjoint byte lanes and proves the short-input result, first lane, and independence from bytes after the word. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/unicode/utf8/utf8.go#L462-L467)

The comparison calls the private Go helper for strings and byte slices through a test-only shim. Native darwin/arm64 tested the eight-byte path. The Lean four- and eight-byte models agreed with the independent little-endian oracle on 2,113 boundary cases and 60,000 samples using seeds 17, 2718, and 65537. Native four-byte execution remains unverified. Run `go run difftest/unicode/utf8/word/check.go` after building the registered Lean executable.

The independent control passed six literal fixtures for both native Go instantiations. Reversing the byte order failed four, and padding short inputs instead of panicking failed two. Run `go run difftest/unicode/utf8/word/review/main.go`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `00c19e6fe8c1023e5901a928427f69bf5ed719442cf515a81cd0f63d01b1f77a`.
