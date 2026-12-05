# Independent review of `math/bits.Reverse8`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The theorem maps each bit to the opposite position. The native control checks one-hot inputs and distinguishes byte-only reversal.

Evidence SHA-256: `b60df3064fad673b3da8bbde29e70642d6bbccf60bd5cf0acefbd5b470589b19`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/Reversal.lean) · [Comparison](../../../../difftest/math/bits/reverse8/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `d094f34bd8898918889a6b095998f7ca3470508aa88052bcde5224f04cc5d1b4`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `dbbe96f000445bb6d943c4c9b46f93e4d60dd6400c364bc818bca5741b89d4cd`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `659ecc84819eee1666ff283f7ed9f47c05238a5e8bda534a62b804e54a77e8c7`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `824cc2b26a3e42412deac76f2e508fffddb52ebaf9ce5f9f2d87f12989d9a8a9`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `070c22123b3e264b186f5da6ec280425c52ef1fe12437ee7218e6a6413c91e7f`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `2346b8c7197216ecd60c6c58baf729326a8aac2d2321e22b13340be75269bf2b`.

## Independent review, 2026-11-28

Go reads the generated table. Its generator performs eight iterations, shifting the accumulator left, inserting the current low input bit and shifting the input right. The Lean entry model follows the same accumulator and shift steps. The theorem fixes each output bit to the opposite input bit. The independent Go oracle sets each output bit from that exact source position.

`make diff TARGET=math/bits` passed with Go 1.27.0 on darwin/arm64. Default lowering and source fallback agreed with the oracle on all 256 inputs per mode. Go passed the control's 8 single-bit words. Byte reversal failed all those cases.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `8aea0833e33a42437f07daa2ae8632c203329663a02ba8621436f6e3e952db5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19f7132c927d3f9a106fa06469575263f914e428d9f38bde9ac8b86a20de0668`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d7125ed515d40324c868b2e936f274774a8b7f48b6662a1592a851c56df3a24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ffaebe35b32cb4907171d6efcd63b121400a1aa8cc8a615517ed45555bcd10d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7feb43392e9af2f63cbfffe01b5cc23482505339fe4fa71368a9242be0dbf19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5d0a15bb3d62360cfd48dce957ce85ce03a581d8a2cbecbf82c793720ebbe98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `278e152658989c7baa2e6449e4f6610ea46910c4f6ea64419195cd0cfcabf7c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cba6e4dc44e4645c5a8f23a380ddeb9b767aab039836d67481c856f5916644e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42008e1af400af4be69cb5befea46c4a59e6b83ddd865a0dd4d26659571fdd98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49b566a63aa4f303d408c7fa5aeb0c8838d7e9b1635397bc1a4d03172c7d8bbb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61a7c165a3e1f6fdf1aceb5f4fd3d2af093a239f3fcc9e3797460dcc3570033e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a62ece21eaf52d22700dc8e62c134f12557034937c0a68e57216016ee56e1fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a03714f599725e6e713dc1f20d4e7aeded72cb7cbde84c6267ed702976f21353`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9482d214f7b8d4661ac923a3c05f070f62bce63d59bca52e95e48d74f2d3b4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8f2f021f65d4e3dcc473270822b4a4b68c10f683195fd8a0b4510687f4ddb27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57771a412d06f110b6e3672698a2e173ee8706eae4f4a4ec0ce2e88115a7ae8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a98e820c311e6c1c047fff875faa5266e8ed8eb2fcfe98a333d4dac47f98c09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05d2634534501c3179caeb8bf81f298ec358d77faa5e2cd4522e26ab455ea5af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0586a1a7d9c3014199bce02fdf32c0be9d9bbb8772f0b31756ecd89608a5a8fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd60e756730655a952b454aa7eb32a4b922eb23426722a28adf65fd8b9ce246d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `926de02e5f5f79be6c2a52975a62a85fa7fe4e1a2810cbd3abbc10f24cd06aea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1406a9700927588cd5450b3ed614c0e1b77531295fed7f1158036f66dcd13323`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b838bdb06ee505d932c3388e44baff6027f15f9e2492f03c852af004f0641c90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f797a98cf6c36d5a39768f959581bf5f7c15ec9802260016b32ef242399953ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bdb983749e1672aa30a19d875d97b4deb492239c655a926bdc3276fcff3355a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da011e742486b7c60123ffbdda5f4cf641c8d47903c7973f1f5e14dbb49ebe7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c85376524c4ff874640c2b61dcc17a882c17619a1a221f2be3403df444fa479f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c13b0ec70e6c8aebfc4d2c1d89101bc2bf353024cd0b8f418dccf30821be617d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cbea5a496af168fd828249942d176c95a29c66b899a1bb0d1200a16c8ef7e42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd23ebadce314db49a745eb52eff5650e3163b37cc7bf70ae000acabf0767339`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83b689a64be69c428a8031df33c33be487e5bcc5cfd5f366c3382021898355ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32e8fcc2548ed7709e2afc111db66bcbdbd8d4030afa1ecdcf9d4b17afba18ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b2ed393a252aa8a35631ea520cfe15e85f750ada8085a7083155ffe419dd5d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96cc1166d60c9378be21ae0f9b203e5ef7c2304693f05d38186ab211e8f59e85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a33ef814726d23ac68ce534b02d6754a8318d8c897a728ef137e7a6fbb2504c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ed5f212b56d1630fca8e2c9701fad721f3ce5f12630a8868e3c5126439f86e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c1d1ffee78da04855a2e3a88c5ce69f5b6e6d0a1ffbf6c2797eaf6d4dda1eb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2222b77fafc4bac8f72c85d60c72ede72702c63c0ed383b73e6a060aaa43915e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2715467bfaedd620a9e527458cdfae0c43ce20095c6da0c44c3f6f7518981364`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8afa276442e3a96bb45ccbc79f17c5dac8ab5e8a7bcf9354e4c182953e8b53f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11316f3fd26ea83c54417705c1862bba342e6e8fd280e7474135b0855b04d6f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af3625c6ad8345013965c2abdfd476315b694a7e3688ee1ff003fffa61969049`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d729f8f10d055d6c940582bcfed38428e66f66f1ff80699b6a0550914f17c1d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `348f9fdff14333fbc0c7a046c8240100566164d81d58fe9e15be193198a9cfa5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60d712242cf13b0d371ddb0f32f377de0e6aa82e5c1534d0e20a8fa98bfab2b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acfa441e9a31c1741682c257ce9247465079d403b6014cb5017052e9e3300837`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a66f11c5e8dcf81c896f2e9a8aaa26531d9793eaaba78b42b237ad54e7109ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `099ac002d448228770aa22e24626144dc00db0f0dd2d9154aced45bac3982eb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b61b8e580471023cf9bebb20da9c6066849189f8decafdd85dae61d5c03e32e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1671e8262df4f5016cef84eb73ac4ddbd3a1a25de8a734055c7cb4deaf63ad33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ad67b5b1e27b9a7f6b4c8b1605ca412f478ee2c8f85960f8d23b462b44dbb29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7082778889cfc9e630e2298f78dc52c58ba931267ab34e39ef1d5bdc288ef12b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c26da863b6a66b05556a5a3c540b0e5a7481991af43c669793d3a82ab009c09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c336b4b5d0d36381c05fe5166a7428b59d58a004a11885c7d421aeab7a8f395c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f48c1561784a8acd7baf0e520848f10cd45ddb7a17cc779aca00e890a21503b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8012e3f6d4866f3e930be2cfe43a60cab82fd563ca308f98f9eb008f95daefb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `babf318e563921f62565f82e01d39325d2391674b8af6d2cef37d9684b2ddfd1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0d54068a63b43195007609d6ad2c22288ffbd07dace88f094f04b1d687fd57e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d319dcaa1e1fbddd690e24a49426d8c0a2df1f0fa322a30a4a82ead0c5577dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b13bca43d91f6da7f593c3ef3da7c5df647d98dfbe51997459e2ea356b8836f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b5cb59feca3386b9f2855411811e34e9b4b083ed1aee2c03803c5fd9df8bbed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `355d98c584f988e387eb60cf14aa044bb160af1efd4ad3ef9f5fc3637f881b20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a9c4ef2fc7dc4353b9683ac551133c560de62be7ad6752167050b3175c45494`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78e87aeeb24cd93c4e25292b86b3c5c35edf4b33fa96093d2d368efd541f832c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d21077f85df3c77a06ef3c809ec7cf87705bd4540a02db1af490425715f23f59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84989e509a5521d4ea08ad5a53b066c4f32fab2cfd5f295448f63ff198f07c56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21f6b771523f7b46e3c07e26a6da6a7c9171772e76381bd89e31430aeb0ed41c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0df4c11efb96f427be260f948a801538330f593cd89345cc5e5418f0c8db9b74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e516e1acf41a375eed0d1823467d1ee7b8a160f0fae3396cbb5bd38d8c37b64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1644126243a7f5baeeac35b4c9fc8244a16de738ca40b48c61f4160803986e9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1985ec922cd884069ff810c4c4b738ae3785a4164b700b3b68927b524e2d32f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89c44ceb4449f8dbd9f57f2e853856b40305d273e47b9ac0f86bf3098413becb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4b96472efef65aecdc111e51f2883ec576b7681d2c7410ca1a2f03f9e88109a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05c4045878b5a9958cd2b1d7963f9268771470907fa6c9db8a66e9054ef3ddfc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d3ba1f458369268e01cc84c18ba6eaf4b0e068ee59183c8023683ab7f78001f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5cbf94019a2bae14e17b421111b33c7bb148e55ae2e8cc16aa467aa757e70358`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d8dbc68108d32b29ac36408c30005859fd47690f1ce085c2287f9258a1d2b757`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `967f8aa0f6dbbc34c991c6712bb51943b0d3f382b30ee6fc9105e21f93fff916`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `90f4cce75fffb612cfd1c4bc02426f76cb212bee2888c90b3c002c4fbe05eea6`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `12e0dcf6f34961fb4d87c62845159d865c87ace72973287b3cb12c66f7d5fbdc`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `efaaad8b71100081bf0aac37100b19329656bc2ca400be525acf0dc148fb98cf`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bd1c1b202ae585443a83b2a72afc267fc155b75cc908732236f89a7cd7f95e91`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `30b2b352c7eafe8e2de75b149b922781f3feb374fc1bd0f13379aabce4938d54`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `09f84933dc32f978f738cf29218b44c20bc2cf766121f652c76e4b6bde6e3901`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5dcfa877f09904501a41db61895aba063c64054ca7bb700f137dd36720f0ef6b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8efe13c429411861844d4f8c6e8530c8842931c0f8e99cc17b6367ee41e46e8c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b09bcebd3533d19593e7ccd4323d9f76636bdbdae1177ab756f6252c04534105`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `238fc25fd9f8f621b488454f98ae7951ee4c3e24ab2fcda21ccc284d4c9242cd`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9f29debd6bde4a49e25f7ee8b1166832f4c55b03cf6ed225a32fb1683fb15c59`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7f975619b5fbec121556330db3c63d945188ed06947a20222a61e0d9241c4883`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `11074d5dac57cd6adc538644e4900466042bf6c085b705c55d0c89f7c421906b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9051d26e1c03852348924c7f1d75c786a46f1634cdeffba82da58bc8f6913e81`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `35cf7e3d5dc80bf23601919f2cc8ac445128faa103b144879944267f1ad59f57`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `feea4ed9468494ff10092263ca2ccb5d76ff5f096662bcb32141dea7f94b1bf6`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `916d0d4343e026fa9ef47074896afebc1d55f05c42ff1b77cbac436c2fe26df1`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `19126df33eed13983e220c7586c5ff7dfdde139ddc5c04bb4a34649dab3b83c5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8e6a5d59bbf23e9f1ffff291a7a2e4d6e1ea5657adaa651c12c8a26ca980b0c7`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f209ec47439cc494e3f9ab26acedc7c97355592697b47a242209ecd7770b06e9`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6ad14f24938a6ad7d9216b3036106076f13d4142e8fd751e167c55e9d9419bbf`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a5533d18b68e0b2e4fa3326010add0710629867260f5fc851f8bd7918078f61b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `66945e1aa51703156666c7831a3e95580dc0e74f1b2e804eefdc3f5d83710276`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5ff0e2eb8007fbff1a9bbadeb06610732beff575d998a3023c7b9a149e89a599`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `31488b094d27ad74af23a0f98804e05e5c6ea8943a4fb4da282f8a8b7886376c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `effd216922b7609693572b41fc87272179318b0058eebcfb371d1e96e7154414`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e2ec3faa797b1d75dab7d356666e1740f3422468caee7beed8b3c4256a6617ba`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6ffe51b33bfecae87ea0089659f0f94a26907cea8cd7ea7b0a2ec4a1ebd2d1da`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `894f036e6afca3bd58d4c5afd7e2e0c939f4d8bdddd7ce8420798239e39e5991`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `92ce4e2afabc9aac60d53baf31e1e62af91a891c1d21f1f953cbbc878f22ec6c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5c74af14fdd2e557893346a05ec29bf85bb501a4eaf47683d29e38b8454f94b1`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `94dabdfe5ca77a868a7d2713881e9e845fd55772498f65f2b5c6ff4cfc19abf1`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `102c865a27c317a56d448edfee6c931857832d3cabd7978c97681736a964730b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `85d3c440cdd46bf398f138aae83fd52d96794d579afb625a632d729f90a9095c`.

I checked Go 1.27.0's fallback in `src/math/bits/bits.go` against the Lean model and symbolic bit-position theorem. The source uses the generated byte reversal table, and the Lean model represents its generator by shifting each low bit into the accumulator. Each input bit moves to the mirrored position in the full word. This evidence covers returned words.

I ran `go run difftest/math/bits/reverse8/check.go` on Go 1.27.0, darwin/arm64, and repeated it with `-gcflags=command-line-arguments=-d=ssa/intrinsics/off -gcflags=math/bits=-d=ssa/intrinsics/off`. Both profiles agreed with the reference on all 256 inputs. The compiler flags disable intrinsic lowering in both the driver and the library package.

I ran the shared `go run coverage/packages/math/bits/controls/Reversal/main.go` control in both profiles. This entry point passed every one-bit input. A mutant reversing byte order alone disagreed in all 8 fixtures.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
