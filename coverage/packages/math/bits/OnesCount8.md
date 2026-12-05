# Independent review of `math/bits.OnesCount8`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The theorem characterizes population. The Go comparison uses per-bit accumulation as the reference for the source lookup-table or parallel mask path.

Evidence SHA-256: `0a8fdc708c396de30d12fe4fad53a7221723a62aa874e0e996094eee0634d9ad`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/OnesCount8.lean) · [Comparison](../../../../difftest/math/bits/onescount8/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `42809c909cfebe59f32a9a79fa8ea7819fcea562cea253b367170c486570c581`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `a28746488a2b13065c3800bb21279f23ba12ca8379f407b913570e2fdb0f8d7c`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `e0bb0506b6fd4ca6ad2fb42c1597adfba6316e190c5a6845f12646040fc6d64b`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `e831894affe3fa4cd0bf5c7caf409897686bbd83fbca708737ae263df1f37e8c`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `07ea430e81d387bab32bb7ffe98aed9dbe543487e5ddb85129d5ce8f59f68a59`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `c73021184887658c3b7ae52e7aa9611c04daaf3dc9095acf36abf0a46be74fff`.

## Independent review, 2026-11-28

Go returns the generated population table entry indexed by the input byte. The generator increments once for each `x &= x - 1` update until zero. Lean performs the same fixed-width update and stops at zero or after eight iterations. Each update clears one set bit, so eight iterations suffice. The theorem counts the set positions from 0 through 7. The driver checks that count by directly summing the eight bits. The independent control uses division and remainder. Go had no failures, and capping the generator at seven iterations failed only on `0xff` (7 instead of 8).

`make diff TARGET=math/bits` passed with Go 1.27.0 on darwin/arm64. Both default lowering and source fallback agreed with the oracle for all 256 inputs.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `6eae5bfcbc1fa0a24c4486373944ff3982f9abd641fd7cf0716dd9c992be9d4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a243d1e46be4a618cf7017c636ee66235c88d3b32b617ba3efe27baa06649895`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `999b72cc24183417efecbea16f688e123ac1cd0077e148b37589dad24f875c48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfd3892725761ec01b8e8852b9bf2fb3c29adf7178b601c40839bcadcf5c4aaa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c4cf0d103b7ac8e715f6fc6155934fadb90091beb2161fa7131efa4fe358905`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e186e0525ce5301d6487f2336df8537c028281277d470cb2e395e40e60376faf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ad1b51191835721be1b1113575bc6c3f2d5849e3b046fe7dc37f8258cc5ca37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32b4ad40c4ad2e8bfbdca224734ca952fa645aaceed455c2f6544493e8d91bb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3dae939173eaa8f08f84c3e33575d936fbdfa5cd02ec598259331d7f2495dfc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22d172f3852447aa05f7d8e81064e20f2042162bd5ff575fac143d1b909a7052`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17e29fad04ba682e2579b534f1a056939c6037efa1db5d673a0df03542129791`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `035300177aab27206353b34f62bc9c41569c5c70a84cbd9e3f1a47372f84b991`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4500a1c4959e8146ff703cb3dc2059122c4d611b0189c0f8c95432d607f584e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e62c9fac6361a5de763586135c7736d1a99267568d3dab6d0bc87c2fbae138c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d108443d8f64f471a3022a177db4571de614a833c41ea935bb82033518fa6786`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53faf0ae148e444d64f6226d840adab587acdb33922cd81077bdc4bf51015eee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34e617930a8cecf009badb72e201a5ab1cb578c036678705f8a6ac41bc173d35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70c50ff819ab8ed4356bcbce8a7c14f5c5426211773d28514f11cefd5ca92a5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8388a3ac3c1f9c21cab950deb66047cec60a89a6ccce0d4e427e16e12d6a47dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5d9e8984da1d5e577e3f8b8dcb96fce0ea6df5713aa0d2ff6a884d7d98b48a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbc95c8331eda9d301332265fa953369e3845adc140f592b273ede7f2a5745f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `788ef113530c925e221cf9fac3715973df9f8a11443f3061a2be7491e3f7644b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `898f6be429b26066ef5477bbdc1132c2dc04773cdfda88fab7314d356d671f14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b084d47e0bc6164799fc8877ef254f9f46e2bd55364bbaced1210f34133836b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `609f99e9ff81275c9f438cc3feab47618bae7b3d63e49976527c521b15aac358`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `604e73b55e18172e6b7e40d17c5bfddf0377fcca47636495862bc1be9167e260`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bce746ea8b56e91630c2ee7557882d982defd8e6ae4ff49ece8cde18804d8bfd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e887e74ce6e530d00e503046947729df6c6781cd7ffdd8e27aa2ec22d83839c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60c9fde1525c03c5ee22cf97bdecf9e1ca490d8329788223a18fdb1f52945796`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f37cd7dc0b63bc18b51eacdc5179f2c60bf9b86898296fb530f29825d86b676`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `beaff0462f832c211187d4e23d36fbf61d82fec3c55e71d741087aec83c52c90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30ae44973bbd032f26501f5ca81954da18db8454b9f423b1b8e6e4c0812ea2bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea497f74bc814966476628cf1f3e2f5d09a0a37ee0ff99cadadd2ed0b6e05f49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5cbea5c0d127e9bbaa0f1dfd803fd56781f8da239be25805a4ab5cb2a95e2029`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58a0f68a1e482c120a2b77732be4a0aaa1cb593675ec0a6c7e50977fd8040d7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84385496f3e303739d614d6df519b4f873b86bc8d61669453d5866f771c7e72d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01806bd4f78a64eeed63251f294d6b04dc4d62694d6cf3c2db638179cd90bd49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7c883d01a407d4a92359b075f26fdb2a2e560af4b7bf12883b7964eb5efd9a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4fe62108240ea646652d35c4bdfc4180d22e4932ad6aecf386a7dfa5c552a27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a924d7800e000ef5555840b76f9827cee54d41bfbcd75de91d6a659978fce1c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d71b36cf3f77dbf01376211b9628afb8aec9d31c1e82dfc1104931f137e04ec9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5079e6c0f0600542d106f895c646bd375f691809d37e60d9eff99f8bbf779cfe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `102f130c4904be9363f7f48b7c21dc20a83a34755091bb8e4f82c1f9d734c4a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1596dbc23f3b6d4bbbca018f5f01ba393882eca2e5bf0aacd86796d9abb786b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa29056fc54e9794d0ca1764ec997dbb725a6d8dc52852e40fe7b7f89ab2ad3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fc36d1e41d3ebc1c2de4d2c7acaa3841173e5d9f6fdc5a79c12af50ab8adc13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de9d12313de375e0eb2267149a9b3c7574769b4966f3cea29320fd11311f9fc5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2bda3910bdcad1ed4c8dbf0e81af9006d1025eb6e093095a2cd5cef29c47216`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef91989114a448bf08a01fce4b0f4ad336d9621241cabef130095f60b38ea7c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e5f452e05ecd8329377de4379504fc4945423834c7e5a34a9e9479507d63cbd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3565c65eae1e6faea3e72406d92930a4e9af70f8bc0cad8580f85f8201372a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f6b98ffcc2c21c2b290ca3e10305d72a2a96ecb873de55984f8159035fde10c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `696d8a87f1562d34d0d302691bd235628ac2975522db956535ea4417d6d0d6c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82273520589e181f4fec563e73980cd413dd7196727045118dd9f7cdf4d19e3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13a794d41bdbe4f80a214d897f7bfe37d5fa4646414b30357490ca365663035b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e7bea96a01815ab5911b90587686ded7a9163a9b4cc0e45a12263a7e37fffe7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5955076f9e0a7d569eb2d06b88c2c85628c7ef467c87639ebba888816cda5a1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6dc34230f4531b4a16f37a7b7710af7ab8688e7da044997716fcbac5bc4dc14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `865150fa297b6a5bcd584b0593046ac1ee2be273f2894a448b3300d0c79e16f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39772d1752972bcf6e72d579a9556e55658b9cf1b93043eb001d7e8e06beade4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd8ea8f7a80a90efd2f6fc7e291391bc083921e4365e66cd4b9de3fd76cb40e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7acc587a96295a2a991c4745c73b27c7dcbb626c62914148623df6c60cc64064`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22d1ea19cfb1bacf5d15d4b143b6a201bf4fae7717e42cb113f0e8df38ea0108`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d4bde1cac68d6887b89045f90278f15eb761434f8e9a3410ac9b9bf8d3932d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74a8c4b50a77dba9eb4eea4635a60cd1c89baf7713f1cccd6c4cf298d4ef11ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00a9d27f09cebaaee64cb6f88ed0ce8709941bf98ed8028307d2ea7ed741a84c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3d83db423a95a1b649a7c2a0d915770242f3c3dd2bd6162d7616683ed846b14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da51203b4cd0e37ed7f803756723bfd95715cc7951d8b5f064e1dc6aadcb4754`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d0ff5e49bc1090dd285bc9ecd8beb32e91bc812a90f7816666e4f8591a1f5ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fc90e0cb080f976a7e4dc0fbcebd9a3825c3063ab4cd42fdd5c9246cfa2c5aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a01f7fd9025c7c651f33ebdac8387b46dc2e8a846b99791864cf0dc70458ceb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5bf1f0bf210ec2441bf9289c7097092e55628237f3fac6145d808665d0e123c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f6d6ad64a14b734d138a6d763b84c75f4354aabb4307ddafe62a292484824ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fb79f72b29c8096d4417573eba8141fc6907b77875f6361e95f41f9cd20227e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4aaad4e3537f3c87bf7489e7032ef6a1aa741bcc63f7b578840286aad7c01700`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84747b986a773cff381d1d9887e709f7e3d7b006c43d1626e0d05bbe86d69480`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7ab5706d8a2f1ce82ab2c6b9e302c08a5f151d2b607d9525ee2372e50c5f5abc`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d7d599dfaf8e50c29be9bf49215b68b53f291f7163b1951ad877c9468c1a47dd`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a7827973f7c1c86e2a013f8c34c83cc440507df3fc58169dabc47a282c2f775c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `350b892bbdfe052f85b5cacb2376b2ba77a9bf82c2aed240c0074f3b8b2dfa25`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `40b96c42a6205ee735d26f99297b4ca42527a6ad78ca302bdbba9456de996171`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5d34f2d7310526999fd2cc2295b2b96659d71820dd9f67ae295d146cbe721f37`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5e394ac26c01c4b53da7d15a4910c3a44828b96b06f87846a1a67afcd9e6fe1c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `82464e69a58c3cd6af9efc809ffa3e8816024bc65dd368cdc39913ca93a952c0`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `40e6190e2fa434c72e57849c3d3320bb810f46b342c26c17fa259138346fafa5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7e5f6233b167f1169d90bb3d83bdab51d15214bd658c74dc8ca53ba682e8d978`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `32c61469d7d776123f33c60f635f02df8941b4ac2b626ef4e431544e723d27f9`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c0a2d11bfb1e5193e997d38f4c595826af47a57c58bff1ffd8eb721c331cee18`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ef9c81ac7e86391e0f20d24faa697f99285b64207b2f0abd9a9e60d6cab0eabc`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `610493d109c7ec1f42804f80a6c1e36e0c698f93884c2cee8d57577ead2c34fd`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `101df19447bc41e2d1b30c04f2acf0418bf000d05803b37e58940f27d6299c11`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8face90fe4740a8bf1c5b6c472372bddafb676c49f237e11f826ffccf533d28c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `80d153442a1234a0db9e05e455d21b564606e137f3a9d15b36f2f29a8fe7a0d0`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0942351711a65041389a15169998b51f99bae1854e270b2e778d832caa49bdea`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e1b0da48bc7bd48ae4a33e9bdf198850865963d7569db453732f808618c2cd6d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1e27be7854218c3f2c4e4963cd2d71f620a8ac2cf60d09bbd50127ac58529d69`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f1599248b181fec8df75a63387f44e2efb8970c59ebe7400aa297a58661e723b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1035b86f0db6e13ab4bf1792fd1caacc7fc4fd46c0d490fcdecc1f9e0641d7f1`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b819a8f902c7a24e5fed0b7e0b2e0d6affc4bd39583aaf45b449a5266e4b7858`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5329df0c5bc3436e06d814622e3e5c725e830b76ebf533bafa9625850fbb7f3a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b4e51903f420dd8532b98b3ccdea7f1cd70e48894bb84cb448602d814613feb0`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `37c054da654fd9faac01ea0da323fd0a12b77758df628720214c2a2ff8825f05`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6aad9dce494f84e79069cbd24ace5c2d0db34b5c7e108748d6439bdd895d677a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fe23a361f6966c26c19adfbccce353afa5610735394ed4279dd655af888fdd92`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6ac0f5a85d229a1d75fdabff0c06128eef4f2848077bff32831bb451dda61db7`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cf93082f82e15601734e5a26bdb50d4138dae41a31b5df287b4bbfe6df72c35c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6be833e223b49a7c5872b486c97e62f85d4e6980a976a1d5107bb7107ad86906`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e85eb85314ef915de8101e6d2ab8cd16d8acc1b04acb5183d70f97d789c5edab`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0b56e3de3f9170983d59cc48944f8a217c49974350605f12bf844e904b572f79`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `0a4fb2bbc13bebf1bd7120b01b47b497a37070ce5f38d466941712c561109063`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `fdc04e6e2afdc3639f4799aac12e0dc6de594a9b4dddc7140d848c86339acc55`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `acdfa1dae5097817655c9a357913f5c1104fd08c3bb4856f625265961a7bc61e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `8206367d2c3473c507f91650de5d266f45707e192275d69760629a4833b4c0fe`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `48b8ec9c98a78e6085242a5e6420d7bc0a8dcdf9992d328539387e244589a3be`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `7a546b51950040e52de50de5b02f7b9b1f21001a9a831273c00d6d44d71976e8`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `2f47b35563aeaa8cf4c6faf087d159dd0214ffb6301009dc38dcf56e416bdab9`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `75ea528af448f6cfb880e30a8671ff6dc0ca02aa6a509bb396f4896c17eb4614`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `96a4f554bacf05d08ca1a2f124f62c25691644eb7ab20f31791af879ec36c457`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b4f42387930d5af04c356c26f139e4a395ef14f33d1e9bc0f12576f30e9dcee1`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `33697c606bf59d83adc08ce9014a4c673374074cf992723f29dc97b1ec984211`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `bd309716397964a23904f0dfa2506b4c74b6100a6ddbc4f3639f683438df479b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `035e54afcf281a3084a0d09c207836f8939c048c3e4e633256beb0185f844392`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `2c7468955da8fc72ad6d78526ce54a4d9518e2ba631a70afd1f609b77a93ba62`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `5acae1ea523c597ae0d3f66188e2f948de35d3a11e33773de76565283d08c4bf`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `429ef912e246f3887de8ce7ce280d0d221360fff287b6b3cb27ce4ff612d150e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `00ed7da779d513d507d5e8a6c2260de684a1b0b8624d90b2cfe687a2a48e9ad4`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `26f5aa08992645f46fe921388939f82dc3d9e2aaeffae609cc56d3a9ae7d3cf4`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `06e55671f035a25f51067cfe832917f06582daae1f2f55f40fd1365b7c136de4`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `0608053a6cbe6b4599c54be922148ad7a0747188e4a73ba81ab09c465f3a94d4`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eb3f8cbfebe920492368cb1a34cc15106c7ee64d0a84e0f90d755f0698f14d89`.

I independently checked pinned source correspondence and replayed normalized `math/bits` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `7d54a7f10fde3c818527a5c9b3f6093a78c5f154c604bac81a7d6ada1bf0b150`.

I independently checked the pinned correspondence and replayed the normalized `math/bits` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `35c17ccb4119de8e177a59087f2449052d57fb83f7a738eab358ffa4a1fa18ff`.

I independently checked the pinned correspondence and reproduced the normalized `math/bits` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `6f1348a8dfebc17230e345b6e37d366c25acf8c5961400850ff732d78d6d36d9`.

I independently rechecked the pinned correspondence and replayed the normalized `math/bits` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `d4b01eb3876bbc1eb797898be4f24779acfb7e42b6b77c51110f5220fcfbda68`.

I independently rechecked the pinned correspondence and replayed the normalized `math/bits` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `11d68bc9cd596374c1618816e2f4884e85ccc81c9ce18b4793cda950e0b7e475`.

I independently rechecked the pinned correspondence and replayed the normalized `math/bits` comparisons and reviewer controls on Go 1.27.0, darwin/arm64. The preceding digest was `c4cb6f06277eeaeec1c4d7f714e54409a717558616898c01f4073444f283aa52`.

I independently checked the pinned correspondence and replayed the normalized `math/bits` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `adbbf5c32b525b258617c475a67ba43fad03dea0aaf5208e5d914c533e676bf4`.

I independently checked the pinned correspondence and replayed the normalized `math/bits` comparison and reviewer controls on Go 1.27.0, darwin/arm64. The preceding digest was `cc1ee26123df99a20031d112d3748829928137df5a8dd36fae80ff31f9cace22`.

I independently rechecked the pinned correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. The preceding digest was `b8c76fceb6f6cd69c259746acdf2aa47f6e5aad565be16e81ea4c9511ab9aad4`.

I rechecked the pinned correspondence and confirmed the normalized `math/bits` differential and control results on Go 1.27.0, darwin/arm64. The preceding digest was `aaf3669e5f64ee390e2ddb10a8b61d91b4717f0a20a18d316b71242354164b52`.

I rechecked pinned source correspondence and independently reproduced the normalized `math/bits` comparison and mutation-control results on Go 1.27.0, darwin/arm64. The preceding evidence digest was `2b3384a440a6d025412d529439b1c9b8fae05ceaad1211b510f47190a94faff8`.

After the next coverage batch I independently checked the same pinned source correspondence and reproduced the comparison and mutation-control results with the normalized `math/bits` run on Go 1.27.0, darwin/arm64. The previous digest was `ac8e7573d1a738eaafbb94f17fd0eaacc30895c8405944b06d46cde6e658b9f3`.

I independently checked the unchanged pinned source correspondence after integrating the batch and reran the normalized `math/bits` comparisons and controls on Go 1.27.0, darwin/arm64. The run confirmed that all 256 inputs matched per mode and the short-loop mutation failed at 0xff. The preceding evidence digest was `e88a2fabbcbb95b9c0e8b4f0f28e15101c6a889a45f7af0224025fb725b1fb4e`.

I independently rechecked the pinned source and reran the normalized `math/bits` comparisons and controls on Go 1.27.0, darwin/arm64, after this coverage batch. The comparison results were 256 inputs matched per mode. The reviewer controls reproduced the expected results, including the short-loop mutant failed at 0xff. The preceding evidence digest was `f1525f8a901dcd10f7f3701a8591c33837c14284729a86103dcc505e7a9bb51f`.

On the next integrated batch, I independently rechecked the same pinned source and reran the normalized `math/bits` comparison and control on Go 1.27.0, darwin/arm64. The results were 256 inputs per mode, zero Go control failures and one short-loop failure. The preceding evidence digest was `252f807d20bdd60596df458be8a987aa0d9cebd96d54a2715ead5e0904dc15da`.

## Independent revalidation, 2026-11-26

After the next coverage batch, I rechecked the source correspondence and reran the normalized `math/bits` comparisons and reviewer controls on Go 1.27.0, darwin/arm64. All 256 inputs matched in both modes, and the seven-iteration mutant failed at 0xff. The preceding digest was `ecd74ba7457f9c53ac5f85a6fac4a2569e526ae7a2c4cef99692b7dc54b9edf0`.

The shared evidence fingerprint changed when coverage was extended. I checked the pinned source, theorem and comparison as a reviewer who did not author the model. `make diff TARGET=math/bits` passed on Go 1.27.0, darwin/arm64. I regenerated the pinned table and confirmed a byte-for-byte match. The model clears the low set bit at each step and the theorem counts the eight bit positions. All 256 inputs agreed in both compilation modes. The control found zero Go failures and rejected the seven-iteration mutant at 0xff.

The preceding evidence digest was `c78b37e6735f658401c8d1fd3771f3b9a25c115346e5196466e45cdfb9ff2bff`.

## Independent review, 2026-11-25

A separate Codex reviewer that did not author the evidence checked Go 1.27.0 and Lean 4.35.0. The reviewer ran `make proof` and `make diff TARGET=math/bits`, including the registered controls and both default lowering and the build with intrinsics disabled in the driver and `math/bits`. Hosted CI execution remains pending.

I regenerated `bits_tables.go` with the pinned Go toolchain and obtained a byte-for-byte match. The Go function reads `pop8tab[x]`. The generator clears the lowest set bit on each iteration, and the Lean model uses the same operation with enough fuel for all eight positions. The kernel-checked `onesCount8_spec` counts exactly the set positions from 0 through 7.

On macOS/arm64, the driver enumerated all 256 bytes in both modes and summed bits independently of the model's loop. Go and the compiled Lean model returned that sum for every input. The independent control computed the sum by division and remainder, with 0 Go failures and one failure with a seven-iteration limit. At `0xff` the mutant returned 7 instead of 8.

## Earlier review evidence

The earlier verdict was FAITHFUL for the value returned on every `uint8` input.

Go 1.27.0 returns `int(pop8tab[x])`. I ran the pinned table generator in a temporary directory and verified that its output matched the shipped `bits_tables.go` byte for byte. For each nonzero byte the generator clears one set bit with `x &= x - 1` and increments the count. The Lean model performs the same operation on `BitVec 8`. Eight iterations suffice even for `0xff`, and zero needs none. Every possible result, 0 through 8, fits exactly in both Go's `int` and Lean's `Nat`. [Pinned Go function](https://github.com/golang/go/blob/go1.27.0/src/math/bits/bits.go#L124-L127) · [Table generator](https://github.com/golang/go/blob/go1.27.0/src/math/bits/make_tables.go#L69-L75)

`GoLean.Math.Bits.onesCount8_spec` equates the result to the number of positions from 0 through 7 whose bit is set. This uniquely specifies every return value. The proof uses kernel-checked `decide`. Lean 4.35.0 reported only `propext` and `Quot.sound` when I inspected the theorem's axioms.

The migrated Go check sums the eight individual bits of each input. On darwin/arm64, pinned Go and the compiled Lean model returned this sum for all 256 bytes. The independent control evaluated the theorem by taking remainders modulo two and dividing by two at each position. It reproduced the failure counts below.

| Implementation under test | Inputs checked | Theorem failures |
| --- | ---: | ---: |
| go1.27.0 `bits.OnesCount8` | 256 | 0 |
| Clear at most seven set bits | 256 | 1 |

The seven-iteration mutant returned 7 at `0xff`, where all eight positions are set. That was its only failure.

The 2026-11-25 review passed the Lean build and proof audit, then ran the migrated comparison and property controls with the commands below. [Go check](../../../../difftest/math/bits/onescount8/check.go) · [Reviewer program](controls/OnesCount8/main.go)

```sh
make proof
export GOTOOLCHAIN="go$(cat .go-version)" GOWORK=off
go run difftest/math/bits/onescount8/check.go
go run coverage/packages/math/bits/controls/OnesCount8/main.go
```

With the renamed Go module, I checked that restoring the prior module declaration and driver import reproduced the original evidence digest. Go and Lean agreed on all 256 bytes. The seven-iteration control failed only at 0xff.

Earlier evidence digest SHA-256 was `b6edbfe67e265c7af80852cd787fabfca6db29d4471a4fea6a2d18d8002f1b4c`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
