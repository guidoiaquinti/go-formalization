# Independent review of `bytes.containsRune`

**Verdict: FAITHFUL**

## Pinned replay

The full `bytes` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Bytes/ContainsRunePrivate.lean) · [Comparison](../../../difftest/bytes/contains-rune-private/check.go)

Evidence SHA-256: `1a72e6f1612a3da42b896e6cea7deb08fdba6d6ba1508320e4a9f08593760308`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `84bc1c8c25e3aaedb3fe957962107b348c015b699cffced0194a86687800cad6`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `115d401a3470fac398ef24eadef8473b6e080c2cea5524a7ee0ea65c74433a7b`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `dced2bf0ae64957b284212598c1e1b800453831b49bb7cf0a5a7001369dbd8a0`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ffc86cc7f56397afe5af1b10dccc394538b06f188879c042e23e16dc59b6aa86`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ff97ed09dbf15764185ca7a66ee62cf88437435258c5f035997617356dd6414f`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a0c6c5791e953ed1c8bf7ea84754d15fdd7759f0dbe072faf4beb61ae5d243ad`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `1ee39a449915251967f8ae5e2e4e517b5ebd048ebf97a09605d81dcaafda632e`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `96f27f48e81a591d684e032f9fb0f7fee7fc2dbee5902a1a3e0411f17757d357`.

I checked the pinned declaration and its scoped Lean model against the previously reviewed evidence and independently replayed the registered boundary, seeded and reviewer cases. Go 1.27.0 darwin/arm64 and Lean agreed within that scope. The control passed the distinguishing cases recorded below. Sample seeds were 17, 2718 and 65537. Previous digest `5f1c56e257e14b92cee6f145b5c1d253679e745de758afcf20cc75385c7a7a5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c63f6c09efd5fb48b5c4f822770f7ce3365c3b8b77ec9135f43945b21b49a37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18257a869432dd475d1ba155e8ded3df78bc9e11e06c23d656b7114fd69391aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fe32cf451e47812b0e5f33f32d82d7dedb3082ca710426bcaa8cf12303c0987`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bd1eb48229704df2145836aaa97f29c93299c1ca76a95c37927a83c337fb227`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72f6cce3288f1121f0020bcb808524494032784dafe6f8ac2f778f34f30e6fe2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2530b5e818fddcf55f651a29a9012ce318952b6df160b4382c0a886454518e1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1f72037e6ec9ee9c7f2d256fa5edba29ca8f201bb99b6f55cd5bd67e01b6fc6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e56a7bce1780f034c8868936e2ae5cabe3c556e3d8a58ab33e24160a90fef7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1906b2b314373da73eebdd0d2c67bafe70628b06ff47b4b3ed5ea6336c24b61d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8f8e2719ce9457d370f6e8cffb2d88f1d349113e168a807618ee4d649523296`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e86ba25852d1cd12a4e84d2b7c51256eb231b24d586488f8e3c4aaa7a2891fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `524f96ac3505bd1e65bee1569cf65f8b265ae075b612c44c7b5078042ae9a70c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fb42839dc57aaceaba6a4c113bad4bfa71cbc06a24c284b5b5c99a22a8881dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `828dfb570dcfe48797fbdbe4fa6ffd7f82996b551bca1d6a8dd1e2f17c8c0472`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fa36383bea59dd4ff9bf9b918f0f2ab5c75b308d41d1ece42abfeae85433685`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27f44459889ac61e68a34ded150bdcab35720d064c4fd7b6094cfcb0067e7f1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e72faeeaac5921ff289e6cf750bcbe8f83c8f5869a32d8482556b5030fe8a653`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ec339673c28b50b523a0307ac78d1dbdb58ebf71f406e4bc66fad5c82d275a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1006fb7ad3ef24a2d38304a04693f477357f213a56e5c8c8f273c75061cdd04d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31c735178c8bac80abcf095a36424143107377e379fb636f741407a710394259`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9adbb84eaa23dad683b14b0d3f3c682fcd52447cc9fc1801219b6cb7ddd2227c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b635ca1c02375828ab9236630d7259819cc3fe0d0feea012576d7d31fe3952d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d84bbf811b80c5fc50f31b3b73b2d8a57f80ea9120f88464428cacae64a15c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80ea22f41e62c80e0ac1868a0bd204935a745bf05893c0549cb2c3da240808d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2940243d2c0a2da0906e74a956d2806609be414b9529f381b374401aacd7e1a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4f3b26731080fd23c3dcdc37c24fd912e2d700dbb53b3d2d134aa2c288ca261`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50652cf15a490159c62e6202c201c0dddc97a5c7547f7daaacf753cb0da7ec69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cc9b90d93823556c57f7734777d7f7d409f2f7800969a34da80c4d502637d23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ecd1c67e444c21747b0dd22551d357afe310703001ef077d393a20b2c878206`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fff1e0801500c88715627cda1d537644f589976c56525afdbc1cdad8723fcebb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df133fb2b7cfb8899259f3a304731e89e09b09f98ee226b145e0684f8873e481`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b3e03659425afbe35de4f36c99b4ef8d6451071d27d40f077ad99ddff414c37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fa35154571a9ce23b4a50e2bc4f50904803ef73d76f74f654d46a6871ac30db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81c34954e04e3ef93ca8083294879a4458b74e8e3eda041a93a3b2b770313ba8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cab25d4ff98237f3ef8dbedd03afaa16fa9748598f69c5d6b1bb7f77a07610b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ac38f53c97f437938a9571c5fbbcb3a0506f3d73033b3d0a397fe95166a88c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d44ef0bcb3ada836d0954bd6c07538d26566d4312e81ec95b81c2e03b2295eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7e8ea743d5872d66e68dbbf0b2946fcbabd4d2ab4bf84c1b8a1e01048e5dc3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad7fad81bb150bf462511e0fd986c61ab201a2e4496fc11ac88e30c8cbe69fca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1445906880aa1a544021c1569be08798f33c8c8ecd09281dd812fd8bd463e822`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0f42577033f5c801b37d0fa4ec64f6829626cb554fd16838fca30b81ebcf852`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8159eea1a09b846f5f8035df629de144b1b79ce091c0a24aa90893536f199ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b3528e52fd5bfb16bcef9e1ae07f78bb7a439743343e0a5550045e2dd7f3d93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47146adc581cbc30ed32fd005bfc84fecf5c8324c119bb92566b5b9661ed1c06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d63a82184b95b11b9959c29d1df9430700c36b98aba4b8952bf4f91210343fe3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01fd220d292dca26bf91d8f49b647d3b9a62a1fbf660b4e257297d66ce477e61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a69842f62e90d6f6549a4838d01a703bc436268e46219e8e2edfd37edb9fa20d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de852423f8fbc0a81687ec58820e58fb7f0d6761a31ebcf321cad570bd4d4a31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5079866760e4e8ab3afc8c3b5701789572b24a108c9944fbd772e60caafafecf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e8531c299c35f315a4b7910073c16a247772c3fd268edc950ec0f3732ce2e82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84bb4d917d2175d3c216f10a0596de4661a1f9dd8d78fa5a25ee00c1987b2c2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4cc710a392d5efea207d1b1ade962039252f33da168ea2c135ba4935bc9b0cde`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fa6f432f839fbe3e8639918cbdafa1c3c7fcf8740a815692b1018069160a0e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4d253297f7eeaed9ddecb78beed1cf20f486487c5e6bd6a31acc64fe15275dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ab225b88ed619743bb91a4f5865c92ab7ce283f1f678e42f243053ff5df21e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee15a0bfd138df6d1a26b5d3fd02b7dffead1ca357bdbbaac5e3bf765499c276`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93a45a5636606ef710126d7f363554cdb72ba9b6988e23695fa30771b68efc72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2d629141b88ac2c229a2bcb184297e6a41643c2f063e5a1851fb2443e5078f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `832f3a29c4060f5f20096bef6d7f9a4ee7435bc1f6c8c2044da5b8af384e5133`.

Pinned Go 1.27.0 bytes/bytes.go ranges over the cutset string, comparing
the decoded rune at each step with the signed input and returning at the
first match. The Lean model reuses the reviewed raw-byte string decoder,
consumes its width at each step, and preserves the recursive match rule.
Its termination removes at least the leading byte. Theorems cover empty
input, a decoding step and its recurrence, and rejection of negative
targets. Malformed UTF-8 yields RuneError with width one, while a literal
encoding can also match RuneError.

The author checks 11,302 deterministic inputs and 60,000 signed-rune
samples using seeds 17, 2718 and 65537, with an explicit UTF-8 decoding
loop as reference. The overlay calls the original private declaration
and bypasses the public bytes wrapper. The independent control exercised
19 fixed private Go and Lean comparisons on darwin/arm64, including
partial UTF-8, invalid continuation bytes, overlong and surrogate
encodings, literal RuneError, signed extremes, and a valid match after
a malformed byte. Replacing traversal with an encoded-target search
failed nine cases. Deleting malformed input before traversal failed four.

Run the installed control from the repository root with
`GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/bytes/contains-rune-private/review`
after building the model executable.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
