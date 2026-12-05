# Independent review of `container/heap.Pop`

**Verdict: FAITHFUL**

An independent reviewer confirmed the registered theorems characterize the normal-return callback trace and checked the pinned source. All seven comparisons (462,634 profiles) and seven controls (37 fixed cases) passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `2ec253cf21aecb9c136a5299cf2a0a81781316ff293df6805e2df5f92bb3b782`

Independent revalidation passed 62,072 profiles and the registered reviewer control on Go 1.27.0 darwin/arm64. The sampled profiles used seeds 17, 2718 and 65537. The reviewer checked the normal-return callback trace against the pinned source.

## Current revalidation

The trace swaps with the former last index, sifts the shortened prefix, and propagates the callback result. The controls reject using the full length or replacing the result. Go 1.27.0 darwin/arm64 matched Lean and the oracle on 2,072 boundaries and 60,000 scenarios using seeds 17, 2718, and 65537. All 3 control fixtures passed. The claim covers normal-return scripted callbacks.

Previous fingerprint `d31d5d5c02fe64717092c41c70dbc0f8ae442c0f766989698479ffbedf03d443`.

## Independent replay

The pinned Pop swaps with Len minus one, sifts down below that index, then returns the interface callback result. The model and independent oracle use the smaller length, and the empty scripted callback case has the signed Swap(0,-1). All 2,072 boundary cases and 60,000 seeded cases passed. Three controls passed, rejecting a sift including the former last index on one case and discarding the callback result on all three.

The replay used Go 1.27.0 darwin/arm64, with 20,000 scenarios per seed 17, 2718 and 65537. Run `make diff TARGET=container/heap PACKAGE=container/heap SYMBOL=Pop`. Scope is the registered normal-return callback behavior.

The independent reviewer checked the integrated Down and Init proof additions against this declaration. The executable model, differential driver, and review control match the previously reviewed evidence.

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `fbddfcf269078fe7680096095f870756ae806edba8fb48bbfa51be31a29d2444`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `7693baebd0a8ad914f3dc24dc40f538c8186619a6249c1224bbdfabbf15b1ad1`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `c00c22859525db621f1a4f3caaebdb6ad9cd7f1b8b0696c3448cfb1867a77a50`.

I checked the shared-source changes for suffix array Index.Read and the filepath controls. The heap package evidence and shared tooling match the reviewed sources. All seven heap differential checks and seven controls passed again on Go 1.27.0 darwin/arm64, with 42,634 boundaries, 420,000 samples using seeds 17, 2718 and 65537, and 37 reviewer fixtures.

Previous fingerprint `a6067a8446c6041555f4baebf3c512e8b5f1c018fa9152e4efd2c3339dcf1830`

I checked the shared-source changes for the ZIP package-level decompressor, URL UnmarshalBinary and filepath controls. The heap package evidence and shared tooling match the reviewed sources. All seven heap differential checks and seven controls passed again on Go 1.27.0 darwin/arm64, with 42,634 boundaries, 420,000 samples using seeds 17, 2718 and 65537, and 37 reviewer fixtures.

Previous fingerprint `f2f9e7f03bfb342a06973c9b157f380bc8e0c867fb01566c107404cbf7276809`

I checked the shared-source changes for the ZIP decompressor lookup and package-level URL join. The heap package evidence and shared tooling match the reviewed sources. All seven heap differential checks and seven controls passed again on Go 1.27.0 darwin/arm64, with 42,634 boundaries, 420,000 samples using seeds 17, 2718 and 65537, and 37 reviewer fixtures.

Previous fingerprint `f172bfc2bdd437ca333ae4b3139638d640d0bf944f7e9e2615358df3bde8e625`

I rechecked the shared-source changes for the URL joins and ZIP raw sections. The heap and shared check code is unchanged. All seven heap differential checks and seven controls passed again on Go 1.27.0 darwin/arm64, including 42,634 boundary cases, 420,000 sampled cases with seeds 17, 2718 and 65537, and 37 reviewer fixtures.

Previous fingerprint `2c28546dd88cc3c1e254621a351e7b6901e6187ff2f851fb0690512df1ba54f6`

The shared fingerprint includes the integrated ZIP offset and URL path-resolution changes. I checked that the heap models, Lean executable sources, Go drivers, controls, check helpers and pinned toolchains match the last review. The Lake configuration adds the URL executable. All seven heap differential checks and seven controls passed again on Go 1.27.0 darwin/arm64, including 42,634 boundary cases, 420,000 sampled cases with seeds 17, 2718 and 65537, and 37 reviewer fixtures.

Previous fingerprint `bf203b79743b91b500d4438d59d502399ebe1d90d8dfeae98f65059ce0768a5c`

The shared fingerprint changed after the ZIP, suffix array and URL submissions. I compared the heap models, executable sources, drivers, controls and shared Go check helpers with the reviewed versions. Their contents match. The Lake changes add ZIP and suffix array executables. I replayed all seven heap differential checks and all seven controls on Go 1.27.0 darwin/arm64. The 42,634 boundary cases, 420,000 samples across seeds 17, 2718 and 65537, and 37 reviewer fixtures passed.

Previous fingerprint `331809f5af82bcc6bd962e279bf8bf7fe00dc319687990467dcbe2ee779bed9e`

I checked that the model separates the signed Swap argument from the natural reduced length. For an empty probe the Go down-sift exits immediately at length minus one, and the Lean down-sift exits immediately at zero. Both still call Pop. The control that includes the removed slot failed one of three fixtures.

I reran `make diff TARGET=container/heap` with Go 1.27.0 on darwin/arm64. All seven differential checks and seven reviewer controls passed.

Superseded Evidence SHA-256: `5f579470746d65321c7e9bf0f981bd81f1e512615c5e8aaf39be5f5482a0e759`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bebd57e17b0d27626c4d173f080eda38205ecb8cc824c790c778f81f584e8e2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3bc141fd5d34e7bb6e4574ddf0291748ec520801ba00d82a6e21ab2efc162f9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `489b9430df81bae297d27ac46c9b083df05fe9c2564140ba6a3a1ace2084613d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35ce44e8d196313e89a4686687288b8540930d6aa12e33cee07d5d6b6587ba38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f1322a382c703b79e9048e3394c50b50da34aa2310512389e7454b1c51a31be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ad6a197b6721ab271d8a0b5291ce9a3df5134130af82a28055e561f7f2b132c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2defa7d5be12f2d524c0789165bccf66d114533a49f30074394aa590786d4c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92c336925cc47857d31bce5b3f90b07cde514b87dd3205c8969948e89721c486`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3097376cc3923895b627af660161adb28706ab0b941d4a6452595e61173f5e55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `060bd93b0bc35532853a09c3263c15c7a169bb37ac1f06d109622c2bd268c734`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82420712728eeba2c9b64fd2c7f167af9ce0e957b89e6c1e34660fc7b3e13f2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8497e3a1f6e48972fa80404acf493bb6d16206d2d9937210fdac701e02461ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75ed56a48cac6a2c5db5d405a75dbea09d42ccbcea135085038e0a4447a0cbd5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36243014f1859b00df0ef8538837586a579d360c2591ebc7994cfb803c1bd51c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02e70db50be9f9fc6a04d844fd93c01d561ec608285dcdf698e21e37b85ba36a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `620f0efac2783884523d50da6f376bd480bec89240ca6ec6d8fcdd28689c0677`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9045c2b547543acf766310a7970ad39deb5b5149256842a7d874095e4b6592a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0d48bc86e8f35590bf9d0cab16894a5c8c5f88aafcc86bc3f38f9c563808dbf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7d99d9e4c5694ec7d61482b21b0100b8a4b7bab9a5a2c2939c36a55f0a97608`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0efa2bae25f073057e39f5a0c6e1924908fb4683e31ad520c2d77f7e956fcd7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `254975e997238506ee86655d59063b63178384c56dfc83175ae2630a02129b4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e2beca22e97d3f2181c604828aaa2c1c8b1a4e0b47b31065b6383220c3a9a29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3053a4341bc12d75c54b880142883f4549842d3aed83abb9028fbf0af889c0cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fafd488fcde9de678d707450f6c23aeb6b7a7a8da44c98a741d2b0043c36630`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7e7a45c6d353578318287f9d53b29ab47ed65438bd33bde655895be5e774e78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e526da236a4269105046bb7dd81e31354c4c4378a15125422ff4c72f7c2a39c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a349707b545072b99e6071def48173e0d894bfd8a717d011bafeb49693bc6257`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e17c581a7ddc71ef4aca3a3c992c7cb406df7df0f503576c75d5155a019132d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `844162f577ee7da92781b0f20eaec98242e266ee7201b3958c337b6a048fd267`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2943cabd4a8ad3d462b30bde11aa69ae820e0ffe2cf5449cfbf4e3933ed16a36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6956b42e9fcc4249bfee54f3d01a58b107fbaa74d827f8bf80f17b37cc61d9f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd7804696bb1539bb20e375645df8cc20a16798ee8b7dd8c389fba965a254de0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa9a15c9a0aa1d1ffabf47420b0a608cae84f29ed0acedafb7717a85af721531`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53dd0d7cde1d118058284cc9f6995190f23e17a7d898cb6940e4e5948690cad7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acaefbde1f5255b4a9d7db7ad3fdedfea80c612596c651af5c625bb395293d4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96ea1bc4a75668077e557965f09595bcc0a3519ec50106c752fd319510a7cbef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `314e9e5689de8a966bab90b703a6e0838d7d97fd8a2a7f0abc07ed8c2be3a2b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3320a30bf77e669f90019cfd6dc25cf31f8d63f9a8cdc207165c39133c611ec2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63ae76b68a157bd3140a8ab4e6d1b3786870d1dcd4b62f6e8287de30a995d042`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b06d6eb467b180191649c78869005bef1da7a8c7c3f10e4522ea39eae6079218`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bbd22faca58a7f88ab041ebff3322ce1eafe4a7e9653b189624fdec9a4be348`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c8f0061b94f665f98dd07e1964af26f1efec6644e8c3e2108b7280079157de1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0129e0ae80d83dac623f796a54eee68d0dcf116f839b2c68442b640e3732b71d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c35eb4eec22c201c824c93903f0a778516d9bba05e1abe0d94d4a1fa32a7260`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cc5f7b32a9098944b33b3df22dd1bf730e9898a997893faec6df9cc44247d1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bd9d397c729e2dfc5bb77da7b56033eaca746496df959dc4e3ee21664796d1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d78e9c701d2438f3da4f9d5b538c5abd8b07e3c51d423e1d0a32bc14fa1f046`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf5855423f0308c47404d004ad6961f4bc409bb5d98878a4c3518dc4269e8b11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49fa27ba2b0de967df843efb1d054636e37a8ccc74e72fdfed7c78b0ef9dcc13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb194390b1c17f0421c0df6f270dd0acc43a3abb700a5eb0071b32f595ded2d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fad50d748911378eec9a4b26990aa2094de2e60de48aea1d8f0fc58b2e0d147`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffa97104de8454d510d481bbbc66cce44d0a4eeaec14e3c553a6c9a956d0064f`.

The pinned function obtains the length, swaps the root with the former last index, and excludes that index from the down-sift before calling `Interface.Pop`. The return value passes through unchanged. Lean proves the dispatch, sift-trace decomposition, and return projection. When a length-zero probe permits all callbacks to return normally, it observes `Swap(0,-1)` before the final Pop call. The claim covers callback traces for normal-return implementations. Panic and general storage behavior are outside scope. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/container/heap/heap.go#L59-L64) · [Lean model](../../../../lean/GoLean/Container/Heap/Pop.lean)

Pinned Go and compiled Lean agreed with the one-based oracle on 2,072 boundaries and 60,000 samples with seeds 17, 2718, and 65537. The comparison checks the whole callback trace and the opaque returned token. [Differential comparison](../../../../difftest/container/heap/pop/check.go)

All three pinned reviewer fixtures passed, including a mutable heap where the original minimum's pointer identity is preserved and the remaining heap is repaired. Including the former last index in the sift failed one fixture. Discarding the callback's return value failed all three. The empty fixture uses a probe that records `Swap(0,-1)` without indexing any storage. [Reviewer control](../../../../difftest/container/heap/pop/review/main.go)

```sh
make verify TARGET=container/heap
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run difftest/container/heap/pop/review/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

## Independent re-review

I checked the scoped model and theorem statements against pinned Go 1.27.0,
then inspected the current differential and mutation control. The model
and its proofs characterize the claimed callback trace for this declaration.
Delegated helpers retain their own proof obligations. The current target
replay passed all seven heap comparisons and their registered controls.
This verdict covers the trace and value behavior recorded above.

## Exact independent replay

The current pinned Go and compiled Lean comparison passed 2,072 boundary cases and 20,000 each from seeds 17, 2718 and 65537 on darwin/arm64. The three registered reviewer fixtures passed. Including the removed slot changed one trace or final heap, and discarding the returned object changed all three. Independent Lean mutations also failed the sift and return proofs for those changes. The verdict covers the reported callback trace and return identity with normally returning callbacks. [Comparison](../../../../difftest/container/heap/pop/check.go) · [Reviewer control](../../../../difftest/container/heap/pop/review/main.go)
