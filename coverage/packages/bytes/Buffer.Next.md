# Independent review of `bytes.Buffer.Next`

**Verdict: FAITHFUL**

## Pinned replay

The full `bytes` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Bytes/BufferNext.lean) · [Comparison](../../../difftest/bytes/buffer-next/check.go)

Evidence SHA-256: `33dedd6a29b51e47336995c41e47a4453c8610572a91388dc9e35e76faae5fe3`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d3c2871fc73eebe04369a439ce03202b3826b7415117ce6659806b139b902eb9`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `39d5806d0c4f887abffd97b88c29104734eb1f30b18807fde036f69a5f051030`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `98b7c96de2c3eb09af71e03e15f0178539dddc22bd8bfd14bc35afe8d83eaf9a`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6289e9e5bff2db7d741c29dee1a05c5d3a47d51217c9c582508df71289165df0`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d23396194a9db0d7d1c2e068e3d5064e37b74f85a958501062d32f9df8fb0f63`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4984a29465a5c33f2ad3d000aae4951857d3ae6735d0e963ae88002382d2eb7d`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `6a779ee790bfb030cf4a191550351bf50dca2b6b0166a8ce690edec23c0f858a`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `69bf3d8b77cbdc2032a25c76938d06232ed4b9fbeb6c390759583891c178b412`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `19b34f54a3067c6b17d15f334a0c11c60425e3d152d34ed3a52278fe7bbe784d`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `c5d5f522098d65ee3d23fe31147611bdbc6daaf3222cd14eb6d1036bf20fba38`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `21602208e6fcbb2aaad12d4e014f8ffb94ea619bf9436edc9bdf91d22e5814c3`.

I independently replayed 11,056 boundary rows and 60,000 samples at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 in an isolated worktree. The registered control passed with the mutation results described in this review. The scoped Lean model, Go comparison and control match the integrated files. Previous digest `507a2cf9b0ebb293c9f2f7bb042bbf94266e178f2b44ed490dbe9f5c9d66671c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b67ba66555615b15b9cafb04417592fe5b2ffcec9fbac836a96de1a8e5f79621`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc25ea1fcab30e3f530a4b754d67e0beb89b0e63e1012cf8bfcc7d343ba212ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1468cca672cb01de650e595f326c5ad6e89b0decb1b30457a60a8b6b2b6ee485`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0ca5b22e38f7994b4103345dd8aad13fb45cbfc07dad696af7e5169ed04c161`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e51558acc1d4405a1a60358c4b6ba4be0570a478132843d453a6832e9fc6466`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5ca9a21cf56f8b487b89e3eca3625d6964eddb8f6b0636e136b3a74ec69b6c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8f6e7a1c5ac6e0eeb105dae25f4e02cf60a1e12301256ebd0b050b72ba55883`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5537cdb4ba1ce1e2c7881f608886a39dc47f7876206feac6f147c164fd10879f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e23da5dafd805527df4e26e7b0bb6e74b591b45eb837afe2c6858c9b84474548`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56415c996d7062363dfdb2a7ba681e97f6e8d53f3104ea7ab35a5fae232a59d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a9f55bb7b7ec01c844c62a3a82afc05581021bdcbacfeaecfdc6bbfcd7770c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `228877246741913962a75a43f3820f669c76defc3d5efff71e8a6704e4c1bb94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0dcdb41cab4e3211a35c9db15ea81e852f8abf0d92a18d618a2e86efc921a26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ca823e4f87f168bac528d3a76063b5a2bec8878d266422d9f18e59f94e794cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c60ade054acb4313f7a0ee40daef54a6ca349fbd1d31fcbb53630d8b2472ff3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90264eaf07700e7dc643357ee81f73a99f4b3669b3971e9b72608e24fd876318`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0d9ea19521374a1705759c4006adb9f485a6baa5188d1764b67844310a3533f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c51104b40894aa455cbc49d0665837d90764012dd3853cf8fef159131378a227`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `935b4f303d86c1b9f6cd7715a0b4ebd18440187d27d180241df34ddde36e73ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `060465a262120e45a1aaef2b1d079f7ebbcec99e42e3fe2b5c94b32394006707`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a70e3eec4b3f546c9699f0bd9e23362d5281b563023e1a89e2907b3970777678`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d96ef9810462e187133af01268ddc1907da73d8e3f2bbad3db03ab8e62721f89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d842184414cf81ec725d16ef8f63c2752a375d4963d8a05f28714043c2bd452`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23a445d9409ce0a0e4e2b144237b4140116dc3e899e94e93eebfa0ae559fd59f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0448392907a6a9faf44cb4217e6f8b6de3e981bf421db9b459efd9c7669efd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6ff7648dc5fbc34f83add8eacd1ae45bb5de9261eadb44cfbb3f3ccd8aea022`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d505bf89936951284f4c44416a8d6cbde08ec213ed4e29687c78805127889774`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e43bc1bf930ecf5b2e86245d411e578117ec0894f0457d153e01b0fe806d0b9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4045c33161ac7b1a7cf2f2d7820f42cf57238b13266918d10d7273b95a5d855`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d48f5ee8ebe221205c4543052fd3e85ead63ccc312da8cd99814075e24131550`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed30af98ec9d54382b739fdef93e9e850dc919735f30c98e7c3f45ed97b3144d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d48f0accfa2ca6a86ee15f1c2b737176e292f98b3c6d730a7759add422e016d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f51bd99af76bdb87ec16d09b0199d1b2d04730713d7dbafec777fcf83b0a7f32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ea1e946e976e3226b3ef5c2cb4ce030472347969668b590053fdc86dad02201`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d6c220192147628a89950f428734df6323a1aa90c1ae9b6cb09170320ad9327`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fcd5847dce4942c377f566aaaef7c8988520997a6fc16623094d9b71f66220a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84c412919bf91fe0573b0f3641377e000753c59fec1e7655268e9063cbfd7a9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e05b7ce58afedab31da955011b753704cd5df1e36f4d7cae871c0ebd5a87c419`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df3b2d870ec76ef86b3f4fb3f6c30e5a75415fa2f27d5caebd81c52f8b9e59a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9365f1447068fa4d432b96a811e817ce694ef6b7c41ab176d1d2853c91c8d6c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `635b2b67185dfef04b3d559c756658d38d70704e5b0dd59a7140aa2a5f5ef799`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5aab8bbafc233bc9e25091624da3d59be0740422600f74cfa82e3e0cb1cf2b86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ad6a4aa2817973bdcdc28290c68bbed8fae23d095ee29f0af38377d13f13a19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98d6cab71c92a604a0f96d860d6899b2c62c78cd52ec5442b4157ade06ce977d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `702347f70f118c0206eb3a6318ab0e6544819b4bbc055f3eca56d0473533b94e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9782215abb63f3674d8b4ac8f0c031567a768d6e0257ea193d578dbfda798eee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a576cc640bd54325a71f9534a2ce960a7733908f618a0d84a805924bcb0f251`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87bb8be2473705a5a23daa697cf20a97926a4f9525a72474cfa63fdcf472982a`.

The pinned method invalidates the prior read before obtaining the unread length and slicing. Nonnegative counts are clamped to the unread length, the resulting view begins at the original read offset, and only a positive returned length permits UnreadByte. A negative request triggers a bounds panic with the offset and backing unchanged and the previous read invalidated. Nil receiver panics are classified separately.

The direct darwin/arm64 comparison passed 11,056 boundary cases and 60,000 sampled cases from seeds 17, 2718 and 65537. The independent control passed 18 native and Lean fixtures, including the signed minimum and maximum, exact and adjacent clamp boundaries, empty views with retained capacity, and prior ordinary and rune reads. It mutates the view before any subsequent buffer operation and checks that the original backing and reread byte reflect the change. Copying the view, failing to clamp, leaving the byte-unread flag active and leaving the rune-unread flag active failed five, five, six and three fixtures respectively.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run ./difftest/bytes/buffer-next/review
```

[Model](../../../lean/GoLean/Bytes/BufferNext.lean) · [Comparison](../../../difftest/bytes/buffer-next/check.go) · [Independent control](../../../difftest/bytes/buffer-next/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
