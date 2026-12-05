# Independent review of `container/heap.Fix`

**Verdict: FAITHFUL**

An independent reviewer confirmed the registered theorems characterize the normal-return callback trace and checked the pinned source. All seven comparisons (462,634 profiles) and seven controls (37 fixed cases) passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `ba8228a064dfd09186e4b3f8c2474e19f9bc097dbdf937ba2f1abd1edba72f19`

Independent revalidation passed 68,992 profiles and the registered reviewer control on Go 1.27.0 darwin/arm64. The sampled profiles used seeds 17, 2718 and 65537. The reviewer checked the normal-return callback trace against the pinned source.

## Current revalidation

The upward fallback runs only when the downward sift did not move, with the remaining comparison decisions. The controls reject unconditional upward sifting and resetting the reply script. Go 1.27.0 darwin/arm64 matched Lean and the oracle on 8,992 boundaries and 60,000 scenarios using seeds 17, 2718, and 65537. All 5 control fixtures passed. The claim covers normal-return scripted callbacks.

Previous fingerprint `3599a9c6f0c9da7dbf0eac6fbdbad04e44484e6189a50a98832db329e3cf5d3a`.

## Independent replay

The pinned Fix evaluates Len once before down and calls up only if down returns false. fix_still accounts for the consumed Less replies and the independent one-based oracle probes the same transitions. All 8,992 boundary cases and 60,000 seeded cases passed. Five controls passed, rejecting an unconditional upward sift and a reset of the comparison cursor on one case each.

The replay used Go 1.27.0 darwin/arm64, with 20,000 scenarios per seed 17, 2718 and 65537. Run `make diff TARGET=container/heap PACKAGE=container/heap SYMBOL=Fix`. Scope is the registered normal-return callback behavior.

The independent reviewer checked the integrated Down and Init proof additions against this declaration. The executable model, differential driver, and review control match the previously reviewed evidence.

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `99c34d8af1a18907887dafa3d9f3f4f2a814e9c7fec35a60ff507ed919d6d350`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `46a2b5ee664fe08dde380c262e96faf60ac5ce63b99bd46ba3e1449bfbdadaba`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `744471a212469a8d9993c80e77070a62bf55a305b1755f32fa9802c519a0f1b2`.

I checked the shared-source changes for suffix array Index.Read and the filepath controls. The heap package evidence and shared tooling match the reviewed sources. All seven heap differential checks and seven controls passed again on Go 1.27.0 darwin/arm64, with 42,634 boundaries, 420,000 samples using seeds 17, 2718 and 65537, and 37 reviewer fixtures.

Previous fingerprint `fd721b661da43b7e5865fda694b6bd7304b9cfa41d376b630b09b35b0af5b830`

I checked the shared-source changes for the ZIP package-level decompressor, URL UnmarshalBinary and filepath controls. The heap package evidence and shared tooling match the reviewed sources. All seven heap differential checks and seven controls passed again on Go 1.27.0 darwin/arm64, with 42,634 boundaries, 420,000 samples using seeds 17, 2718 and 65537, and 37 reviewer fixtures.

Previous fingerprint `fcd5de54c4e04e2efb628b4146b3ee82777dcdfacfeafb9e12a95b33c99385bb`

I checked the shared-source changes for the ZIP decompressor lookup and package-level URL join. The heap package evidence and shared tooling match the reviewed sources. All seven heap differential checks and seven controls passed again on Go 1.27.0 darwin/arm64, with 42,634 boundaries, 420,000 samples using seeds 17, 2718 and 65537, and 37 reviewer fixtures.

Previous fingerprint `1d84fcd8ba3cf885cdbe05626275b3488075f00aebfc02513df1097941fe0fa1`

I rechecked the shared-source changes for the URL joins and ZIP raw sections. The heap and shared check code is unchanged. All seven heap differential checks and seven controls passed again on Go 1.27.0 darwin/arm64, including 42,634 boundary cases, 420,000 sampled cases with seeds 17, 2718 and 65537, and 37 reviewer fixtures.

Previous fingerprint `7c8a28c43e3a624929bba73db5abab06bc99279ad6a6ce46ee88a0a259177d97`

The shared fingerprint includes the integrated ZIP offset and URL path-resolution changes. I checked that the heap models, Lean executable sources, Go drivers, controls, check helpers and pinned toolchains match the last review. The Lake configuration adds the URL executable. All seven heap differential checks and seven controls passed again on Go 1.27.0 darwin/arm64, including 42,634 boundary cases, 420,000 sampled cases with seeds 17, 2718 and 65537, and 37 reviewer fixtures.

Previous fingerprint `a278cb8dc5c382d76b2b8a12a104c5ae9a9bb464e48a2f0dbadd1b7a37cec2ca`

The shared fingerprint changed after the ZIP, suffix array and URL submissions. I compared the heap models, executable sources, drivers, controls and shared Go check helpers with the reviewed versions. Their contents match. The Lake changes add ZIP and suffix array executables. I replayed all seven heap differential checks and all seven controls on Go 1.27.0 darwin/arm64. The 42,634 boundary cases, 420,000 samples across seeds 17, 2718 and 65537, and 37 reviewer fixtures passed.

Previous fingerprint `8b5fdc79ab012b1cdf622b61ab284d969b1bdc1014b5e75dd803972a34eeaa4f`

I traced the transition from a failed down-sift to the up-sift. The Lean division by a power of two drops exactly the comparison bits consumed in the down trace. The reset-script control detected a mismatch in one of five fixtures.

I reran `make diff TARGET=container/heap` with Go 1.27.0 on darwin/arm64. All seven differential checks and seven reviewer controls passed.

Superseded Evidence SHA-256: `f568d81317b67c543508f34656b364a1759d254dfe065c3a0271cca35ffb78ab`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85a188199dfcb3b9a0794418666b04cc4f9bc299ff16fd16efd04787ea8fe8ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b8a5501ee1f09505240c6b7eff1f12d0eeff444e8d2a497bc3d091c1a2808f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3596751c98d0dda158cb1602e1e9b1b652c0712014be50fe642b15867d47ef31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84e76da239c7616b38f0e8e3ae3d75c1a0e739635824ad7386463c1f1a96faee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `042110d8d64f8e8200aa94cac9b030a79071eaecf83a58a0d2b311330d579a13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66e0c1867b0ec47f2a7bf62a52791b9d1bb3dee55300a44bb17f0a5e75428365`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6800093c51cfb915521d38ff3da52da01e37fac0f767e96ca652525aaa611525`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7732172a3f125c2c8bde626f5c13014bdb2bc0a8820265f983fea2494932caa0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72cfb3736f5ade2d2c23fbb5cddfab2ec9109602ff50e4523e9b096e8b3bfacb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `263ff8a72fadb0b16cee2ea0584551f69a91c7cf68dc86338163c4efc20a7fab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3bc31c31a987e56f25d62687fe855f2f6452c69045f8cf933c1aa3483e582f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acd4aab30d7bd92f821e8b9f23f494e8b3bb9ea1e33b646a3a07f0334d303b71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `863a1b53f55b1d0126d8c012594e6615fac626868cb1c8b5ca06e4e2fb8bd128`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b755038391fac1b3b34c850c143dd00a0277678e9734d667d86e1fefe64610bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fec11e501d5b04186e511d5115f1d795b62c8d0c86d6ce5fd5feac5bee9b5ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `175c5a1320091df866e4966feb4384cab6a94cd9ed0d7cf191a63f7dbf170e1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a3d987c9eb5fed9c554d9c008158875c2e348bd67d005b8951c70c987ff3cd3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d72583ce2b3357b00df2af40595d4a9e4f892cbfe50caa12d532b2ff28f90a9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d1809a44c4446b92b4c9c7e16735b8719d83d4f063c97773acee8ef51e5ce6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e33d6541f24a61c0f947ff8a55b11e3cd99441908a2e1bbf801f2116c79d5fa9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6baf4d20ccaaeea00d0ae20c81b575ac455e0ca247d40d3e19c66ca6a5b2597`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4efb676e31146c66ee03a7665ace54fd60414809394ab5277a98ce015bd3f3be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bb34ce32fd8bd534fac355a9986d16ee623ff930f8df0e4c7127c2e29e2a5ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `603b8338d2339be19b6fa0b507fd91d210835204e1affe9b508819ee8eb47d15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `593db805cca0eb09f9b6916fea3176e3b781631ea5fa9c038824e4cd38076b5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3b113f5a88a0c8df08081cda660cef5d5424a103b200d0317de0bfb2b733844`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c00fed06447f1954c153252ca796cdbc10ec9900b55a96d0e964ef4b63851980`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2fdba50c6a6c30d2110dff83c64de22a760e5532f5952246aa15d055516b4cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db9d86b7e9dce0c736b74f82d741aa45de0a6828766520cbb1169372de4d3e45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e8a27f47b923faf7e3da4cd8db5f9fcd3c480dece2481f882da611b950906d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eac07135d8025a2122bab36b7c76fddd80834bd7532844ed5011467f0dccda5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4227dafc298403892ec8cfdac297d855eaeb8a7c86d25957ea3ac0b2e6473fc1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0bd5968ef7e854e104fb9e6ff7b5c205e1b1b114e2a18b8cfca492ecab52345`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f114efb5c453967431c4ae39bc34a97aee68e93ac74b272b4ffe0b98732e210d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b7891f4b67fe832c1a7f013412e66ed7ccb8c11b51b8b621476ebf8027dfbe3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5adf5da29978a73dc2d7a9aa72ffbffc46ebee7d286532bf1c5f085b33d3e4b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8dc769bf8df55bbdc0820ce2225f3f08aaa19c7aa84ae0c0146c9e73a899d5ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `588ea4486d17cd386885bbdc3397923395b43aa7a56d49ed1fc4607b0873e8cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bb29f5bc1db103be400f808b0f6baf1ada82ce5e2d292111942ff28237877da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `416e8dac59e8ae0985b7a383ee8c3716e22a473fb60de2bccd780f99ce8ba6c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb45fbea9cd0a94abbc1eb94324f13239da055b31a44c663ff02078a9d80efae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d345b2b9a9caae8c74ebca9b1320692fe340b7ec1f3a8e69941530533574ea2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b16a542128d1103444e6610bb53d4a3af75396817252c0d574652565cbd48789`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `746cad2abc03aadb9a4feaa99014e320ee74c48cd0793be92d9ebdbbffdff314`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b1c1084e294d63c33660007e9d34eff75d898d4e8499fa246cba715f2f9a940`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf604cd4826442ac6c1086839f68d404e98479f088e8303a78cca1201904d398`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f37a22ef491f7435be4f56e6aae15f52d2318bc6a6a93cd4f9b51ede77f20c5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a463bcdbb4cf7c2dbd6f2748df7373f35ade2ea7fba50f77ed0dd58e460a6c56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b756226199af0ffc36f326eab6f9a32034f98af3cfe5abcdaac855e2f22c96b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d596076bd4fe7ed9b75414ffcfc71f5bd290f9dfff8c7d4f058d92ec355a07d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49ae3f95f4ae5c89f4a8bb29a82fe88fe279867a8f010027ca222edc0a9af674`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6a8adf313206aedf29c20a733a92413e886f0046e0420c76a900475076e0e44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54ad2b67de06eda73d496068ebfebc99a13156b7b4c9b31c0969332ace744cde`.

The pinned function obtains the length once and attempts a down-sift. Any downward swap suppresses the upward phase. When the node stays in place, the upward phase starts with the next unconsumed comparison outcome. Lean proves the two trace decompositions and the singleton case. The scope is in-range indices, normal-return callbacks, and exact trace order. Heap mutation and panic behavior are outside the general model. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/container/heap/heap.go#L83-L87) · [Lean model](../../../../lean/GoLean/Container/Heap/Fix.lean)

Pinned Go and compiled Lean agreed with the one-based position oracle on 8,992 boundaries and 60,000 samples with seeds 17, 2718, and 65537. Cases include lengths at native MaxInt. [Differential comparison](../../../../difftest/container/heap/fix/check.go)

All five pinned reviewer fixtures passed. The mutable heap cases exercise down-only repair, up-only repair, and no movement. Always adding an up-sift and rewinding scripted comparison replies before sifting up each failed one case. [Reviewer control](../../../../difftest/container/heap/fix/review/main.go)

```sh
make verify TARGET=container/heap
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run difftest/container/heap/fix/review/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

## Independent re-review

I checked the scoped model and theorem statements against pinned Go 1.27.0,
then inspected the current differential and mutation control. The model
and its proofs characterize the claimed callback trace for this declaration.
Delegated helpers retain their own proof obligations. The current target
replay passed all seven heap comparisons and their registered controls.
This verdict covers the trace and value behavior recorded above.

## Exact independent replay and proof gap

The current pinned Go and compiled Lean replay passed all 8,992 boundary cases and 20,000 each from seeds 17, 2718 and 65537 on darwin/arm64. The five reviewer fixtures passed. Always sifting upward and resetting the replies between phases each failed one fixture. [Comparison](../../../../difftest/container/heap/fix/check.go) · [Reviewer control](../../../../difftest/container/heap/fix/review/main.go)

Changing only the private `comparisonCount` case for `Less` from true to false preserves all registered Fix proofs. It resets the script before the upward phase. On exact input `1 4 2` (index 1, length 4, encoded decisions 2), pinned Go emits `len L:3:1 L:1:0 S:0:1` while the mutated Lean model omits `S:0:1`. The current theorem uses the same helper on both sides. A theorem tying the first upward comparison to the exact number of preceding Less callbacks would cover the missing relation.

## Independent re-review of the reply-cursor proof

The repaired `fix_still` theorem specifies the remaining comparison replies using a separate cursor that consumes one bit for each Less and none for Swap. The original mutation that counts Less as zero now fails the cursor-equivalence proof. The exact compiled replay passed 8,992 boundary cases and 20,000 each from seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. The five registered reviewer fixtures passed, and both native mutations were rejected. [Model](../../../../lean/GoLean/Container/Heap/Fix.lean) · [Reviewer control](../../../../difftest/container/heap/fix/review/main.go)
