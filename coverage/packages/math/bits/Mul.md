# Independent review of `math/bits.Mul`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The theorem reconstructs the unsigned product from both words in high/low order. The control checks the high word against truncation and swapped-result variants.

Evidence SHA-256: `aaaa8a30a59e3080bc8b6613a7eedcf5ba235e17a8d9a7ac8def718765b05184`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/Arithmetic.lean) · [Comparison](../../../../difftest/math/bits/mul/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `c31c7f1c6201a32e576450bf50b597bc0d33b884f04548d32dbc7ae661d6f17c`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `84f4460aa0c270a3e596bee8c112d1f71ff0d2bfade89fd54832c457336513d6`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `0b10be8513bc7c1ab5701a81835a4301aad7bebf5663788289fe595b10171dae`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `7bd5e45960879fb601300b2b81b3a9b3723afc273981214f859ea7249268a25a`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `e6f45d6565c3f3637bd937ecc5ea6ec0abec9a38c95acaf6fa597bf99b6ddc60`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `9eb7c2bcc62b9019a57b66bb16f4803457821e66c44f76fe9d3f7558625e9d70`.

## Independent review, 2026-11-28

Go dispatches by uint width. The driver enforces and calls the 64-bit wrapper, which delegates to Mul64. Lean aliases the corresponding limb product model. The theorem reconstructs the exact product from the upper and lower 64-bit words. The oracle multiplies with arbitrary precision and independently splits at the same radix.

`make diff TARGET=math/bits` passed with Go 1.27.0 on darwin/arm64. Both lowering modes agreed with the oracle on 144 boundary cases and 60,000 seeded cases, with 20,000 each from seeds 17, 2718 and 65537. Go passed all five control fixtures. A truncated product failed three, and swapping the result words failed four.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `f99ce47e82989f14c12e4ef6946f17641fbaa1e84608a1add16f3757f808872c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54cf6bef7e007fa90ad9c60d5a3c688e141eb4b38ce8e4e5155f786a6c7db93e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96644ab3565cb0e12b0ac0d8ceb29f0316e4928ae07adf47b9cd9ae9e47fc819`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc45439fc0fe4568b33cac9e5b3e75782bac645ba17ebd2e0c4b9f2f78e0ccd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `446281d82a938753084aca39281a86373fb50e431226840fc3f97a7116691393`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04d85a919464b2ff85042219ea1196504c4168d8c52b5a4570dac156b7675f69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17c6e28437a757d995596386a076aaaeeabc0be9a789f1ae0fbf461ce7d94fa8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82b53cc8e393d0e7f7c8ea21d7c89e10d6dee183276d7121a0766e4723ea280d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8f68688f78fc7373f063a878b344d7238ab50134cbe8c2e8bd567740378b844`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2eeb8a055aedff3553f758251dd57eac1117b5ed9750301723306955d9ba062a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a015c3e74bedd03c249fbd490a20bc25a271636171cc79806497b12100c5e35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `913658f4edfa6aa9d9ff55efba93dc1481146c7177500071fe679761990b6e76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98823f100241b37568854559313359b1d598e4be9558b02b45c241f4f2ae280b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c76300a6de279914bf80290cb752561532480df5bb99a729616936b655b5569`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9bdfc37c02de97c41a3b061b98192c8f22ff7b9fc189f811f59efc30017a3d81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `241957f36b8edb96813deac3733f778eb1669dafe79259687f97b2ffb137d45d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cc31f519a0d72c25110f1a82a21df6569bfa92f9aa0f8cea6e943ca2a47f1a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac764c009c2d851f681432ac9fafcce164673213f984f6cc8605f7aadc79d920`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f163520d9b36b261f5f9af09ece781dc0eb544feb7346a3ae1f092ac6fda0dfc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2dba1a8945fbf911317ec84c0faa569462438c0d0801901495a9c706193e3123`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0556fc7be27c524d29c1305aae4bbbb12990d7112db359c285f712a5569f2a45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7b08f9db152701575d4b9d7b325f1721efdd2619d10f4da7a2cd4f8b64d7c81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd2e5825ce990d579ab2f8ad23957400465348026cdefec21e127efd1fe36b4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a23e17b3064eb7646e44e16b0ed5c2cfb39c725431919f127d9c1bc44be699d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ffe37d65332abdb7696a264a45e7c92b034d66ef23f62174e2b37d320fab2af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab31578f4bd02fc0b452ff211308191291d7685cde82ff5eac59066233e4dc23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa7ef863ca8b5a779eaed54af48c04157462ab2b0697d19748e59241497e5ad4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79b0b98e5c4520e14f82973d8d380d1b57b55b2a926af7d1cf3516f400745fb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b05cc35a3b7501998609ca081448e4c7960fafc265569d3bcf7cc0123d95819`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bea27eaa59f8948457b129b13db5ae3d1e45b198e6feca6e23f0c656cd9f550d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9e39c969c07b723b0fa9b9838ba2c8502c0369731f4d50927586970f358ce93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fff70d914a91844973bbbefa02c908d597185c8cc2e7ef82a76fb6c542bedd97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f7ae9122946ffcd3ea882e4d7ede4627e4647231462d7e95048c1d79b58682f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c25f0cac52f1e4980fc084a18d297ed96e36aa79a3830c22dd3fe83dd43b4c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9abcd53bb0b6f50356699692269bccd52e19d402431b446bb0bba3d3f7ae5b39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `deaaf0ac011e7ee621ad27f15c81bd7c67266825e5529bc39f59a58d1cdd8925`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bfe6032d061c0a5132d987712ed5f8e866af8ea3b18f07e7e62b0ad2678c042`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e6b97386861a24bece780389b9b2626a16125806eab1bef336d50cabc73fb75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `522a3c9f513f71533eac5e5ea9a7947fe6d6e1151ff4dacc20636ac7b916c1cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b18eb1f2d21348f8756190a7cc5537dd06728b80cd2fffa836e4e85b823729c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d971966f45e56c7384b770022b4ae7c3e236f6c7c1a8c0b5259d839d6e08a770`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23f25e357bfe1e994db0b63a93bb3dedfc12047f02093ff8cffda054901962c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `476e5cd0abb63a61773a8396ac63353079e82f2784c774113dd6ffa00c312432`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4248f5c011e727f0309de5e9a33085bf27f4a5e156f82138bfb1d4c758f3e91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9df7bbc82970ad9035678231dd8b611f853b12c678eb94b47bdb5e50ca1cd170`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f052bdb2a21688c2c27bb269d238c590c9e133fad3dd4104dcb95c61358e3fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2df59268cbd7ecdd1e5fe83a5561d5a6202d3ef4584df495cbec606fff7d4d07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c77b189686ad322102105574c6b9526495b345a2256765360e20f67aac1ac428`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42903905a495bd007f650c6dbc1e854a6af4f9ea3d2c567d85eef319184be75d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a4af4ac339a87bdb1db0e0940a7b5a7a326c0f8ac540a3bb9b35b8a8714dc9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `347871f826ee8db2febcf86232d27636ae25c1f711010552aa68651f12c05ae1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08ab7c2425da8752e4b744d33bff1f59e6346602062e8bef5109ae0bed04c218`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d5f4ad2d0155c9fc05ec5279c657b1cdfaa906586ff86d9cd640b5d4feb0e89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `644860d4a8bc63851e845cb7d6901e2aeb6ef278813ec0dc5b1b479e3baf4c56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a73e3821bb014e1f29ef25967bbcbac91853dd99ac178e46a78d87b4611bf34c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ac783c73521d89efc2370ee004124048344e1f9abc5d43345548a4e09912708`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49b435011db8cf7b9b9c58ec509ab92f0dba9cf1f2a9a08dfbfbb0d3555d35e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `846ed83746071dfdf5061a149f0ff541b5ec06e287f39cca63d9b5b200eaf0a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df1a947d5ee55b2f64cd2bf582a9abe44dd85da40dc6a92beab7da39a8bf0d96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1930f253065333926c96d2e6fbf24e0b22f9be42ab0091bbf4eb89c65a1a9a10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbb9c0a67e9ed45dcad2531c8207dfa928f7271cda5e64abbbcdf3fa6e61f7cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82b1b46f1b1bb492ef9670b845b59016aace2c5b288d7bb0438141c3cc7953cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c4705a572b9f8b31930c4998634b8bd913c68e748d1d96af8a587708f346971`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31d141ffda3f82613e521f577192d2d8a0207c9cf4f3289570fb1e9197bacfc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78ed4c0544393d9575fc9a684ceba45e5bb501919a2afb62a30dd8954eb9e8aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7340055803f53f95ff35d0b960647b17923470175c30d289cf5f7d751d66436d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2ad53dcda4a144667dfcfb3cd079d2ca2710df2976d1d4bb43fb534571d8297`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `801efea1c0a48830b047d0c2d34d636d33e6cb9486a14f85ccdb70cc28f3544a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0aca376ada4e28ddf73f2820b409a0fcb5a5b0421698c9019cbc1cd12c9121f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58e2dcdb3b70dce41829ac320d5f400a5fe01368929a10fc496e644e53491b9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e9ed00e9b89073530fa1af823370a5e16c01007c8e72778ef59af28008e033c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `338e7d2976ec0abb8daabb2b5801faa497f553f7cf29b65caa84611fc3c91637`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66e6a334c9ad1002551616b8814a36873b8ed2d71e86a878652f8d3dddc2a3d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b81ef9c032589fd04262ffcfdce7560ca0d71836901aa8da30eedb46ad0dad4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50dd5738f08f4c377e97a8d102d9f0ad00423e7bd8e063a72c3643423902044e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f65ac57a258c721906473c3044c49f852241f8da81ce4f6cccfc72c9dbba382`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1322e7a3498278b983e0e5b3554e3453ffa5c6feb0a6ebec8c7c73b78bdcd173`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `60c9e524128ef73294933b7214fa92e1889538f731cc2efd722c446389e2ce7f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c6d19a785d857a1a29a588d3206bab583f16b3c6de803a7a8ce0a68260b03c25`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2f778d82dbe031afbfa7edf0303acfd47e7eca16dbc72f81f59effa76c709dae`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `34fc0710595b293f8913265c5a6c43563943411926d67847cb1480c915f51a96`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `012535befb5cb523c248b4dcf40624543dfc56e08b1f963c19be49b2b7d9cc62`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2311425e35a8e52e8ebfc0a222532873f1975f7bcd58190f9f9fd24d095adf35`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `641d0742c257ac5883d5e56273450cc27c015091aa65561f3270837903b847f6`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a347e77eea12a4989d489df0017bf91a97e29c1e8ac42fc1852acd74c949310b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4cff813315b0195ce4ff8b47358837a90433a74149e22759ea8e1fe6544c2eb8`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9da18e28de2aa663948703d182ef625e28378f88f7f4820b7942be55a2826df1`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6fa237de6f65b7eaebaeee1d32259182c24244a758f4ca9236eeffb52dfd8198`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `def21d9c69d609bb2919ed73c66ce08da4d55b9a5d894e9b85c2bc29c53e77b1`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7fe2115dc06550dd26f18d8b86611641dba103a3eba57e1fab794c83f31c208b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b41bd87808c4bc24d6d5e334748c156a1ca3fc53825104a1a066ef1db87085ca`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e35fe8eb6e4d34249801b2e34905d1216dda451fc9ede33319fb1ef35eeae408`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c323e9aeee2f32a1109ae63fafdd4b05cbd730dacf6358bc9b122085aad905ae`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `126c0eff2ba8a3c0157face0216654c0efafdc1bf79c16a2ff4230a5b2af2982`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `09f05b5a5f036924c2b2d8d2d67a12358ed5a26268898804f4e2560a975dabf4`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b14dfe0d69411fda9c013bc2950c09609286e2399e2467a6693f8fbcd5ee55d7`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `34bd5fdf9e8cd956c52defb64aadfaaafbcbef5da43c192d4a726e2a9405941e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `66495d0e0b84589b31e92fd9207a0848b3f09cba658fdf7cc39dd9d816a75bd0`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `04a67632e406a5d87bc17f440405e2305aa8258b1adc5d68da6485486ab12d49`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `758d20b4a0ef5d3b85d3db29695cfc4a1a25e6de8f707ee5ee7be9b039173efc`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `82e5c7cc5f233df98c30c2d73996bb7338636777511036b53a4d096445ce2d2a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7d7a10142e9e5604ee318f5f915ff46675ef442638d7b14180681afc94f62909`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `16731ff562cf2429f169299456a8f17a396e25d9bcc0821ff65315d166167db2`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `faca3129e72160afe835f62134a761f60968fa6fc7736876f1964677541525b9`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c8d05d3f0aa76a3f9ea7c9126c01407ad37a9f68d173c33c5183cb3e6cf65acb`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7d7af4a20fc01f97b5c3874709cbfc24729e2cd1a82dcd3857b469498a15e896`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1586da220edc22a069192ef036ea898e00e247383df839b54193f939b6a65e42`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `08e51987855e1ab5a4daca880e69af029dfa17e1c951e4c64a97659d461ac449`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `56b157e9c413f9c890f0e0258527b7c2e32342af4f9a99242cfd84bdb2572794`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `12d59a643a41107e2d284f4e85ef0d30bfd276551d50825f1058b83f6be41548`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `73e91dcdddca0e7b23f4357a23aeb7abd85eb0412a517669fa501d5b89fda7b5`.

I checked Go 1.27.0's native-width dispatch and Mul64 limb arithmetic in `src/math/bits/bits.go`. On the 64-bit native profile, both inputs and both result words are passed unchanged through the wrapper. The Lean theorem reuses the proved Mul64 reconstruction. The high word multiplied by (2^{64}) plus the low word equals the complete unsigned product. Native uint32 and timing are outside scope.

I ran `go run difftest/math/bits/mul/check.go` on Go 1.27.0, darwin/arm64, and repeated it with intrinsics disabled in the driver and math/bits package. Both profiles agreed with a math/big.Int product split on 144 boundary pairs and 20,000 inputs per seed 17, 2718, and 65537. The compiler listing uses UMULH in the default driver and calls the Go Mul64 implementation with intrinsics disabled.

I ran `go run coverage/packages/math/bits/controls/Mul/main.go` in both profiles. Mul passed all five fixtures. Returning only a wrapping word fails three cases. Reversing the output order fails four.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
