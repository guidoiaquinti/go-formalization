# Independent review of `bytes.Buffer.grow`

**Verdict: FAITHFUL**

## Pinned replay

The full `bytes` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Bytes/BufferGrowPrivate.lean) · [Comparison](../../../difftest/bytes/buffer-grow-private/check.go)

Evidence SHA-256: `1dafb5bfa23fc3abcf42cbd13cbe18c4933f5586c8be9089ee516307894231ac`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `150553c90eb2b3f787d233cab96a276b97dbeba726db3eab4be0ac2ef3ddd00a`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `dda072ee9530e2f2e737c9756ccdd34cdee48d61621179ec5403c1c63f0cde50`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0e80fbc9122c3b2b38e44c39eca570eda0029abb3165e7aade739c40e001df07`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `24331b36acdee87ed8211004670e4f99152a8e94ba7b51f4c4796e8b4e253137`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5749d5c1cde6ebac9291e38b02b73d854326a52e11694f467d1db82b4617eb4c`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `855396d61b3c2bf099f90c8882ab8596442cef9c94b5ebf2d25d11752534c8f7`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `0eacc5cb06ac1aab17a7e987bbf55f971908c41f8ba2eabcf34ed6759a2ba571`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `6300d555fe4a4a11c82e4ee15f34a6da927d23713b979ecf7c1743429708e4fc`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `25e35abec9a816551c4cf05e226289db147424b010e922f95e6789a915cae813`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `8e755c31ea90963ab9ff61d790143d2ac4dc81eb24cf850933143673e9f507f9`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `5703e939009ac5df065473c9dd8abda9d19be2955dbff8e119e54d1627a3590b`.

I independently replayed 43,165 boundary rows and 60,000 samples at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 in an isolated worktree. The registered control passed with the mutation results described in this review. The scoped Lean model, Go comparison and control match the integrated files. Previous digest `1ccfd256891e067d953488c1721c1e4f3d3f008897ebaa227b7bb9496d3f9c8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f12a50581ad7f0f049c0d33f1f594b39a121e3e69b8b02c5cfa245a76325f5d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f58adf76b0c6c1252defa3f310d2297d6230345472b6658ce5451c5e97d8a2e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ae7cbcedcdda99d4776f2de9c56b66c8ffcb81fd088c0d54d4698949c2fb6b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4140c549e676f104d45520ef699dbb5441a5e43687ac33d115955487f5f8fba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f7d9079bc22b2f1c18b7afef45a78a4bc538d15bbb5bacebf10e48de332d9ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09f488c00fac6de315d0b91a5a4b69a1ee61db7cd12984cf7092e26566f14dc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7cb5661eeef33f0ebfdf84e9069d154c4bf71c4aedf0e5ceab07b26aead91ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afba449444fe851e69cecb451e4ae20dfc6e0bcdecd06738f3aa8f1a4d0635aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff0380f05dce1ab23e663ca5e786ec3e55a1cd5171915877d7bf4bdd70035811`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55efae6c3911f88366ac5ac0ca61a765c21211a57fc3e7aad0a867fc52906b85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d272bbe10a1fabf34ebf53d79c9f9f826c5f30251c6b8f9f6ae37659bc18fadc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0eded60fa7637ec4d6b94676d90b4668ec008e293dc24aeb2cda109b0a0233cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `baf4087ad62a335ff8e98a21211e3454acd3962148abcade29555233039d5981`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `730a5ee05aaa18c5a2f10ba7622c3e1ab900eed66fae8f80e303fb41babfc4e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02176c8aa56abf784ee79dc1d6b91b070ed11b4f8165226c3d8439dae1d9b61a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df861be6881fd430c953ff0e0d1c6257e51db715615a7573607c8c5bc8122621`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e4c807d7ec81c204b248902c6b5d31d8ce9954804a2f5e9a0c4c5361a7b185b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6bb5a27f52bf00c78f958f84ca632ab1bc09858818d8ccc3632f2a160f1666f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a3d2e6c42b62791cf5ba806368138ee4c205dca91be25ff62071b2369ef05d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aabbe5daa6e22e0e8a1ee89c81a7e095086a2ec5c9d5bdff5227622457524d9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a1fc6c7d1eac8117b84d3fdc87e6a1af43a7bffa00d57b408f1c4aba4eaaa75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `abf3cc65c8fc913a4ffc8e166f9f4f9dc53e96f2544569753adc76297c5011dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f964835434ae3cac12de29ae9322cda53c8a9ac1bf10eae3b5c1c10b2c3e5384`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da328681948128d1cd9097a98a2673f69d434494825a729f21c67c2d929892ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03a458d92d27bf862f737bbfb02f0c031e46cc2bc7bb9aaa54d6b902f6f173c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55c1e8794345b79379ae26b1e226cac42e665e471d22d9a92a25c5e91a4df8e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02987ce9d4ce8c4dc57a14a0d408d650226eeb7dd21ea1a1e5a653663c133ba5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b5a7cc512f1d8d04117edf017d0d20330df9290c77712f941ce8333ae436034`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe9fc99bbcadcf3c0ab153c72a7934055ee0ef9259df39df2f58a44098320675`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e56d68ee811202417b7f64866bcdc1e607da0b9a8ac10027f6f42c90c6039c9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0656005b54177f29bd86efc1957759406a118c8fa4e016cfa31ed2958c47a2e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6ebfd7a2b7182dabc93d220f1e3c7988e0b6248c98b48d9b04fe11985ed3a58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fdbbe9d507ac2351a35d6bb7e96a84b54226701231c63bca852b199a3b2d743`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11b7713dcf579ab015c659a4be1466c325c9464ed3035baa405da2fabfdc3de4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4b5add10d9b6ff383d7f7cdecd094110417b798a8cb86d6a3a80f1fe6d1a966`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e72f6e2ef3c2e63b5f50e5261d535a8a14f8026866bbf9491ae1a64428ceae3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90e7b45ca58b00df9d790ad88f08bed7139fd68dba80deee99ddcc1d4d141389`.

Go 1.27.0 resets an exhausted buffer with a positive cursor before testing spare capacity. That reset remains visible if a negative length subsequently panics or if the explicit growth guard panics with ErrTooLarge. For a nonexhausted buffer the signed reslice can shorten storage below the cursor without changing the previous read flag. Successful growth returns the insertion index and exposes the reserved bytes. The model's use of the public Grow model on the slow path reconstructs those bytes from spare storage after the shared growth branches. [Model](../../../lean/GoLean/Bytes/BufferGrowPrivate.lean)

The native overlay and Lean matched all 43,165 boundaries and 60,000 samples from seeds 17, 2718 and 65537. Ten independent fixtures matched both paths and distinguished reslicing before reset, rolling back on panic, and hiding the reservation as public Grow does. The cases exercise retained aliases, in-place compaction, new zero-filled allocation, and native minimum and maximum counts. Requests beyond 512 bytes except for the explicit overflow guard, allocator failure, and invalid starting geometry remain outside scope. [Comparison](../../../difftest/bytes/buffer-grow-private/check.go) · [Reviewer control](../../../difftest/bytes/buffer-grow-private/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
