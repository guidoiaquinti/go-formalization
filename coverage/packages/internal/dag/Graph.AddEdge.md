# Independent review of `internal/dag.Graph.AddEdge`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=internal/dag` passed 15 differential comparisons and the shared reviewer control on Go 1.27.0, darwin/arm64. The exact call sets the selected entry to true and panics on a missing or nil source row. The comparison distinguishes a false present key from an absent key and verifies unrelated entries.

Evidence SHA-256: `48aa83b7f3594b1eb7701cbfc279465e2fa8d38bf2457a754365c5ca4022db10`

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. All 15 comparisons and the shared control passed. This includes 23,402 exact-cover cases under the recorded topological insertion assumption. The unrestricted reduction gap remains tracked.

Previous evidence digest `01481756276f68265f05abce46a3c91ae886a47b1672edfd2a16d9f8fbe6f19c`.


## Current independent review

The write updates only the selected destination and converts a prior false value there to true. The theorem covers panic when the source row is unavailable and lookup preservation elsewhere. The control checks the changed entry, an unchanged false neighbor, and the missing-row panic.

Go 1.27.0 on darwin/arm64 agreed with the compiled Lean evidence on 492 addition states. The native comparison (`go run ./difftest/internal/dag/graph-addedge`) and the independent control (`go run ./difftest/internal/dag/review`) both passed. [Model](../../../../lean/GoLean/Internal/Dag/AddEdge.lean) · [Comparison](../../../../difftest/internal/dag/graph-addedge/check.go) · [Reviewer control](../../../../difftest/internal/dag/review/main.go)


## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed for this declaration. The control checked overwriting a false entry and panicking when the source row is missing.

[Model](../../../../lean/GoLean/Internal/Dag/AddEdge.lean) · [Comparison](../../../../difftest/internal/dag/graph-addedge/check.go)

Previous evidence digest `79f1d26247ec95df161fc45a1a9b659afa2d8856a99fa7a30bde6ea8f91a87be`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 15 differential checks and one shared control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `7a9ef55aee8f3522de9ae971a50ae21806c023651fe1e5bb717733459f29aa6a`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 15 differential checks and one shared control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `e719a11321f499b0a6dac1ba81352c5647faffd8a5723ec2457f6ff16e36bf9f`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 15 differential checks and one shared control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `5f76e5cb7545444285ac697a2e0143d01f798cf8a65a3428a65bb35ee4a6c899`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 15 differential checks and the shared control with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `f4ec931373c5d5bb228e9f955983d0e19e078311bd267db817f5f193f2df651f`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 15 differentials and the shared reviewer control.

The preceding evidence digest was `7f7a8b06ab148c090be2add31d418340a319f7fc0617ebcf645357867fd836ca`.

## Independent review, 2026-11-28

Go assigns true through the selected row, with a nil receiver or nil row panicking. Lean represents unavailable rows explicitly and the theorem fixes selected and unrelated map lookups. The oracle checks resulting presence, Boolean values, and separate sentinel fields. The control detects failing to overwrite a false entry and checks the missing-row panic.

The normalized `internal/dag` comparison and reviewer controls passed on Go 1.27.0, darwin/arm64. This comparison covered 492 exhaustive two-key states. The shared evidence changes add archive/zip and index/suffixarray declarations and extend net/url alias evidence. The internal/dag proof, model, driver and control sources are unchanged.

The preceding evidence digest was `90becfa989f63f16b244ba1894e1b01a9057941e1b42a4d823461aa81e98109a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2abe0370de0d474fd3feb480afb5c65371bf14cd467ea412f68eca5323e0fcd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44ccb364bb3668e4d7e259aaecb777cbca3dcc8bd088ff81a7af28afcc67d0ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acd2996b740a859581362255fe2856ec8d49f53d53f5d37b01aa279ee41e0230`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4dc9280bb88e751776c3f23b53187d10355fd6adb9ba6af07f095196718ec19f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f19d34b522ccce9e0a11e6b5ca56edfc538289ecca4cb3398c01db72c25f7e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cbc2eeab88b4227574f007a736b18916add86ce96800a3062644588ff8afe52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcfacec267ac4bbb831b4ce667e9c8dfca2ae172bc872d2aa7f33d5c38b7114c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7113cb2497818a5705562fecac8a54272ac046d9fbdb7dadc58f1b4a63d13ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29f6bb8c6995374d3b3020f4b8d31ac2be283780509c75d5aa8c57ada4d0268c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b400b39ad150181ed39bd8f2ce833fa50adab94af21d3513018509acfd787684`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8fc78fec552f4e54d3d259a3172ac1174132208afd63d446ef1d38a4f6be210`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d193ae3a0b47c07654f51bf07cfd6f90eb5cbf2f111aaa0901a4e73a79d448a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02a9eed8a3dac5d1660fef02be67c424dfaa6d02a45bb927bb83081a8d7a579f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4924f58b56376cf757974d5ff87b9b7a0e77358ece2dafc89f748cad940ae3ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7dd25e6708eedd23361b81df84049fa687f99ffb5fe427e64f2abea0a8530077`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9673960c5e2620ed570a9e8b37b5d353b41379db1909d067373b99f160d1bf11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4968dce92cc38f750e48103ebde4a7869ae5bac343998098e75d0a65ca6f1516`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bc5b24a628109a03bbb2ce301c48665b90ac837a9d2e4a7854a03e90a3eca6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef7396fc52778a7772d3f09e24fca8b676a52005f4f5919f975210483b95414f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `102678a3597af4c48c97892da35418dc08c8cb0c4b5fd6e899911c4559b760f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d5cd4c55e620d211845eeae46259b2b53c62d371ded5450b13a34d6051a5591`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a25709c5c19864a6aa78bf8f195e64d8831ca720e02d1934a251aa962600172e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0971584eccde5f773903b28278f0a2f3ddfc62c98748cce9a09aabffd687738b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d112800aa90beb8bd5b5801ef0556f7107f3c7cb7f76d4b06edba14370655e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1896c575458219411a0e71336be26914707b7a0f2798151e9ace35e920ba0519`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f887291ecd97c180ecd8284b5b3e4a7d1bc698b830cf038f9de258935fea3d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f2350c82a44654985cecb628312fcc1e251d7dab4b183bcf09d7aff0752b4ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b06dc9140f1dea423ad25774f093447460f7d64c446ca4b032fa9b79a6910df7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf08c0a64b8777eb3749bb9cc079b2f1fa92e4415eb7c76222c7e6d4013bd25c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3850faadb330b81d8b4d69db0c4e16bc48b66e4c81196297f7144562fa02bfcf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c547969b219715de1662a26d575db123f1eac347ab73d70f057b713b6a13cec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4cda025d002e0bf3ac91a45c1ccb4ec30fde88f01900bd7cec870752dd988647`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b3bd48d885a63fbda0912dc726d19b9735b0545c8e5c69ae7e3be495f6c2fb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cba2bd006485c74958fa486e238841e21db0dcec91b381ed715124e9384615ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a36c571b4437c7bf21795534ef82aa2e4df9afd8b50a6b96f9d4c74cfa97035e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e0757a8900c22a054463eb559fe9bc520b353582a3bacc8665b049a6adf25e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1441cff4c654a27905f7720d21895ed4c341d9fc50886cdc8fa31a544209b1d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `987fa5288107b1a17ac55aaef5a20df1b5a095998c7e4208ad474cf88eab3db9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d52a2edb654167517b4b84e63e01a4904cddbec895d5f1a5f0a2b3cc6cb61b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4153ba6d172cf02f3b66ef818c26f0cbd1da608fcdc07a7867fb2e285833634e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72f32931e2f515cd1225940babf2ecc69065ff6ba8e1d6cd029074688a42d655`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dff61c3d2c597f96a67eda1b0262df6fbe25fccadd6fbbfb93173e19341de1a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aafa981118ff5362988bc899c1b81238f120877187c3d1648f4cb54ed46576f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0848632d423060f24c0a329e81e8efc8361f11296b9c40d9ca9a9e5383c6378`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6983921c4e3a6ac819dbd92b41b185cee7eb423c9380d2f876da5667e2c964b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97fe0eefe57dabb629b753063c8f92555b4a131cba77e37933c064c493c94b77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `702d76d2b94061dfb885b6d5556b06ce247e28e03f0778f7f9160df5f3382958`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0645977bc6da88463343182b9b4587d3f37f99551533157eb287da29e5a6ed60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d606dedc31f5661d4066532511a6351a368f5fa087f12bc302673d762268ccd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80d5f3ae1b78e5ff286f9198fee74fb88372d808a80c80cdb0b2ee04e8268e2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b7e4445f5e1067a410d3e47472cffc95ffd484a2a9dfeebdf2f3d84768786b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4dbee941c428e6640b1e573a17ddf30273f8babed5ea69659d029f6204ae1dcd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c59a565217a1a4864a476dd571d82ed626a97edc616bcf0e3aed427f06f89ec4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81fd812bead327c18d04a113197056688742c881e785dcf99b2f0eb4639bc6f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc43de6c050f842bdc1929ded994224668bb84222a94047ec4ce5a2c8d8cd6c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1669a19970ae234ddac0cafc083ee7cc036e43d70d2373ae68ea830f4101c22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c96af87f9d64c1d0b1e25d8013806c1e963d8f4478b944a9176ec8566f00548e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19f49b6034971dcf034eb50d606bedbb4f82d277c648bbc156b3312dc4b6ce25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f13fcf5dcdbe93fc4dc51ec7064e2518ff95e8f8114b08e4ca6aeeab386c2905`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `300c221da577b930f7bdedf8a35655b9b02d0e1b655dd9a3997c8a93fa635374`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92d48be247e668d8932feb38462066a8dc523d1c953a3325368d623eee9f2a8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcf610a80c3329bedce6aa8857fd5e1d9832a802c4548db06e76e79ca5241e0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1f4f1963ea614113eb573fa34a7de77cea1c6800f43096552fff5d1c25ee6f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74c7bb6a677a7fee185bc51bb2d4b278ad84cb120575ad6437df8e2e60b16e39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e706a38765db42d50114f36ea0471059d04a3b601e8f1fbe8bdcf1e2365ea931`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75aeb9cc5a10a55f2019818e6a7d86374e51890b98a9faaa63ca791a53511651`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `629e9671c54fc644883218b983f1b9ec7248e7b82c2723b0f9761c5044212fd1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `adca8c55619339efd74f09e83a7ab4deb707fef7853a6c666355b830dea261f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28e9fc494a39b55b16cade48d624b47c71ed54bc8a86ac0d687996d8abfa8285`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4cfaf852df69a16a116fc6eed41b2172394f2c9707f80002c985969a77e84da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43261bc85d279929d7d340549da7fa2d248d66b10e3f459e8e31a0ade154a70d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b1c59de3ba6145dcf6621f393b4ba2c2b99b39e6dd49ed39f9b9352089194cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d11bb7708e0e83c8c21ba05d8d28d1ab9c10ec57a0ea3cd191e855e73148c06a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9b8ea7e37f550816964a024fc52ba0e94a0c83d937a8c8454f3fe4dbb090662`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8889ed95606e5bba529997053e099986614b3b488cafe4a2c14f353072bdc73`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `460dd4946e925e597c655ec8debba02216df1d461023fe1f8c9fe16109880759`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b83fb083f71ad1729bcd43ea53d267e521a009e49a25968d526ab1edb7cd5fdf`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aa953008b15c162f033d86e0cd01676bc34db5e3083620c43f6cd5a4334d6aa1`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b17bdaf9fe39a9525c8aa25ad9db63738164734bbafcc5221b3dcd5a0d89a323`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `563cc7ea547a2281101e3ba704f0ee1e741c22dbef121abf79d70ab33e4281a0`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `747c1ecc8ac50d4c3375f2f37741fe0a9b559590af06b12647ac36f8aabe10d0`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `71a3dbbc3c09a15ba7b3294d32753cfa1727ff084608cdb395c942415030f528`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `247a7db80aca401de02c1fe275285dc34e8ec59250f16772f052633dc6db84fe`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9004d1d3d09022cf719db5e471ccbd448f3734d73c4e79eca2e0cf07fef336ce`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8f12f1db0ab664543af639aa70ca6a9ed4e03cce65acc1702b645a614ea6ef61`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7d0361f13bb31c921d45066504b21feacd80af5322eae1e67721ac5214d469de`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eafaaa46ac091a5ede75ed4b9afd9c2c340b264d7651bfcdedf9a4c4a520c67e`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `25a7e94293343639c459bca973130b45eb169ad45b8d9a03311c751569b2b319`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3ae9726c389b90d3800192ef2b62598b7b476903a23940c34e3c6443c682a913`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `582fc04873baecbda31caf2bab25e9d6b0468fed8f9b60947c2eec6035d5725c`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e982829bb0db49b3ca37a9c8e39fc4f86a595f3f0bfd0d71669e54752862f396`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8cb16de9703b45c20154a34738b2ad22376e51efcdfba08eb8ae684690ed2bde`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `77baa3647f21fb77ed82a624e792a302cd7a31dd36b3cf821d441ca01c3c8276`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3018a9a0e46faa92f6b96b8ba66efa7b7362b15bc366c3d25d496fad68fdb603`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `de9971f52ebf7d6d51d85f1e7944cc1e912f68dfb506db188e2b2f1f02444153`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `750034465ab6a0e856edd647ca69ee949e0b1de67dfef968403321a2b1e3b619`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4b4b13efb29456b35e697ff5066ed98ce62cbc34d90c67b2974f14df8225ea15`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a95091d3ad497d9be594ed81dc93288c30fcbd16463dae9c9f78e62e0824aba0`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a8f10fe8fc0e03097f81dc60f8682f6748fb80bad9549dcef6c65d1ceda1b910`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d1938a4a820b7cc4a7ede046de190d17c229591e59fbe55ef0ce7006e1c1f5ce`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `60359009c836092518e3a9039108e791f22cd657583fb298f44826d2098c5504`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `834a791255cbcc3e5cc4fc261cb5bbf010d577d23a4bfcc15d3ce55c2ce7d208`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7156d47989d9c706c4f75871eed866ce4af6f76550d9282fb9c3d8929e1620ce`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ca51925cac01e2fcc1c834c6a2a1d39681e76435a37245a58d4da98c5bb08ca8`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ebd7a997513d78e19bc069e7bc43499c7fa3ef01dfa7e2311fc9be40b1a3e033`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c969b5024d971a61b88fe15394984db0a21f2cf7a82d2ac6bad69987b9e10754`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f0a7efb90eaff9b25937269411f00a753ef68311569cd02ddf582f5cfd868f23`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c1d23541d4205cf9772fec6587c00daa5256ee0a256c2eb6580b2f5391bc178e`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c8fc97d0089648d1aeb2e729004e8e3eb89cfb322b25c37170838877b2507a09`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `c2e631a45b0794231486465c02ba7fe1102a15245b75f6297a8ba974409c590a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `334472036d973dc1020cb8bae06f7906a133e666893802fef530698ecd247299`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `8181f3da7f63a23505be555e606cfb0941a89284bf884878b1c7ab2829163c99`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `1ca08f2c3d2eb918d662ed0de08933cc6f858fd44ee6b1f146c2df11cb17af91`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `4942d78f013fab431f4bba571558dafcc566021df5af7fa242be83d915c40f23`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `867109eb7a2295b7f640f1941cf4f81dc16dd3e47b4b4b918869e7b6a9e4121f`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `bd9358a5a5d05caf83ba9d5aa9e279deeb12605f0b38b6eca1560b4389474434`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `47e461856e29927c5210e14101afe584bdd67183bb8104c36fd90fab68133d8e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `0a646e2b0edf5907e3e139c93f84246342fa36ba43572b9128630e6692b81c21`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `004c6525273b46198c7dbf7e8d5bc12c917e198465adefddb7cdc7d29c6dca73`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `1695f934ac900f20fc4935bdb41ab281f2fb09af73d4a836cf1633021d62bcd3`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `019dbfeab60d6648dd33e498611b51d6b077a722fa0365e4c0345f3c1346d532`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `7ef83a5199415d4379b5818a6bc73cab6adf6fbcae21efd3a4dcbbec8970b877`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `9edf6e7c07100842f7881d67f41bdd5690eae48b2912475485151311310e53ca`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `9c9d2eaedd893036abb7fe929844e8ecc07354e6ce07c602631f31f1e7a0bc80`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `3edef92ff858087d76ba850e4845570a8be0ebe966b470eb3671154ac3671e95`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d2a6cf83d276d7f66aaa8c994d9593f8c0ca8f5974f27f0fe1975b729f5b5362`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `bd3ed41792be4e0dadaf0c367575c411c5b54e701c0945636f9ed0d93bd44f59`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `09a6807de1bcc9917ec3d359dfa03e3abf11cbf9e4f44c68f54ea7b20b6f6a89`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `39a0a654173087b974b4f560771cac53a7af9ce2f93a0a9b36418623b1eba5ee`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `169ffab7203ac46a23960d1e5462a20bd373691c17bcbfbe20c28beb80d812e2`.

The independent reviewer confirmed unchanged reviewed evidence and passing integrated comparisons and controls before computing this digest. The preceding digest was `fe9f552082e034b53f109418c64b9d19e5d098e03852d34033949252f025595b`.

The independent reviewer checked the added multi-fixture overlay support and confirmed the integrated replay before computing this digest. The preceding digest was `ca59ba4332c71d420b929fee5a3086eca07df4ff66167bfc9e2c812f9f2c8657`.

The independent reviewer confirmed matching evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `2f038825f211bd3ddfd115e6657237ae36c2905aad3a12366ec9fb6e3acfc05d`.

On 2026-11-26, a Codex reviewer who did not author the model checked the source correspondence and differential oracle. The model follows the nested Go map assignment and captures the panic on an unavailable row. The theorem distinguishes the selected destination from any other lookup. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/internal/dag/parse.go#L71-L73)

Pinned Go and Lean agreed on 492 representative map states on Go 1.27.0, darwin/arm64. A false destination becomes true while a neighboring false destination stays false. A mutant that leaves the old destination value fails. [Reviewer program](../../../../difftest/internal/dag/review/main.go) · [Mutation fixtures](../../../../difftest/internal/dag/review/testdata/review_test.go)

```sh
make verify TARGET=internal/dag
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/internal/dag/review
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `c7a6c47208ab2ef2536fb423e3b94006feeb9dcdf044152816166f39ff0b9a9d`.
