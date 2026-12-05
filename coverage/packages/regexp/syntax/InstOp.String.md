# Independent review of `regexp/syntax.InstOp.String`

**Verdict: FAITHFUL**

Reviewed author commit `f56c74f` against Go 1.27.0 `src/regexp/syntax/prog.go`. The generated instruction name table starts with InstAlt at zero and ends with InstRuneAnyNotNL at ten. All other byte values return the empty string. The independent fixtures reject decimal fallback on seven rows and truncating the last table name on one.

Pinned Go, Lean and the author oracle agree on every byte. Ten literal reviewer cases passed on pinned Go and Lean. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/regexp/syntax/opcode-strings/review` after building `godiff-regexp-syntax-opcode-strings`.

Evidence SHA-256: `5493d814ff9b890cacfc98edc0d36c260ddd61ee5fb3a551a1e75217c20693aa`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `19183b55744e3144b61dc78d75fadc2ee8b3c8d26267f28841360bff14de2b1b`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0b7311e6111dc4329c7b97a441aa1967f532aef55d57455f5284dfc0cd2c3bab`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4461674bdf8090c253d45ee0f4c8ed3ff39eece0c6a30ecaeb4c8a9fb384fffd`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `69f8fa1fe9c6e104fa09c0b8eb8f6232181b5aa6c1da59f268408f8a2cd874c7`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `eb2a9e561f1eb8c7c8087175dd7bec20e2e0c6c493a9bcb00c13e64958426635`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1da435fb168c1f7c9c2d9ffdc31b9571e7c7c6642858ad0e5fb1507d62d72ef5`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `1684436286fbc2b9ba235fe7e2181d80ca5b718a51bd59561b265592744c7ccd`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `a06c159b798cca64c0a377ce61870d649b08129708b2510310868dbe11ef65ee`.

I independently replayed the registered comparison of all 256 opcode bytes on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed and reproduced the distinguishing cases recorded below. The scoped evidence matches the integrated files. Previous digest `da3040e1cba67e05ccd85529581194169bccfd1eb3c8686f9343b58cecf40aa4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b178719a99a145fc2c1680296c396ab75385216a2708ec3b5b9557216c43434`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2a43a318865ec0f76259bede14ddc7c544551c4bbf19a6eaa4e0ad0f597b340`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cd1141827ad5d0aecb23051430ada864642361dffa9d362d716df1e37f63503`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cf21fa1f3dc1eccdb4ee4ba8fd9c71ff138612f0db4165beffd7aea7e0f9f7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc83e06bd75a1cfd1f3d27dcbfb78985a733efb640f180433d505823422253a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3558948bd4694488f82931cab44a7fb549beefcc92d629b15a6f1ef1f64da7ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9cea5974b0879bca1ce5a85129e5782f6f1c5281e944d22c104f03ea3f54526`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca0353671d196b5717894cdfff4981565313e715ae3cd5f36724d7ac7607c364`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ec77f31b94f3fd52fb75401e83b1e0295e9957f84efd71542bc8f7e1b8641c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f379ebbf6c7a5fde93f7402ee42a2a9497d5ac367808a5abc6bc79224819313b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd5757f0db7fdbdbc649100c3335bdc136ce0d68808015fc9a88c1d58f6e7c44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `228c47284ee2098968addfc36b04891d0b83e02eb0d10d49e7be7dad5be381ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4060e8d892b855952a2a09562bcea852719b57c2a123075dc9f285b1c33254c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3b03143c4cde08a049e278ad1462b9a3618d3574094ecbff0db54360c640c73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fc64b5eeb4e07742e33eff4a6cbb49911d3c5744d76a6381022e12f2d77f0c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2ee1aceb3ad7c5c4689b7cb50b645609e0eb0e5a8e39573a7ee6de560d8c5e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8eb8492f2ead715eb9f6d1643176d447d9e5bfc102f35e828d745fcf99689da7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97656713561be4d0a0adc7e4da6704578dd33d471ff4758b22af5f592f41c234`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5efbd2a8ec1f7fd0bd5f2cc7485e7fc1cd6259e9427012e183d6d813a320425c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea2883aaa5a5ce211b54b75f312bc50d0ddb43043e6b2725db6ef1e139320860`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea125ad7a9a55af583fafa0181e635b3c08fef7225b0a6851876a106ffa2e4b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2de7f67d4d05c388d2c3ba802d60c8cddf5d5762b782c6a32fe5037e6fbf79f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e5bfb06d0f8585f66044806f6a2f2302e7baff6a5fb3761dd0743d9b8a744aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc31875a904428a767c865ec24d018a2bf68f22f8ddac29fc13e3af3a3fc22b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b050feeb4a9041e929119846cf37c6b9e5902b7798fbfb665643fbc3e92cfde1`.

## Independent review refresh

The Go 1.27.0 differential and existing control passed on the
integrated target. The two registered theorems characterize unknown
opcodes and the spelling of opcode 10. The other ten names remain
unconstrained by those statements. I changed the first entry from
`InstAlt` to `InstFork` in an isolated copy. Lean 4.35.0 accepted
both registered proofs and a new equality asserting the mutated
result at zero. The exhaustive differential and literal reviewer
fixture expect `InstAlt` there. A theorem tying each known opcode to
its exact name is still needed. [Lean model](../../../lean/GoLean/Regexp/Syntax/OpcodeStrings.lean) · [Reviewer control](../../../difftest/regexp/syntax/opcode-strings/review/main.go)

## Independent re-review on 2026-12-03

The new specification checks every byte against a separate list of the eleven pinned instruction names and the empty fallback. The kernel rejected the earlier opcode-zero mutation from `InstAlt` to `InstFork` in the finite table proof. The author replay exhausted all 256 inputs. I independently replayed the ten existing control rows on pinned Go and Lean. The four recorded rejection counts were 7, 1, 1 and 2 across the shared instruction/opcode driver. [Lean model](../../../../lean/GoLean/Regexp/Syntax/OpcodeStrings.lean) · [Reviewer control](../../../../difftest/regexp/syntax/opcode-strings/review/main.go)

Reviewer replay used Go 1.27.0 and Lean 4.35.0 on darwin/arm64.
