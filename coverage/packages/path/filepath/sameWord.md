# Independent review of `path/filepath.sameWord`

**Verdict: FAITHFUL**

## Current revalidation

The model separates Unix byte equality from Windows simple folding and preserves decoding behavior for malformed bytes. Windows comparison is modeled locally. The pinned Go 1.27.0 darwin/arm64 target comparison and reviewer controls passed within the registered scope.

Evidence SHA-256: `d931fde3b873d48bc9d923e0bf37c81d782bce1742171126ed1413634d69618d`

Previous evidence digest `d63a89db4f559eaea33b20dccf8cefe95df53a9e838291d00a56fff8c6380374`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `dd764d47a82ae3610af1ed8dd7a7b0ca5c3a8bb70df68cb8e3dfce80a0c07a24`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `a9bbdb3656deed511713d9d0a50d7c787933156f2bfb8cdee18d477c3643ec04`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `cd30d7d0cd727129150d505a08b65d0501caded797db2abb49df7c3cc2dd24a2`.

## Independent review, 2026-11-28

Go uses exact equality on Unix and Plan 9 and strings.EqualFold on Windows. Lean preserves that selection, including simple folding across malformed bytes rather than normalizing separators. The direct native overlay checked 528 boundaries and 60,000 sampled pairs. The modeled controls reject raw equality, lowercasing as a substitute for folding, and slash normalization with seven, two and one failures.

The registered differential and reviewer control passed on Go 1.27.0, darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The alternate platform cases use the recorded model or portable oracle profiles.

The preceding evidence digest was `6b655baa71dfdc34c8b1eaa9d7bbd12f74f26f7b7a2b53d084abe3ff5ef1479a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2208e97e2e045be3db1c117a5657ff1dbaef08f3a26652e85af6af6bd9cd96fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efe049a0129dcb2c39b55cb64b1e855ad73e485d8d0f93dfb242b9794548055d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b180f4ac984fc76e5f5b9f5e66bddbed6018f9f66191b562e1855735070b877`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82ebed1365f6fc68e8a6e3b53e359e0910c53dcf50b9f3ad345c0c7bdd0854e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36873235730b9bd4b525f5060905cce988f5df7bf4bdc0a2dbbebda3a1f5b17a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37d5d3db847d879c9eaa246547f13523f2a1bb4c1212702295c9871ba75a6745`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `befd9143528260634b458e1b1ae8c3d89d354e06fa7036ea76d0866fadc198b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2432df351756476f79f0205de7af8a99457efedd729f48fd7765d24c1465ffbe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8848f208100d64b63b39bd317aa9fc78fc93732d1552964bc2f9f5acc6dcaab8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4279eaec29e9954769d5c71df26868822bfa92644f10099a51891ceac8ff8ee3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8deaccfb708330e782f72c8c2aa9bb81b4b9abdaabe143dd62cdd17a142b4bb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f38e3a9d7993396a99e94799b4f4aa21fed30e17526fe0455b0543f06ae80513`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a27edbdc10ecd5f45a1e391f4a3ef003dc9b8be8d70209946085235496d8e55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b87cbdf09ca9d957ae0e4b1eb703b9f224a7757336d201063983541b43189fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c14758def0d5a507fc7c43dd474f16c1a1495e0daf02a3e75c2508e45cb8eb01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `792200f7011a50fe07a5d9d025483bfe01462777249a4a35626d8d289876a082`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96fd7b37fa7397b25ecd2c5bd5a27f3bb2169e97a28f15d1d66d18ceb806c3f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8faf0f57913789b7386bac7659c076401339ceff7bfd73ddfc7caa1e79d5ca8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce36d799b2d9f8e2644a5af7889076b35943768aff8c403dfeb90b0efcbcba19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52fd97cfdbc3b6d7af43bc13948622e26b30dc6a4e284972b068db9ceb294044`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cf455976821d1e43ab0c95ba7fda566f05aba0c3bfdbfe5499e51fcfb4baed1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3b2b49676b9c691b95ccea10f95068dc91ecab2a03a32ccd50986fd3ee36440`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `369756a84e7649421ada01317e5c18c6de9774937689e5ac37d9af604294f488`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75b465f1cb2f0cafd10880124d02576e41efd04132b3a7a695a2595ecf241065`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4687afe2a8370a17de38e7d95139078f12d6ef71472609bb769bf47263d1141a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a3e1c26c250fa79bd392ba97a49f0ef284b08df5e868c7d1d5a51b19df18425`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a94640654658d8cf141dd2f83a373a65d8d20fd776026eb130779373d47af0af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2891a556b19cf0c966b5dcd298022168c6c4ec00746c6b0264a04013a8da52a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `427a6e6ff03d26467bd0d814f13eccba270cf7a6c3b6badc5afdb0c8e009e8ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6865fbd593062d703e25f8d5930ee254f3e12a30fcb540898fbe4bef88a2bba7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f3060543d1e511590149bfaf4b0992a7cc184d1989f50f273e27b53bf025d2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51fc9b7d383840d630c9a661a38d129a1afcc9d2e4586b3ac305c352ed29c803`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc10598d8e53547b814fd26baa6da7c9389489427286c888fccfc532fbe30588`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50393e6f6ebf6540a11d7770e1bb23374de38e209a3338aa13a278c53f0d4a0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed9e287a97f36dfb45a03e0a424027e39253dd29e98f748f152f84a383f43eed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38f564bb1e94b3a87fff2ee2f88af19e4c3ecce5db5669ec4ad2c6dfa2cd3b92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f81ccd20e079e763c76cc8e6d4bc9a9968c9a804bb97068e96c23d6c3b91c853`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f506e06148223d3b477aedd55d1ee2794bbc0984d143fa93c0b9d5b14bb10cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f10d02437cd254a1eda63285ae36746c88dc87ecb5cd49c28ff5adcb813bc3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2b4abd4aba9ecf72e6ec199b1f3db992616299b0b95d188411bde2b16a87567`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4055593215ea9d135994da3dd5eda586df492c7d863033e29db97b551c8de408`.

Pinned Go 1.27.0 uses byte equality on Unix and Plan 9, and delegates
to strings.EqualFold on Windows. The Lean wrapper selects the same
byte equality or checked Unicode simple-fold function. It keeps raw
separator and component bytes and does not apply cleaning, canonical
composition or multicharacter folding.

The author comparison checks 528 boundaries and 60,000 samples with
seeds 17, 2718 and 65537. The independent control passed 16 fixed
direct private Go and dual-profile Lean fixtures. Cases include long
s, Greek final sigma, Kelvin sign, German sharp s, unequal composed
and decomposed strings, separator and dot-component differences,
embedded NUL and both one- and two-byte malformed strings. Raw equality
in the Windows profile failed seven, lowercase equality failed two,
and slash replacement before comparison failed one. Native Go ran
on darwin/arm64. Windows and Plan 9 were checked by source inspection,
fixed semantics and Lean; native Windows and Plan 9 runs remain open.

Run the installed control from the repository root with
`GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/path/filepath/same-word/review`
after building the model executable.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
