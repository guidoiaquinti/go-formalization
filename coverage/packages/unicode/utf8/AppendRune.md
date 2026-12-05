# Independent review of `unicode/utf8.AppendRune`

**Verdict: FAITHFUL**

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. All 19 comparisons and 17 controls passed. RuneStart exhausted all byte inputs. The word check compares both Lean widths and executes the eight-byte Go path on this host.

Evidence SHA-256: `3120a49b8574683cf5aa2ee941a8db203b7e83d697924acae769c16359e79421`


## Independent replay

The Go ASCII fast path appends one byte. Its delegated switch appends each valid scalar by width and replaces invalid inputs with U+FFFD. The Lean prefix and suffix theorem captures the returned bytes, with base-64 arithmetic for continuation byte payloads. Nine fixtures passed at both tested capacities. Dropping the prefix failed seven fixtures, and skipping invalid runes failed three. Allocation and aliasing remain outside the claim. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/unicode/utf8/utf8.go#L410) · [Lean model](../../../../lean/GoLean/Unicode/Utf8/AppendRune.lean)

The comparison passed 340 boundary cases and 60,000 cases across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. The registered reviewer control passed. [Comparison](../../../../difftest/unicode/utf8/append-rune/check.go) · [Reviewer control](../../../../coverage/packages/unicode/utf8/controls/AppendRune/main.go)

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed for this declaration. The control rejected its altered behavior. The registered model and evidence continue to support the scoped claim.

[Model](../../../../lean/GoLean/Unicode/Utf8/AppendRune.lean) · [Comparison](../../../../difftest/unicode/utf8/append-rune/check.go)

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `955bf8d7a49c9bece1b6409a3a02b994ef5904b832a0c8b1a3a61c4917184b6b`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `338b25023efaa4c4a181631046ce59f4b2966a85055ca4d2afc23670cd0fb0d0`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `d66591f5e23f48ca3ae4cba18035d2eca222802625ef5a57d4f6699a9d886183`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 19 differential drivers covering 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `9617cfa4525bc99b3fdc6958b44f6866e6d4e13c6df05a6fd125b75df9888622`.

## Independent review, 2026-11-28

Go special-cases ASCII and otherwise appends the selected payload or replacement bytes. Lean's scalar encoder represents these byte contents. The theorem identifies both the untouched prefix and exact appended bytes. The capacity-varied controls reject dropping the prefix (7 of 9) and skipping invalid runes (3 of 9).

The normalized replay on Go 1.27.0, darwin/arm64 passed 19 differentials covering 20 entries and 17 reviewer controls. The comparison exercised 340 boundary cases and 60,000 sampled cases with seeds 17, 2718 and 65537.

The preceding evidence digest was `88ffdade3062739e40c0a26dabb41256e8abbb7087d77a686b8da51ce0d128ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35603be4137a29352b6005794c834000b83ed11d168fdd23b62e2b6d805b9928`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d0c18e57ddbcefd830ef3af27d1f695e58d7b815cfec864ca7aa31878a0d3cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa70408f97d6d833fc27174bf6db6e0774c27fee30ffa721df4f510362e2a66a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18654bff51c9b10c0e7e0bfa238bc88f15ab53d08703bcaf807797f3c019ee17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8072e9b137cd824dd0a3e7636721ec22255fea6edf19e876629a52edb0172ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f772f1abf5684a4e91d1c64827f4d2e137635c588d2fa9a72480cfc3e55b8c43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a2ace1e7c10b84147006cce554987745a69ec9012569df33681946f236aab83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a95180fd435e296859a9011324b17c258814c907070c961019fc47a08264033a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ed52fe98b43873a4ceebdb212a5477b5af09f9ae38c296dc2755b136250e2a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `936d1fe052b0c65429eaf548268f6fa338f14296dd5ab1b729c9b3bb15eb988f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `224cb841c4fad9bcca2ff14e007454bcba4084629f6fae7077d29947ee244acd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `889f516b9d936905d60ef81cded1ba56b941f20a0aac222e7871f9120328b91d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f179f363398d75402a87e63875f77adbb602b19d1be3dee75babdd91f944c88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91cc211768cdb00afabc7e6320c41371ee2490d25155027529313089cd7e1a53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ac85059b17f392d2f8fcc715e02ba257404ca92be10289dbfd4116321048a9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e11372585b6ca8cd7ad2a4c56c99dde40175ead4049c552ea78c52c0551fd1e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70313934ae987203fc1cb069071acdb6892df752ec7fa2bd9556b9fd1c61ad6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9157e7b438dac5ec92abce9446e8a5ab4a3f613d8b658187cb7b9f4d4ba42d67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99da7c69e1dcce92365960e4e1e7dbc289e925482d566fcbc6e49b643b00c703`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d8d240eac6ef19c77beef89213712dd39b9453a2892e13151f1e1d4487d1eb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a24a8b1952874709e4c8d27a57f9f15548378500fd53e1117dd52579ca4f6ab7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81e886416def56d16dabdf408b85a6987862f6686dc170a6d9d208cdb57d6dba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e09528bde5f38962ee898a2e32192cf23722c1d6e8cecae6555f6ea8f8aef1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc536c66d95c10a02e55bf24fa74399574707cfe2c25892230f4e9b9092851dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd4c57d4990aa8a6045297f239bc22e1a3444f15f080cd29efb73b68154fa6bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51c18bd59d3785995c7f409263122c89c71db2063206e06a1ce236ab5e5cde11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `709f071c83212df937c6d7af311eac1f1863aa23e0d094f3d00f01d0b481e5f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45f1be14c085da92eee210b4f722085cdc54cedaf6b9c82a5c6c72cbcdee2161`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a487f0bef24a844eb8a18560dd38374591bd6c0cd15799f87b19e0f86f57fd28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83932e632ae03410ed03247e9a91f680c079d81372c6da46ef606aed9252d2fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83d5544ce2e6b95b9608a1bf01ed793bc68f6c7037880eaac680fddd77640690`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa09095dd36e4d7839a319d92d4cc15605751a30c5713b52c24e7dd53bf7df91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb045038d66a8922bba378e1b4ea3eee6acefde2e1960ba3f8b81595a443b174`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bf42a0b6c7590d087a26e0e4c19fff8410f3ec6420418cb3da5e3674ad35535`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8b7bf8bc05ff79638d363ffc6be9da9d6b264bfc43bbb3fa558c98424dc3d76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8eac9c061d0e3d6f5379169b20a99103abcce8c4b666b7b3ae4a73a39441238`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d8ebb126f94d11fcfe4eb2338f80bcf2fd5dd262086220ce4c3ceb36626e583`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e0c2c31866974e4f162372e4c7384519382777116da675fe7550314e9da25a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6135c944f743ff89ad92d1ba3bd9f44670460ae489d4f89d4b921da7c8bc22c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4989ba61ca8dcc14b17da4e57e1ba7bd28c125606859f99d7a549a4ff20849a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `385955879f4ee2f6593bc9a50c98d2e5cefd68cfe3a5e6c88238e5358d74e993`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8338184c1f1b10d65e6d5a1fd940eaa9cf3d5d927f392976daf51da45e94292a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b8e76ec81adb3d7ca4ff7c48f6a42eb29dfe2882e77b087ae0c8d3a6a687a3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `460e417877773ca1a7d07a119f8bf5cc9e17efc7ab643822beb98a34f9ac72f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38f3b50d02f6b9f8352d4a9b61417278dff057063f3c2e64801218c1f3cb1273`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3698d9c423c9e211158ec207cebaeb2cf110c80696b1efc9313d01da98b1685a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36be88d9e8552a5e288bb1bf78310055f10c28cf3ff49cc0428be63de416dce5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7fe4b907c382223f4e42e07d3a27123286bccd9630ab7703793324fc3d8d07a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4936d0764210ba7b00a0107b05a01de5b154de54f48c1f259aba0acadb87f4d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e73020794c7d00ae9f181349b13ca74709e9706096bd025540d8c8392940d24f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e184f8369518f9185db6e19965a951822d499617bf1df26a5d9261b0409efece`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94273ebbf4e2c9692d5e8e057a85c33a068b5bbc6aa1b08376a81784ee7117af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `791572c76b294784e08266a633dff0a850f1a67460ef5f8ca1b9c75e3f5c3ec5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb3004e26ee86464cbc95ab8fb675d186ac7802cec87063c328aa5a66d13e349`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b615ccfb285d811582f017594c090679b8e7a146a3fcf8d82da541373bbc6f86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90f5ca70e962ccf69a77d8acba4eeff2ccfdb182f5b80b2efef1834377b1e78b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `333a4a4065ffa44c28ceb8f61de25067559fe68d5dbf7e43ea05129685b1620a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac3c884500c0bdb69eb6c01224317e49dea5c2a6638c661a7ea6baa70c8d33d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `847192833ccaa5ac260f6aa6031633360fc5d3714aa94b82b0cc778a02d8635a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1c9f502af44df084bcb25935885da26752561645098e6d70dd4598b919bdecf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10ad4ec254b45dcda50cdcea8761dd8be4fad2a59af8777ba2d6a19e40fba26a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b2d2bf91568f90f2e5b3d4874dedf51965a68d149535d136b6f1c80ae3008cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8300d538106cf4412864a8aa9e6900e7d3453c379b3fc0dc19b67bd302cd731`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04ba1011b5ce7940a1b1330f1380f932f24771645023d3f425203f3343ef10f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f304f591c6e6e31781d94f1f7dad6297d7d8338ed86fa0d2d4cd83549fc621c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4d670d18dcb67aa341d98181bf367e1199b0f2ed1954903aa1b2d4b459c6358`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1b7bd2b47680dfd67a0662d8c6eb3bb116577251aa1f5dfd4c0c09ad87071fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b884a715b8ece4c7bf29e55baeb0d239009963c03f19be1aecce2648a2395b58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `844f0b5c1d62573b0d3811ff1a98f8154a8f7869847cd17f2533f3af9d5f97ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4ae17c1acb6339783551f425c3a84d2008b39fda0808f6b8fd2f64df1454138`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6adff38729bcf9f3927cf768889fded1ea5dde60f54ff411e87fd0087317195`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `788431138b46558316ee861d4104996dfc7bbcee26e6b76d1caca2f4642d1df7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ce3561e7a9ee6848b3e3602c85b4902436878a690f2297ee26150712be2c978`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `733a3a1c7909e0256c39a8e9e5d6e8710516f658fec1872c7c3bbba5e9729d04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `283c0ba00cbcb362decb8fdfd345969dd6a70499684994b8ffd1f79a1b889bc7`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0a02522dab9dda9bc9f4986c3b2a0df3d800e30e5598ed30f83070fcd1b090c2`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b5f114efd1f90ecf2cdf7b1e2810e06a607a7618a0a2d4652380e124a9440816`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ba989f197cfd9be04fa9903ff61cc5cec6cc220595e6cbe5a82b6426caccb333`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1f6f89811491b9e993f7f0e949414e7eb5d32786167c95c62e02a7253d047686`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a3248eec873279ba2a53876dd38c3c994b69558cbed720431181be3ee9456d13`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f84706c917ea5527b1176c1b6d2029ffe0d465df49fcf7c261b9f881823a7581`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `28230860217f3bd07d46d4db91a2fcddcff8bb5ae3c62d1af8609288d58354a1`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d75a7d2af71d5dff41442ff0ab0c0828b53911b8427005b3ef6e00ca8fd8108f`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7c0a875b88fe0a20eab2c740f357f0892ed961fb0619090bcd3464459b99cd88`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `be7a7f4e5d50885d44334e7a0c169f362ad8035aaefe39dc1e78e98391d130a2`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8fba401b7af6b4ab178f7e421727b443a6245df7ee9c9c1c9f4a7789434eb102`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2d168dcdf8987c72504a5ca9211ff96c38017ef9c59fa653dd91853e4d27fc93`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1ebf51cbe392fa9a335cdd61c00234ec1c339c829cb8dedb382ddd26c6ce945a`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6376b5c6afb583a50ba3f58c845e0de595761f2342c9f1a49eafba5b554f73af`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e350687d4067d24f6f75df29a830bd2d0d1a8a45ace6c202405bc946047bead3`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bc2bea6737455d3ae31a6c6ea0cd94514aba8d581531d78cc80bf93da18bcc83`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2335dd355ee9514834f025186ab01742c8b42e922ba9d8a1d68300b446c77fe9`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `415ef3ec5ff8d6257b88710628738f070a6f7de22eb4d956855c30ae690a0558`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `91b84a9e5de63434fba322bdcf29aeffbe452e96ae23213bf4b04fc22ab48706`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `849023b5dc1cf4704ec3604ad001986962f9dc19cee74669e461137b601229a5`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a74d838f60f0cb2dee1b06ab97dab6d75c0695ee94dc16fe0a487f5649e9d758`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `738283d4ae33335bdd75e8b6d12612d02596788a07e74ede80e12aebafba762b`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6b49305db5c7e02ffb4b0bf9d109bb7b9f7581c20de5bf270a5b159cee5df742`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fa3875e3cfdaa4139471b197cd8db349d3ac82b1e4d698db56da3cbf2de74871`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5e5314625e50cfe12b9631cebeb0764a7ef4b698b867ab1cb3ea1484f300ec13`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `df63ef9590e46fb91cd3fe31fa7f84231522c60ac62a97ba1d8dd1eeb095c304`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e6ae1a7d06e1f25f986007b8de51b235095e1fa9de7bf4c7ed35ddc6090a0ea9`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `321a975f9ecbd135a231f84369e3f0aae2c0425e7345de233881a2fb8e857d86`.

The pinned source appends ASCII directly and chooses the appropriate UTF-8 payload width for other scalars. Negative values, surrogates, and values beyond U+10FFFF produce the UTF-8 bytes of U+FFFD. The Lean theorem proves prefix preservation and the exact modeled suffix. The comparison checks both against the language's rune-to-string conversion. Allocation and aliasing are outside the claim. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/unicode/utf8/utf8.go#L407-L430)

The comparison called Go's AppendRune directly. Go and Lean agreed with the oracle on 340 boundary cases and 60,000 samples with seeds 17, 2718, and 65537 on darwin/arm64. The boundaries cross scalar classes with nil, empty, and nonempty byte prefixes and multiple spare capacities. Run `go run difftest/unicode/utf8/append-rune/check.go` after building the registered Lean executable.

The independent control passed nine literal fixtures at both tested destination capacities. Dropping the prefix failed seven fixtures and skipping invalid runes failed three. Run `go run coverage/packages/unicode/utf8/controls/AppendRune/main.go`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `2ec2fcc00cfe35726cfdbf4abb22c2c589a3b0be2bce3d8efb8b4ac2aeba8e9f`.
