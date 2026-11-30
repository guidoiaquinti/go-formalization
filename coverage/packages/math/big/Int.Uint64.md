# Independent review of `math/big.Int.Uint64`

**Verdict: FAITHFUL**

Evidence SHA-256: `019664fe517a3a6bf023123066537d8cd81440057527b82874563c59d5a2bf1a`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3948b42e2a0fc95e283be6e9152e81797890f3283bbb10081adba1a74ced2edb`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `00e3e2b094ce04f6921d459b5eed013ad63067f16bc6612d6707c4f1f522e17a`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bb854fc03323357056654acbcff8b66342b13211f67ac7812001d4736bf843bc`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `48ad2ea8f3b02f31896b71dd3105e6df596fa025682b3b24bdb157d2d93eab63`.

I independently replayed 1,428 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537. The isolated Go 1.27.0 darwin/arm64 and Lean 4.35.0 results agree in the recorded scope, and the registered independent control passed. The Lean word-layout replay covered both 32 and 64 bits, and native Go exercised the 64-bit layout. The local models, Go drivers and controls match the reviewed files. Previous digest `77f09638f4df8d6a73455abd64d37c13ea3dbc6edaa87a065ea315482cf13130`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b7b21b084a9135562a119cc9474a45ef7ebdec0e6369ff8c84de8e762517c6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `047802b49e18f4b241ccef4c295612c4bc4eb8ca3d311a68291ebd0b43e29314`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef962e8b2087ee3ca9cfcfdcc98cf00b7a8e38affe4e20f49df99ad011d357b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3baac413d4d8bfd9cab334d54b15cf1b3f03c358d874dfb582ae035734eac505`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4408bb778bb9a96f1940188e5975dc680a0bcba98873829d8d68c3168f321c3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f241bdc90441bc2bc1b613e92ff80c95b554d662d2d5748d3f6f5d3fba964c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77831a2885a7ecad2a146bbd6a9daab3d15ec101675981827f335063174cec01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d268b11faa31e926466e23c3fa64f552643b9e74c0259f4b8c70e56b80beb79a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97f4fbba4561d1cb57ca0568b54cb69fffd7d7a02b43c8f6cddb2efbbdb091eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8848540d1a5276d66e63edf949639f789c3bfdc3dfedd619d4eadb741813646f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fdf040a333a145b8f6e7c7aec296beff13b1558f406275d6ce4c41bbb75d2df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `157f1f566251a3d8514a5a208062cb953d207e25f1ac24063f17ab4843440f72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0f927e54e37ba4998a5fea1f7df0f755530a23cbf531de825710c787849b49f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32978e1a92705eb4adc8f03ff7943486e16c5d3f2d3348a5b77a66c5868e6f33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88a27528e41295338cbfa133a26832daa336de7684ad1b53fe48d366ebf78639`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f6a4db80a1a2314c737b95fe64ae9c2480a58d3633c284bf6514b45988cec09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `847ba8dd9e7745998af9f40c2e3b9c2265c009ba917bbf3efeb963a5eb9f66a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34af31ce612d371c4e1329c4713e576d56ada4dd8be51546964b490595760f16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16ae4f0d3a341d143fca5cf8bfaf3f43a905475d9aafe5ee96b67c7f6f4ac9db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fe187f25e4e484c95568409c15373ea3f3d0cbb9348ce134549cbd5937ec0f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9a6d74ad6d4dbedbe0fb9516ae9b2f28f39e7326564ff81606990ae4bb9b7ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c02d83cf48e00ec5d6ec1a0ab56c20fa536d3e7b3b8c4fca3c412d83ae9d6eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84ddb9217ba9f2c4667854327b86d820781f8f15bd7f95cbd6073090f523f7ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `117979b17422049c499ea310ad9d0b8070a616021ae34f9ff90f58def42d9d8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eee00fbc2f5bca21a1929cc4939be5757e74d17b99b0a1a5b046ed2c37a20660`.

I reviewed evidence commit `4a6cdff` against Go 1.27.0 `src/math/big/int.go`. Pinned source reconstructs the low 64 magnitude bits directly. The theorem and independent fixed negative case distinguish magnitude from two's-complement conversion. Results for unrepresentable values describe pinned Go behavior.

I ran `go run ./difftest/math/big/int-words` on darwin/arm64. It passed 1,428 boundaries and 20,000 cases per seed for 17, 2718 and 65537 on each modeled width. Native replay ran at 64 bits. The independent control at `go run ./difftest/math/big/int-words/review` checked five native cases and five Lean cases per width and rejected ten incorrect observations. Magnitudes are normalized. Native 32-bit replay, allocation capacity and timing are outside this review. [Independent control](../../../../difftest/math/big/int-words/review/main.go)
