# Independent review of `unicode/utf8.DecodeRuneInString`

**Verdict: FAITHFUL**

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. All 19 comparisons and 17 controls passed. RuneStart exhausted all byte inputs. The word check compares both Lean widths and executes the eight-byte Go path on this host.

Evidence SHA-256: `9addc0ccf4fbd1db730b2f13beb0b236d5da41218e6083a505f2d8ef67494427`


## Current independent review

The width classifier reproduces the pinned lead and continuation ranges, including the restricted first continuation bounds for E0, ED, F0, and F4. The branch theorems distinguish empty, ASCII, rejected and each multibyte width, and reconstruct the scalar with the same payload bits. All 12 controls passed. Treating truncation as empty failed one and ignoring the final payload failed five.

The comparison passed 65,809 boundary cases and 20,000 each from seeds 17, 2718, and 65537 on Go 1.27.0 darwin/arm64. The registered control passed in the same scoped run via `make diff TARGET=unicode/utf8 PACKAGE=unicode/utf8 SYMBOL=DecodeRuneInString`. [Model](../../../../lean/GoLean/Unicode/Utf8/DecodeRuneInString.lean) · [Comparison](../../../../difftest/unicode/utf8/decode-rune-in-string/check.go) · [Reviewer control](controls/DecodeRuneInString/main.go)

Previous evidence digest `fd8ea8d3694fefaefa788c4b134b3e658c1de4fb2631da47d8f332103d498aaa`.


## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed for this declaration. The control rejected its altered behavior. The registered model and evidence continue to support the scoped claim.

[Model](../../../../lean/GoLean/Unicode/Utf8/DecodeRuneInString.lean) · [Comparison](../../../../difftest/unicode/utf8/decode-rune-in-string/check.go)

Previous evidence digest `2c6c81b95d5fb2321a7bda7397be3e03087180d3b23b92d464e30e509e238a52`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `d0fea64312b7df60c7973fdcc972d4b8fab58ef032f0da325bfdf398108af7c0`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `540b39de918aa241802546f0b8c581ab5a2562856fbfb719572431dced0eafba`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `9a66be24a732ded57d99ff605e57ce2d059db22dc069dfa30d3f3f4b61bdab92`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 19 differential drivers covering 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `f44708cf7ee2b5355f9a4b8a77a9fd20b5fe6165c6e01ce308661d860c1f5bdb`.

## Independent review, 2026-11-28

Go's first-byte ASCII branch and size and continuation checks select the empty, malformed or accepted width. Lean's base-64 payload reconstruction uses the same masked payload bits. The branch theorems are conditional on classifier results and the independent oracle checks classifier and scalar jointly. The controls reject treating truncation as empty (1 of 12), collapsing valid replacement (1 of 12), and ignoring the final payload (5 of 12).

The normalized replay on Go 1.27.0, darwin/arm64 passed 19 differentials covering 20 entries and 17 reviewer controls. The comparison exercised 65,809 boundary cases and 60,000 sampled cases with seeds 17, 2718 and 65537.

The preceding evidence digest was `ec6d1d767bdb48f7a75ee7706dbd08f371d52f5933f3e49c926c1aef3065f138`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d93c078375e70d3d821339c86dcc06388e37a94eef909f01d51ec579fbd350d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `824ab99852bc57fd41d3f83433965cb1c3f4fccc7d87bb5ff5f7acc1a6dc1e9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8191b83398be1727cc037b71d7b5045bce3f11c5d6fe8b8becfbc845558bf3eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `153ab2febe33fa3fc81980aeffe3f1ff21b98d9cdb603c5c79d4d92c6bf819bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `720044928d06a64f90804b03a3fb253ce1bc5dfeded532075ffadd46067819b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2e9dfa900de804264d4808e5132d6669bfd0d66b4d1fa2fc68897fc3f719125`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fcbeee6842d68e2065292768b898a1b939bc7666433f7574699c0b6fd4794fa7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ced9d2b3cbdd8ee504599566b00005b8e9587a34865040a1fd5da0b6678c32fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2dd449c986112b9f94b9a14d2a0ecca6796ab28439fe4aaa780b02ae35a076f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef2986b9a332e1f2f930081e5c7d89a00a38c0bf5b90adaf1879d9fb84019937`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df517bfdd725c8a1a101439a831f2eec8eb1e91dbbed7c904bff6713adf23a78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f83d214f9ab9664248fa979cff95f540ec45e801b83d0fd385b5fc84bf2da6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01a6ae7042c4c6c6e032241d19d12a52e6037cfe695d72e0875ba51551a3c075`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fcf8df1bfe5d9a893fd8eef1dfb2115113021c1c768049378ffb15be300a0ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `205404cd4d123c229beffc7128a129b2f5a5a6c6a69d16c379b005dfe234545c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d835b3f97c71f5b6e12b81ef6399fd7f0f1c7ecdcdda0e012fe891d1dc45666b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd1e60aa50bfbd1b7ded2232db87ba071f6db0904c612d183f50071a33608557`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c42e6085d8c04a7c167b9af9e327b03755d0683253678b92a2ba78f058eabeb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84c8e704bdf83766aabea830bc28ed0d03f8694caab2407740c8d3fcc0d81fc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `036ec8e93fe09e12db91a3ff9a9a79aab286e83da2eeb8c9d3300609533ec8b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00692634b2e8c5a1aa3fd4464a95455e19a4c0acb3df8205dbc6a9d654422c4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7517f63202488ea44cd669c5856d6023d51dab0fce7b0ed6a9589be54d743e14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f210edb32bb4e838ee289d972ed83b6a7cf13afb76df57e3c6f4b90f77e086cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15e3f878f123ac13158c04447d46f580e93a7f5012edfebbdfc3b61a8f0875da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0e36006cc2668d4ca85665f582f7d9a3c2354cdd002ce69133cd43a7dbb3711`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aabf9bf91be0104340297e7f9a69515634c54fdfe51917083bf5260735c22f7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46414174aff5ef12b264fdce17107c84d31e5c214815e1b772957575d3052cfe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9268a122632e701457848036d6dd7c162d8efdaf8ce99dbbaf2707f4b8fc8c39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01936996af1e8de6d6e7adaa8cae78ee027034b1631d4a4a33c375521ddc5a78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b01575288c68752bef4829cd4a36a6f1795cfd9d961550900538b7a8f4957a6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d356ad0c2dce0649e9419cf906484b1bbd9bbc2581d31361f728d91e182a4e45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31b120fdbe629fa67777112d814d5ae2dfe116dec77520235f3e3e8b1e977b37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3978d36fe010c5dc4e67684ca034e3164b68251d396dcf1e6f738117864dc118`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8de42255a89ef83425ff2ed274ee409ce5af8f7031bf62a1473260fdd533f9ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `173e2f98847ed440a4108cf8f63b486a324b5cac1ab352cabc557ec461141b0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `640a055e184dd9aa50613ddb3c2e7b4d1f4da678aaeea0267e5f841c704e4e2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0c67c6133cf41d1acb16e9bdfbcfd3ec4e4f623901f1b5a072b20324ed92bf1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ab7590181c6b40b3eef752e55a005fd0a9f1be68ee9d2667c8535a2c3e3914c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d70108bbd6ffd7388e71e778ea820be72068cf9f0f9f71c11b3561710dd8d43c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `345ac53842515aa133c99ca1b9b877f37cdfcba32d475703e7dd8382d75b227c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad906ca4f8f83a976630d82ba127b79edf0f3aac8f39c982d6002d6217807e90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1959e05a8a274e22091c04849ecac0c99be435bdfb0c46958bf7d3e407e0f79d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0352a66c8fabc7ba4637d6b9db6c25045a5d40641b7e3f10532d1db4ba4f4f9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `266325c3ce014a5ac6d38a32a9f0307c7d22fd954496de5360c5c0d77cec5ab2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f065ffdc2d41d4e841f0041ad8813176cce05295af1c808f8f5182797f28023`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b537568103f2f3510d4d8cacc81452c7d89a04810b6415a99ff8cf2a8af5189`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fd0675082f16c4a6c5744db5f70b7ea1f2afc4afc1080041c2b3269c70d5b9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f190d19bb4e26e359855fff858c215d5f1257116c76ca1f7e7b77b4284eaf657`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a0d73227874f779bcce665798a1206c708170f3ffa57ec50c91cad01f68b019`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `427d93fb8ae077186ed4ab495aaafeab02e7375c028932b30d97ba5553062736`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e8b25cd118d345dec94c1d26fc298241fb8aa3ed1d95cd9178bf2160909efe3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ba95cefc394e4f2d4b323df13d59abcc7a47e4593dd887fd61d5fa0edc28f08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5e287c97ef8280df1b1a3a036e4419d1c41a422c5f497dd8b136794fec5dacc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce5cfd0e1efdffa8f69439d9a206af6f67dbcdad7bdf7dd1844bc72990c03aad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `554874478b29420099f372f72723f3e7f3f07cdf87b48284d201834e1062c09e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61c9cfd042ddabac1337b7788a1203d66009527d7b232a864166aa2084326a07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29713f23d3444fb7ad9aa873f5016092fa75e49c0be469fe98b67b105cd96806`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fea95e62aab0cbab755782079363db2530e714c349bef6dcc0acc383c78a626`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `254b3ac2ea7cd59fa8fc041a13173bfbdf45a61f84db0de13cb38febb82fa974`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9dc9c2e75f257af5955676f0f4607ed8e9c0d6870414c76f4fb758ea2bc2c5c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cb86bb55afa0d580b142d40f1d917de6b22984e05a7297de8de43fa9cad58b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a5615809c3f2553bf640f327f8a4dd4e28d3260c57890dddc6d22405ed122ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c12bf7b198e928066e9216d867c0e7ae0bf575147a1981d2ddbad9df5360067`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28c7f1f9c79775fa2c6e1d953b8aac378f7a5ba549ed433da40a43baa913d680`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60ca1de50284509f27c73752b5a02cd10b7a6708f3aedadc1f191ee17afdd3d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca737bcc6ab1f07885a19535c9dbc51b891071026aa6838a2a5fb2ef64e63fb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b73e0189daa0a24795a5d385fb01cbe9248b786a5bb895aaf802bb5423457259`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ab194d5426de29609052ad3dfdca08933872ce39af366f727e49df889842ac3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d25af3a5afbc580dca2afcae6fadba30f3cb65a68dbd4dc6cb12d4699a111ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e8ffb848528e785c6740e7a185f45599867fd8ff3710dcde42409ed3ab6838b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdee4af3e59d0b4b4bae2a3c357a4eba1596c0080a12e1ab427804b4c9435e2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99006e03c4cf2ed3a70200f2b23105ab213c9309241f9f5763ceeef364e9cd63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f93918e122aa8258b075799f7f6d407acf297ce53c8b6efe6605892ffbdbed08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f495696cc762c7013e770978870246b7a942e14e208346e195b3555d7ab56b58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e65bb45e69d2e4e8abcfada070b43744fd7e1a84e8ec42c26f68c00298822fb`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8026edce5fd45e896bb589a4436bc68ab0efbd9a949f77a2f0c52df85b4301cb`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d139f605da265365d400ffad340b253366f5d2e22546eb28ad2227f005e51d8d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3ad139515a6ad81caa8c53d802bc4b25a04687f5a46543f1902a4b60b48d594f`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `88b989b0b7b3ac7a78eef34bf4e00e7c74c2b7a5a4fa8e721cff1de6b8d84b38`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4b006a56b5e9c12cabbe0d3efafb7aa8420dbe70ed3d7c269598231cb87d4b5c`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `db5389abd3d8e2f0f231d2da690b21b17b8489786ab4bb0e91948011cd3c5d8e`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b65a7af8c0b4183e93ec2a47c4bf0841c5c3e8313c229ee1f00b0a13cdc86a0b`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aaca9bd9b04769ba9d68f9d47e371c667e9527158cc24e0b1d6bf5170922efb2`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c2f070741bf20b87a0f0f0a216eae3cbce8401d4a8ae1b77e1fdb091c98a6e33`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `af96cd706a4919e587dbe5ae6c2f67126acc3915c11f295d77f9a6ed3dd0c70b`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fdc94153e06cc79dbd75d4c476e65906ec1b8901c2ff0259320a558a3c492b7a`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5e2add7ec71369aa7ca4b7995c9a03ea60a4fd216f574a5ce01f0e23ca9f7599`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `02a0a61ac1b76c886da5ab91002e97f274614037c6b2e242273b6017aaa04368`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3b3f26d9f86127524e85d2fb6609117758653be0c650ec50b9074aa5e36cd255`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cc1efa55b52d441de2355f1d5291a96e276bb8c2eb95d07d38a2fc155159c2e3`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `601e28a08156e9ae4bc1bdda0db9fc018383ec9f44e011763cc4fa04261156cd`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `17fbd9a1855d14354ba8537d801223ac6a9e62a0b866eb3781ecb59b82a73764`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `41fae8b6719e988ddb2b806c83278498ef9ef959f917b35298086686c2c1cc13`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d36ae3c0e48d640596808c36618ce7b3eaeda59f597e2f65fff6269519119c32`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5dc8e1cf35616dd41de01ec8220a7cde115657d12d8169ee248a4b886aa471d9`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7ebe7e77730766b7f6c629c25e457d73432b42f6b42c53e1dd7c9d78b976c006`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5832ff3e747ec7d690cfa21fc3ec632e1cbf54577aee5dcbe97d5cb530524642`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `66f36339ac8297c49c03e908d479a1430d47b377780d486c9f748c1f8b7d28b0`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `26c8832012d1efea766f8f280839c0fd3e695c48a1c29d166b1981f9a28e26ec`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8ea5081e764a2cb86d09c3adfab70c72181cd562382dcffe2d82490319d6ce00`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a9a79f23d48aa56d855498a12c672aa9e1419ba56deb8ff90cac131f6803e929`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dd250198e4b314a67f8d8341402bb3379f422f2ac2719a119ac127bef90643f9`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `96419de72a955fba1092e8b8887ef77b7760177aac8be8167bcc2c8f6bd98676`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5f46033a631af400a66d234bc8b34022abeba75459daee2d4e868c4ff5829033`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bf40457d109f4e862d569321c14108b2f78cab5c6179876bf8cda3a4989ce24b`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1d8056ab848731a45a8cc6f6f0519fc2c6264743a37e9ae8ff5ade2e7668ca6e`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ec2fea13149961c0c2ad7e59c393295e415f93b95bf266766b968cd284433ba5`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8ce96c0181e2c9f7b16db3160c33151354e6473a166765029b03a7ba30d65410`.

Go returns ASCII directly and otherwise checks the lead byte, available width, and continuation byte ranges before assembling the payload. The Lean model uses the acceptance classifier to choose the width and combines the corresponding payload bits. Its theorems cover the empty and ASCII paths, a rejected non-ASCII lead, and accepted widths two through four conditional on the classifier. The differential comparison checks classifier agreement against an oracle that accumulates a scalar and rejects overlong forms, surrogates, and values above U+10FFFF. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/unicode/utf8/utf8.go#L219-L266) · [Lean model](../../../../lean/GoLean/Unicode/Utf8/DecodeRuneInString.lean)

On Go 1.27.0 darwin/arm64, the direct string call and Lean agreed with the independent oracle on 65,809 boundaries and 60,000 samples with seeds 17, 2718, and 65537. Boundaries include every singleton and two-byte string and 15 selected additional inputs. The two empty byte slices both convert to the empty Go string. The check compares both scalar and byte count. [Differential comparison](../../../../difftest/unicode/utf8/decode-rune-in-string/check.go)

Go passed all 12 independent fixtures. Treating a truncated sequence as empty failed one, treating the valid replacement character as a malformed byte failed one, and discarding the final payload bits failed five. [Reviewer control](controls/DecodeRuneInString/main.go)

```sh
make verify TARGET=unicode/utf8
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/unicode/utf8/controls/DecodeRuneInString/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
