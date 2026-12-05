# Independent review of `math.pow`

**Verdict: FAITHFUL**

## Pinned replay

The full `math` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Math/Pow.lean) · [Comparison](../../../difftest/math/pow/check.go)

Evidence SHA-256: `b929670ed7e9dc79db33269d04ccd248051f453d6d6526db2d14dad51b8bdeeb`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d2c13f7cd14ac63e3ae2cdd899af3e4408d0cbb69d3a2ab6421144244a09a6a4`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b7dbab1ccab33e59dc2799aace4e04ef0daebb441a24923fffe3e2d7378f8082`.

I independently replayed 2,116 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 with Lean 4.35.0. The registered control passed, and the scoped evidence matches the isolated files. The previously recorded execution profile and reference limits still apply. Previous digest `4a0ddc079c9e507686ddee2e5238764677a65dcd87a9c5170c8a02c9e7430fc1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1a2a1239bcc8623bdf27ef5376f5c4885ec5cb8f28df7aed6c0f3769562bf32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b486f870b20c2c305846418eae17f64cdaa5e42135c9c1c7a364ac1e53c0582e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `550411fc7c37af9ebb7be22d4dab0f66a42c02eae76c77c5dcf377fa967320a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0883cfd27c064c50c4033320686332513f50cb6d6e6f7a8f2c91095e8eff9964`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a00a2b4af928fa115b41300a44765c4dd765ccf547b8f946c3355e314fde04e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51cdb6c094ca393f26237a6b215e9e66bacb15a28c7431870329c009cbf1bbba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b998a5c0e301afd432e3f5fc9985e95789d7dc1d74e4823fb64bc1d5493f183f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a22040e98b0d91b6ea602bba60419bc139fbc9398c74b46cd2e4cdc7d5306a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b87da75246946c659df328eecd3ffb9e301fd74ad8dfc4e2090cbd925b331b84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60c1005771df744843bf948a37588c21d0d1cfe5ebbeb325c56f4469997c78cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5299b1b186dd321e7eeeaa289172187d52a6c83a2a41417ec82fb502dcb100f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdeb66b2c12b1dca928d4cc74054061388706f89334af61838a5e6f8d57cfeae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ee62e97edbd29a6a6d30e7911bdf871700fcdc9aeb5dc6eeb91286a1822ac56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97f8d03fd4463504ecd9105fcbc75caae845f8a864eebc53245aef8f31643827`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2852a778b5d6ebadfb96669b0e5457dcc741a7894b8ea15dee166d637ded4f1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5633624445429d225ab15611fb18943de99ce16fb2908aa0454dae76c0284e05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `813c83f9339543dc410ce102b9b16215328d89070e52835e0ea77c2d983e8967`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd4992af452be411b257a6eee5c6b883d1008471f3aed1a862dd012918bb920f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `625d28f355919eb782b873c853cf82dea9a00f2ea4292e4f2141f45b2a7605fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11a91156e9463102a9c1dda99b9805c32012406071d27d7d824c4bdfc0d5cd83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba3ce23cb385928d1ff16c0e1a81c783010fa8f6d22113a6b6cf82a2c666f0d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8187f45fc5251740b8ddc91673eff90255c1c42d41cfbe1413301049fb4514c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b6b0667eadbc7462061fa2b53890ba88cfd1e24c730b11505aea330f5cf0886`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8cf5f9aff370677900ba32f0d440bdbdccc1887c4f498cacccb368ccacf962fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9cd8158c4ef66a774c5b7ab11902cc42d412088496dc15f5a01239e1c708284`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `984015c88d1535634a252499c4fa1519c678fd9a2ec0ff7ee655024502624e6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fb9a03decc727bee7bd56ad8d3fc5c7aadf661583b51ddbeaf4ec8a88f5bd37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47b402afb467a9388d7b02f8620d8a60f552678ba048cefa7e23ff4449c3f40e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b8a46ab7c65e8ca38dca728f99fefd97d23cfa6e58cffda6cbdc1af07d215d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a7878fb47376a83063de8d8da0bdb3419a70ee891cc84dc7f9bd3be9b3d3fbe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `461c4bc3e7aaeada2e7a467d9ce20495fc87fcdfdf18979e5ba1d66ca2e3b7ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `849a8e8a982188922f8761750ea6a8487d8041999036a0a62236004504ad9c10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a606df0e43ab57bc9828a447f10d517671cd1c9ec71fd2ccb44ee47e69ada36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d8cb7d6cb58ce2853057c42a6de3c5378fbc52b775c0c8050a18a65090064cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc75cdcc906a15eda88bb36323533fba65d6ed6f85b1bd7005c9871f50a38de1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8846474c97f5cb7b9df9d387f81a687c290489d5584d072f49d13b564428c064`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ccd50982bf27c4a14867e138a35181936a131bf9a3e7b1e6d6b3e524bc4c8a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f297a12920ab05d6aec591fe082c3b9fa0ee545918f88bdc420e29cc8d36603c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e178d3860b7a9e8a2d486252c3d99d3b11adff067d91bfc48eb57bb7d7568cab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7316331ae4935829766ce9eb4dbb5e1cae92b84ccee257e36cc9fe5155c40b17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e43d5b16fc9f74aed4299d179de1a6066fbde56b955f24938603dda0eca91dbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70978bf5154fe8a1457a95155477c0d812560c53c26dd49b816baa5fbf5dd46a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7551ac372751229dbe4b1e289d413ddffa0e43a2964601ef0bdd4bb7a5afdf57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81a58a4dd929063a1d79f6034d08fcaa03ab899ec21c392d8ec81ea31ca314da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ae2a494b1f87e0b54a5f45ced39afd7b9a495b26f52f3c6c6a26ae6b46b890a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be1d046c1f2fb643064b9c918552e776894841207a792ac299bf19655b49003c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2da946501918136f4788d82bcf4b8c8b8f5d51d6e626071117d9d902cdca94d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a676026415eebf088aa3debb7e3b7016855c5d9ddecde5c3fd36b5aa95305df4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d89d0a15428ef714377d7480e5cec99895cc39f775071ff7c51857c31202b94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6725efe73785ebd0c1d56b13c07eefd70c3fccf570a8ab5b7ea33533dbe1a031`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8126bced0334b2b3a7745bf8a422448ca62642dfd5e597cab0cbaa2070e5e3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `caed8e80efd84f4bae7e07dba6128b7abe31008bb9d2f1b6a881516016dc0ec2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b011b9b925930bf8d7ffa5e029333899064def3d476561c4a7e0aef914ed576`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cecccb8f908094a89eaf02a63620d1cab6a63dbca4188b5c880aa63ba7f78019`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c6d2db680408c4056916079cc92f4b517e965ecf850ba88c6a406742f2706a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4dde1c2a93e745fe5398fd239782d89ab1dec0a2d79864c0dcaa8a8941c3ef45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `746f6d392e191ee4cec437e759a9ca03c05f41dca4a42b55bca1db438f6c1675`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15933aaad7168a6044a093f65d3d123e0382207ec727f517436a7149f4a296cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebacd8728ea8d792322b41fb5ea16640817246eb90fda19d4c4796b87091314f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4d3a8c56995ce3bbf5bad8bea346d758eec69288359f1f0c662c0b56b1da4b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb456856db84467c11080b01df6c68dd32574379815878fdc040abdce93e4e88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47e3f6d12621f437613dea7bcdfbb468d2731565bf03088498f9b86cb286dd82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a19576851e4915a8f5e8ef204b76aee84f32ac5218466b573326f4bf0c46cee1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50822433c6766ac12861fd310823be705f8caa07d5c3deaf8e140a46ef554885`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4141368ec813a3c27ab4a3508887b69df9a9584e9d9b5e53162e5d4e2fea3e74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af796f012337f7d95036845e98392e9bea1b359c793580976770495912b941c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ee36bf21858375c8547c565e5410563074a61aa41ddad57dab39dcb55c36690`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8583b7ab40d0b24a7387dfdea69771d85aabf517c18d563b04b9aaddea208c6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b95fe5f78128b8d1acd2468476adac895b4cfbca45d26d07606b09c5754ca05f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3bd072f3429fa675d66255a1d240b843607c4ef47bef23800925b4102a286a9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86c7b11755f7853fc8f64efca776a324a34f2842b5c5dc5b6af216de3e6eb889`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92f6995f2f9b2ba1af102ec675109d010f8071eef72d60a6ea7ff2cd1bb58d97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf0498caca7b5ebf5b2a9801f501daabbcff00f57c922cbf80234163459c095a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d28d5c43a6aff9ca92870051e78891530ce5ef62b35a51935267663b0e1fd23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `962342ecd16d54019680dc69773b75554b1524336d9367fec644ec056386255e`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f20d7367255bd43bac790db1e7731a8f6096458332c7c514600d4e37dd3cd6e5`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2b3b89eb1dbb29e6befebbbf55fee5880a4034f300d1107df8dc608e4fc3cbac`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2dffeaa7c0259f0ffc8acdbd18b0c02a864c9bdd807af0ba211efee66be6b60b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `da08185cc437ce26653817f454e85d37e51a7c0d94f9a5e2c850de62d3c41515`.

I checked the pinned Go 1.27.0 generic helper against the shared Lean model. The helper orders the zero-exponent and base-one identities ahead of the NaN check, retains the exponent-one identity, and uses integral parity for signed zero and infinity. The finite pipeline uses the half-power shortcuts, a rounded fractional contribution from the selected Log and Exp profiles, repeated significand squaring with a separate binary exponent, and reciprocal before scaling for negative exponents. The theorems cover identities and the negative-zero sign; finite arithmetic is checked by comparison.

The comparison covers 2,116 boundary pairs and 60,000 sampled pairs using seeds 17, 2718 and 65537. The public comparison first verifies native Go and Lean observations, then the overlay invokes private `math.pow` on the same inputs. The oracle retains the 16,294 special and identity cases and 29,787 bounded numerical reference cases, with a maximum observed private separation of 21 encoded steps on darwin/arm64. NaNs compare by class. Native amd64 execution remains outside the local evidence.

The control passed 21 fixtures through the private same-package bridge and all three Lean profiles. Moving the NaN test first fails three fixtures, clearing the negative-zero sign fails two odd-exponent fixtures, and substituting a plain logarithm/exponential formula fails at `pow(-2, 3)`. Fixtures also exercise both half powers, subnormal results, the large-exponent guard and a fractional input that distinguishes arm64 from either amd64 model profile.

Run the control from the repository root with `GOTOOLCHAIN=go1.27.0 GOWORK=off GOENV=off CGO_ENABLED=0 go run ./difftest/math/pow/review-generic`.
